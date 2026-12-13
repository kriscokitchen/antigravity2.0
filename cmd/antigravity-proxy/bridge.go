package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// UpstreamProxy represents a parsed upstream HTTP or SOCKS5 proxy.
type UpstreamProxy struct {
	Scheme   string // "http" or "socks5"
	Host     string
	Port     int
	Username string
	Password string
	HasAuth  bool
}

func ParseUpstreamProxy(raw string) (*UpstreamProxy, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, errors.New("proxy URL is empty")
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return nil, fmt.Errorf("invalid proxy URL: %w", err)
	}

	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "http", "https":
		scheme = "http"
	case "socks5", "socks5h":
		scheme = "socks5"
	default:
		return nil, fmt.Errorf("unsupported proxy scheme %q (use http or socks5)", scheme)
	}

	host := u.Hostname()
	portStr := u.Port()
	if host == "" || portStr == "" {
		return nil, errors.New("proxy URL must include host and port (e.g. socks5://user:pass@ip:port)")
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid proxy port %q", portStr)
	}

	up := &UpstreamProxy{
		Scheme: scheme,
		Host:   host,
		Port:   port,
	}
	if u.User != nil {
		up.Username = u.User.Username()
		up.Password, _ = u.User.Password()
		up.HasAuth = true
	}
	return up, nil
}

func (u *UpstreamProxy) Address() string {
	return net.JoinHostPort(u.Host, strconv.Itoa(u.Port))
}

func (u *UpstreamProxy) BasicAuthHeader() string {
	if !u.HasAuth {
		return ""
	}
	raw := u.Username + ":" + u.Password
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(raw))
}

func (u *UpstreamProxy) MaskedSummary() string {
	auth := ""
	if u.HasAuth {
		auth = u.Username + ":***@"
	}
	return fmt.Sprintf("%s://%s%s:%d", u.Scheme, auth, u.Host, u.Port)
}

func dialUpstreamTunnel(ctx context.Context, up *UpstreamProxy, targetHost string, targetPort int) (net.Conn, error) {
	if up.Scheme == "socks5" {
		return dialSOCKS5Tunnel(ctx, up, targetHost, targetPort)
	}
	return dialHTTPConnectTunnel(ctx, up, targetHost, targetPort)
}

func dialSOCKS5Tunnel(ctx context.Context, up *UpstreamProxy, targetHost string, targetPort int) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", up.Address())
	if err != nil {
		return nil, fmt.Errorf("connect to SOCKS5 proxy %s: %w", up.Address(), err)
	}
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))

	cleanup := func(e error) (net.Conn, error) {
		_ = conn.Close()
		return nil, e
	}

	// 1. Greeting
	var greeting []byte
	if up.HasAuth {
		greeting = []byte{0x05, 0x02, 0x00, 0x02} // NO AUTH + USER/PASS
	} else {
		greeting = []byte{0x05, 0x01, 0x00}
	}
	if _, err := conn.Write(greeting); err != nil {
		return cleanup(fmt.Errorf("SOCKS5 greeting write: %w", err))
	}

	resp := make([]byte, 2)
	if _, err := io.ReadFull(conn, resp); err != nil {
		return cleanup(fmt.Errorf("SOCKS5 greeting read: %w", err))
	}
	if resp[0] != 0x05 {
		return cleanup(fmt.Errorf("invalid SOCKS5 version: %d", resp[0]))
	}
	switch resp[1] {
	case 0x00:
		// No auth required
	case 0x02:
		if !up.HasAuth {
			return cleanup(errors.New("SOCKS5 proxy requires username/password"))
		}
		if len(up.Username) > 255 || len(up.Password) > 255 {
			return cleanup(errors.New("SOCKS5 username/password exceeds 255 bytes"))
		}
		authBuf := make([]byte, 0, 3+len(up.Username)+len(up.Password))
		authBuf = append(authBuf, 0x01, byte(len(up.Username)))
		authBuf = append(authBuf, up.Username...)
		authBuf = append(authBuf, byte(len(up.Password)))
		authBuf = append(authBuf, up.Password...)
		if _, err := conn.Write(authBuf); err != nil {
			return cleanup(fmt.Errorf("SOCKS5 auth write: %w", err))
		}
		authResp := make([]byte, 2)
		if _, err := io.ReadFull(conn, authResp); err != nil {
			return cleanup(fmt.Errorf("SOCKS5 auth read: %w", err))
		}
		if authResp[1] != 0x00 {
			return cleanup(errors.New("SOCKS5 authentication failed (wrong login or password)"))
		}
	case 0xFF:
		return cleanup(errors.New("SOCKS5 proxy rejected all authentication methods"))
	default:
		return cleanup(fmt.Errorf("unsupported SOCKS5 auth method: 0x%02x", resp[1]))
	}

	// 2. CONNECT using ATYP=0x03 (domain name -> remote DNS resolution, prevents DNS leaks)
	hostClean := strings.Trim(targetHost, "[]")
	if len(hostClean) > 255 {
		return cleanup(errors.New("target hostname too long for SOCKS5"))
	}
	req := make([]byte, 0, 7+len(hostClean))
	req = append(req, 0x05, 0x01, 0x00, 0x03, byte(len(hostClean)))
	req = append(req, hostClean...)
	portBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(portBytes, uint16(targetPort))
	req = append(req, portBytes...)

	if _, err := conn.Write(req); err != nil {
		return cleanup(fmt.Errorf("SOCKS5 CONNECT write: %w", err))
	}

	hdr := make([]byte, 4)
	if _, err := io.ReadFull(conn, hdr); err != nil {
		return cleanup(fmt.Errorf("SOCKS5 CONNECT reply: %w", err))
	}
	if hdr[0] != 0x05 {
		return cleanup(errors.New("invalid SOCKS5 reply version"))
	}
	if hdr[1] != 0x00 {
		return cleanup(fmt.Errorf("SOCKS5 CONNECT failed with code 0x%02x", hdr[1]))
	}

	switch hdr[3] {
	case 0x01:
		if _, err := io.ReadFull(conn, make([]byte, 4+2)); err != nil {
			return cleanup(err)
		}
	case 0x03:
		lenBuf := make([]byte, 1)
		if _, err := io.ReadFull(conn, lenBuf); err != nil {
			return cleanup(err)
		}
		if _, err := io.ReadFull(conn, make([]byte, int(lenBuf[0])+2)); err != nil {
			return cleanup(err)
		}
	case 0x04:
		if _, err := io.ReadFull(conn, make([]byte, 16+2)); err != nil {
			return cleanup(err)
		}
	default:
		return cleanup(fmt.Errorf("unknown SOCKS5 ATYP: 0x%02x", hdr[3]))
	}

	_ = conn.SetDeadline(time.Time{})
	return conn, nil
}

func dialHTTPConnectTunnel(ctx context.Context, up *UpstreamProxy, targetHost string, targetPort int) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", up.Address())
	if err != nil {
		return nil, fmt.Errorf("connect to HTTP proxy %s: %w", up.Address(), err)
	}
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))

	cleanup := func(e error) (net.Conn, error) {
		_ = conn.Close()
		return nil, e
	}

	target := net.JoinHostPort(strings.Trim(targetHost, "[]"), strconv.Itoa(targetPort))
	var sb strings.Builder
	sb.WriteString("CONNECT ")
	sb.WriteString(target)
	sb.WriteString(" HTTP/1.1\r\nHost: ")
	sb.WriteString(target)
	sb.WriteString("\r\nProxy-Connection: Keep-Alive\r\n")
	if auth := up.BasicAuthHeader(); auth != "" {
		sb.WriteString("Proxy-Authorization: ")
		sb.WriteString(auth)
		sb.WriteString("\r\n")
	}
	sb.WriteString("\r\n")

	if _, err := io.WriteString(conn, sb.String()); err != nil {
		return cleanup(fmt.Errorf("HTTP CONNECT write: %w", err))
	}

	br := bufio.NewReader(conn)
	statusLine, err := br.ReadString('\n')
	if err != nil {
		return cleanup(fmt.Errorf("HTTP CONNECT response: %w", err))
	}
	parts := strings.SplitN(strings.TrimSpace(statusLine), " ", 3)
	code := 0
	if len(parts) >= 2 {
		code, _ = strconv.Atoi(parts[1])
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return cleanup(err)
		}
		if line == "\r\n" || line == "\n" {
			break
		}
	}

	if code == 407 {
		return cleanup(errors.New("upstream HTTP proxy returned 407 Proxy Authentication Required"))
	}
	if code < 200 || code >= 300 {
		reason := ""
		if len(parts) >= 3 {
			reason = parts[2]
		}
		return cleanup(fmt.Errorf("upstream HTTP CONNECT failed: %d %s", code, reason))
	}

	_ = conn.SetDeadline(time.Time{})
	return conn, nil
}

// LocalBridge is a local unauthenticated HTTP CONNECT + plain HTTP forwarder
// with active connection tracking and a fail-closed Kill Switch.
type LocalBridge struct {
	upstream     *UpstreamProxy
	listener     net.Listener
	server       *http.Server
	port         int
	connCount    atomic.Int64
	blocked      atomic.Bool
	connsMu      sync.Mutex
	activeConns  map[net.Conn]struct{}
	onConnect    func(host string, port int, count int64)
	onUpstreamErr func(err error)
}

func NewLocalBridge(
	upstream *UpstreamProxy,
	onConnect func(host string, port int, count int64),
	onUpstreamErr func(err error),
) *LocalBridge {
	return &LocalBridge{
		upstream:      upstream,
		activeConns:   make(map[net.Conn]struct{}),
		onConnect:     onConnect,
		onUpstreamErr: onUpstreamErr,
	}
}

func (b *LocalBridge) trackConn(c net.Conn) {
	b.connsMu.Lock()
	b.activeConns[c] = struct{}{}
	b.connsMu.Unlock()
}

func (b *LocalBridge) untrackConn(c net.Conn) {
	b.connsMu.Lock()
	delete(b.activeConns, c)
	b.connsMu.Unlock()
}

// ActivateKillSwitch immediately blocks all new requests and drops every active tunnel.
func (b *LocalBridge) ActivateKillSwitch() {
	b.blocked.Store(true)
	b.connsMu.Lock()
	for c := range b.activeConns {
		_ = c.Close()
	}
	b.activeConns = make(map[net.Conn]struct{})
	b.connsMu.Unlock()
}

func (b *LocalBridge) IsBlocked() bool {
	return b.blocked.Load()
}

func (b *LocalBridge) Start() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	b.listener = ln
	b.port = ln.Addr().(*net.TCPAddr).Port
	b.server = &http.Server{
		Handler:           http.HandlerFunc(b.serveHTTP),
		ReadHeaderTimeout: 30 * time.Second,
	}
	go func() {
		_ = b.server.Serve(ln)
	}()
	return b.port, nil
}

func (b *LocalBridge) Stop() {
	if b.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = b.server.Shutdown(ctx)
	}
	if b.listener != nil {
		_ = b.listener.Close()
	}
}

func (b *LocalBridge) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if b.blocked.Load() {
		http.Error(w, "Kill Switch active: upstream proxy is down", http.StatusServiceUnavailable)
		return
	}
	if r.Method == http.MethodConnect {
		b.handleConnect(w, r)
		return
	}
	b.handlePlainHTTP(w, r)
}

func (b *LocalBridge) handleConnect(w http.ResponseWriter, r *http.Request) {
	host, portStr, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
		portStr = "443"
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		http.Error(w, "Invalid CONNECT target", http.StatusBadRequest)
		return
	}

	n := b.connCount.Add(1)
	if b.onConnect != nil {
		b.onConnect(host, port, n)
	}

	upConn, err := dialUpstreamTunnel(r.Context(), b.upstream, host, port)
	if err != nil {
		if b.onUpstreamErr != nil {
			b.onUpstreamErr(err)
		}
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	hj, ok := w.(http.Hijacker)
	if !ok {
		_ = upConn.Close()
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}
	clientConn, clientBuf, err := hj.Hijack()
	if err != nil {
		_ = upConn.Close()
		return
	}

	if b.blocked.Load() {
		_ = upConn.Close()
		_ = clientConn.Close()
		return
	}

	b.trackConn(upConn)
	b.trackConn(clientConn)
	defer func() {
		b.untrackConn(upConn)
		b.untrackConn(clientConn)
		_ = upConn.Close()
		_ = clientConn.Close()
	}()

	_, _ = io.WriteString(clientConn, "HTTP/1.1 200 Connection Established\r\n\r\n")

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		if clientBuf.Reader.Buffered() > 0 {
			_, _ = io.CopyN(upConn, clientBuf, int64(clientBuf.Reader.Buffered()))
		}
		_, _ = io.Copy(upConn, clientConn)
		if tc, ok := upConn.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(clientConn, upConn)
		if tc, ok := clientConn.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	wg.Wait()
}

func (b *LocalBridge) handlePlainHTTP(w http.ResponseWriter, r *http.Request) {
	targetURL := r.URL
	host := targetURL.Hostname()
	portStr := targetURL.Port()
	if host == "" {
		h, p, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
			portStr = "80"
		} else {
			host, portStr = h, p
		}
	}
	if portStr == "" {
		portStr = "80"
	}
	port, _ := strconv.Atoi(portStr)

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if b.upstream.Scheme == "http" {
				return (&net.Dialer{Timeout: 15 * time.Second}).DialContext(ctx, "tcp", b.upstream.Address())
			}
			return dialSOCKS5Tunnel(ctx, b.upstream, host, port)
		},
		DisableKeepAlives: true,
	}

	outReq := r.Clone(r.Context())
	outReq.RequestURI = ""
	outReq.Header.Del("Proxy-Authorization")
	outReq.Header.Del("Proxy-Connection")
	if b.upstream.Scheme == "http" {
		if auth := b.upstream.BasicAuthHeader(); auth != "" {
			outReq.Header.Set("Proxy-Authorization", auth)
		}
		if outReq.URL.Scheme == "" {
			outReq.URL.Scheme = "http"
			outReq.URL.Host = net.JoinHostPort(host, strconv.Itoa(port))
		}
	}

	resp, err := transport.RoundTrip(outReq)
	if err != nil {
		if b.onUpstreamErr != nil {
			b.onUpstreamErr(err)
		}
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for k, vals := range resp.Header {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

// QuickCheckUpstream performs a fast tunnel handshake check (no heavy HTTP body)
// against gstatic.com:443 through the upstream proxy for the Kill Switch watchdog.
func QuickCheckUpstream(up *UpstreamProxy, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	conn, err := dialUpstreamTunnel(ctx, up, "www.gstatic.com", 443)
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}

// PreFlightCheckUpstream verifies upstream proxy reachability on app launch
// against Google's gstatic.com:443 with 1 automatic retry so cold-start hiccups
// or slow third-party IP echo services do not cause false launch failures.
func PreFlightCheckUpstream(up *UpstreamProxy, perAttemptTimeout time.Duration) (int64, error) {
	t0 := time.Now()
	var lastErr error
	for attempt := 1; attempt <= 2; attempt++ {
		if err := QuickCheckUpstream(up, perAttemptTimeout); err == nil {
			return time.Since(t0).Milliseconds(), nil
		} else {
			lastErr = err
			if attempt == 1 {
				time.Sleep(600 * time.Millisecond)
			}
		}
	}
	return time.Since(t0).Milliseconds(), lastErr
}

// TestUpstreamProxy starts a temporary LocalBridge and performs a real HTTPS GET
// to an IP echo endpoint through it, returning (exitIP, latencyMS, err).
func TestUpstreamProxy(up *UpstreamProxy, timeout time.Duration) (string, int64, error) {
	t0 := time.Now()
	bridge := NewLocalBridge(up, nil, nil)
	port, err := bridge.Start()
	if err != nil {
		return "", 0, err
	}
	defer bridge.Stop()

	proxyURL, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", port))
	client := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		},
	}

	endpoints := []string{
		"https://api.ipify.org/?format=json",
		"https://ifconfig.me/ip",
	}

	var lastErr error
	for _, ep := range endpoints {
		req, _ := http.NewRequest(http.MethodGet, ep, nil)
		req.Header.Set("User-Agent", "antigravity-proxy/2.2")

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			lastErr = fmt.Errorf("unexpected HTTP status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
			continue
		}
		ms := time.Since(t0).Milliseconds()
		var parsed struct {
			IP string `json:"ip"`
		}
		if err := json.Unmarshal(body, &parsed); err == nil && parsed.IP != "" {
			return parsed.IP, ms, nil
		}
		return strings.TrimSpace(string(body)), ms, nil
	}
	return "", time.Since(t0).Milliseconds(), lastErr
}
