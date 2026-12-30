package net

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Owloops/updo/diagnostics"
	"github.com/Owloops/updo/httputil"
)

const (
	_hoursPerDay    = 24
	_defaultTimeout = 5 * time.Second
	_userAgent      = "updo/1.0"
	_httpsPort      = "443"

	// DefaultBodySizeLimit is the recommended response body cap (1 MiB) for
	// probe responses. Callers should set NetworkConfig.BodySizeLimit to this
	// value unless they have a reason to cap smaller or disable capping.
	DefaultBodySizeLimit int64 = 1 << 20
)

// IPVersion restricts which address family a check may use.
type IPVersion uint8

const (
	IPAny IPVersion = iota
	IPv4Only
	IPv6Only
)

func (v IPVersion) network() string {
	switch v {
	case IPv4Only:
		return "tcp4"
	case IPv6Only:
		return "tcp6"
	}
	return "tcp"
}

type WebsiteCheckResult struct {
	URL               string
	ResolvedIP        string
	IsUp              bool
	StatusCode        int
	ResponseTime      time.Duration
	TraceInfo         *HttpTraceInfo
	AssertionPassed   bool
	LastCheckTime     time.Time
	AssertText        string
	Method            string
	RequestHeaders    http.Header
	ResponseHeaders   http.Header
	RequestBody       string
	ResponseBody      string
	ResponseTruncated bool
}
type HttpTraceInfo struct {
	Wait             time.Duration
	DNSLookup        time.Duration
	TCPConnection    time.Duration
	TLSHandshake     time.Duration
	TimeToFirstByte  time.Duration
	DownloadDuration time.Duration
	ReusedConn       bool
}

type requestTracer struct {
	mu             sync.Mutex
	start          time.Time
	dnsStart       time.Time
	connectStart   time.Time
	tlsStart       time.Time
	gotConn        time.Time
	lastHopEnd     time.Time
	resolvedIP     string
	activeConnects int
	isReused       bool
	isHopOpen      bool
	waitTotal      time.Duration
	dnsTotal       time.Duration
	tcpTotal       time.Duration
	tlsTotal       time.Duration
	ttfbTotal      time.Duration
}

func (rt *requestTracer) beginHopLocked(now time.Time) {
	if rt.isHopOpen {
		return
	}
	rt.isHopOpen = true
	reference := rt.start
	if !rt.lastHopEnd.IsZero() {
		reference = rt.lastHopEnd
	}
	rt.waitTotal += now.Sub(reference)
}

// clientTrace accumulates phases across redirect hops and parallel dials.
func (rt *requestTracer) clientTrace() *httptrace.ClientTrace {
	return &httptrace.ClientTrace{
		DNSStart: func(_ httptrace.DNSStartInfo) {
			now := time.Now()
			rt.mu.Lock()
			rt.beginHopLocked(now)
			rt.dnsStart = now
			rt.mu.Unlock()
		},
		DNSDone: func(_ httptrace.DNSDoneInfo) {
			now := time.Now()
			rt.mu.Lock()
			if !rt.dnsStart.IsZero() {
				rt.dnsTotal += now.Sub(rt.dnsStart)
				rt.dnsStart = time.Time{}
			}
			rt.mu.Unlock()
		},
		ConnectStart: func(_, _ string) {
			now := time.Now()
			rt.mu.Lock()
			rt.beginHopLocked(now)
			if rt.activeConnects == 0 {
				rt.connectStart = now
			}
			rt.activeConnects++
			rt.mu.Unlock()
		},
		ConnectDone: func(_, _ string, err error) {
			now := time.Now()
			rt.mu.Lock()
			if rt.activeConnects > 0 {
				rt.activeConnects--
			}
			if (err == nil || rt.activeConnects == 0) && !rt.connectStart.IsZero() {
				rt.tcpTotal += now.Sub(rt.connectStart)
				rt.connectStart = time.Time{}
			}
			rt.mu.Unlock()
		},
		TLSHandshakeStart: func() {
			now := time.Now()
			rt.mu.Lock()
			rt.tlsStart = now
			rt.mu.Unlock()
		},
		TLSHandshakeDone: func(_ tls.ConnectionState, _ error) {
			now := time.Now()
			rt.mu.Lock()
			if !rt.tlsStart.IsZero() {
				rt.tlsTotal += now.Sub(rt.tlsStart)
				rt.tlsStart = time.Time{}
			}
			rt.mu.Unlock()
		},
		GotConn: func(info httptrace.GotConnInfo) {
			now := time.Now()
			rt.mu.Lock()
			rt.beginHopLocked(now)
			rt.gotConn = now
			rt.isReused = info.Reused
			if info.Conn != nil {
				if addr, ok := info.Conn.RemoteAddr().(*net.TCPAddr); ok {
					rt.resolvedIP = addr.IP.String()
				}
			}
			rt.mu.Unlock()
		},
		GotFirstResponseByte: func() {
			now := time.Now()
			rt.mu.Lock()
			if !rt.gotConn.IsZero() {
				rt.ttfbTotal += now.Sub(rt.gotConn)
				rt.gotConn = time.Time{}
			}
			rt.lastHopEnd = now
			rt.isHopOpen = false
			rt.mu.Unlock()
		},
	}
}

func (rt *requestTracer) snapshot(done time.Time) (string, *HttpTraceInfo) {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	var download time.Duration
	if !rt.lastHopEnd.IsZero() && !done.Before(rt.lastHopEnd) {
		download = done.Sub(rt.lastHopEnd)
	}
	return rt.resolvedIP, &HttpTraceInfo{
		Wait:             rt.waitTotal,
		DNSLookup:        rt.dnsTotal,
		TCPConnection:    rt.tcpTotal,
		TLSHandshake:     rt.tlsTotal,
		TimeToFirstByte:  rt.ttfbTotal,
		DownloadDuration: download,
		ReusedConn:       rt.isReused,
	}
}

type NetworkConfig struct {
	Timeout         time.Duration
	ShouldFail      bool
	FollowRedirects bool
	AcceptRedirects bool
	SkipSSL         bool
	AssertText      string
	Headers         []string
	Method          string
	Body            string
	// BodySizeLimit caps bytes read from the response body. 0 means no limit.
	BodySizeLimit int64
	IPVersion     IPVersion
}

type HTTPRequestOptions struct {
	Method  string
	Headers map[string]string
	Body    string
}

type HTTPResponse struct {
	URL               string
	ResolvedIP        string
	StatusCode        int
	StatusText        string
	HTTPVersion       string
	ResponseHeaders   http.Header
	ResponseBody      string
	ResponseTruncated bool
	RequestHeaders    http.Header
	RequestBody       string
	Method            string
	ResponseTime      time.Duration
	TraceInfo         *HttpTraceInfo
	LastCheckTime     time.Time
	Error             error
}

func CheckWebsite(urlStr string, config NetworkConfig) WebsiteCheckResult {
	method := "GET"
	if config.Method != "" {
		method = config.Method
	}

	options := HTTPRequestOptions{
		Method:  method,
		Headers: make(map[string]string, len(config.Headers)),
		Body:    config.Body,
	}

	if len(config.Headers) > 0 {
		for key, value := range httputil.ParseHeaders(config.Headers) {
			options.Headers[key] = value
		}
	}

	httpResp := makeHTTPRequest(urlStr, options, config)

	result := WebsiteCheckResult{
		URL:               urlStr,
		ResolvedIP:        httpResp.ResolvedIP,
		StatusCode:        httpResp.StatusCode,
		ResponseTime:      httpResp.ResponseTime,
		TraceInfo:         httpResp.TraceInfo,
		LastCheckTime:     httpResp.LastCheckTime,
		AssertText:        config.AssertText,
		Method:            options.Method,
		RequestHeaders:    httpResp.RequestHeaders,
		ResponseHeaders:   httpResp.ResponseHeaders,
		RequestBody:       httpResp.RequestBody,
		ResponseBody:      httpResp.ResponseBody,
		ResponseTruncated: httpResp.ResponseTruncated,
	}

	if httpResp.Error != nil {
		result.Method = options.Method
		return result
	}

	success := httpResp.StatusCode >= 200 && httpResp.StatusCode < 300
	if config.AcceptRedirects {
		success = success || (httpResp.StatusCode >= 300 && httpResp.StatusCode < 400)
	}
	if config.ShouldFail {
		success = !success
	}

	result.AssertionPassed = true
	if config.AssertText != "" {
		result.AssertionPassed = strings.Contains(httpResp.ResponseBody, config.AssertText)
		if !result.AssertionPassed {
			success = false
		}
	}

	result.IsUp = success
	return result
}

func GetSSLCertExpiry(siteURL string, ipVersion IPVersion) int {
	u, err := url.Parse(siteURL)
	if err != nil {
		return -1
	}

	if u.Scheme != "https" {
		return -1
	}

	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
	}
	conn, err := tls.DialWithDialer(dialer, ipVersion.network(), httpsHostPort(u), &tls.Config{
		MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		return -1
	}
	defer func() {
		if err := conn.Close(); err != nil {
			diagnostics.Warning(fmt.Sprintf("failed to close TLS connection: %v", err))
		}
	}()

	if len(conn.ConnectionState().PeerCertificates) > 0 {
		cert := conn.ConnectionState().PeerCertificates[0]
		daysUntilExpiry := int(time.Until(cert.NotAfter).Hours() / _hoursPerDay)
		return daysUntilExpiry
	}

	return -1
}

func httpsHostPort(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = _httpsPort
	}
	return net.JoinHostPort(u.Hostname(), port)
}

func isIPAddress(host string) bool {
	u, err := url.Parse(host)
	if err != nil {
		return false
	}
	hostname := u.Hostname()

	return net.ParseIP(hostname) != nil
}

func TryHTTPSConnection(urlString string) (*http.Response, error) {
	client := http.Client{
		Timeout: _defaultTimeout,
	}
	resp, err := client.Head(urlString)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			diagnostics.Warning(fmt.Sprintf("failed to close response body: %v", err))
		}
	}()
	return resp, nil
}

func formatURL(inputURL string) (string, error) {
	inputURL = strings.TrimSpace(inputURL)
	if strings.Contains(inputURL, "://") {
		return inputURL, nil
	}
	return "https://" + inputURL, nil
}

func isUrl(str string) bool {
	u, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}

	hostname := u.Hostname()
	address := net.ParseIP(hostname)

	return address != nil || hostname != ""
}

// AutoDetectProtocol preserves the original string-returning API. Callers
// that need to report invalid input should use AutoDetectProtocolWithError.
func AutoDetectProtocol(inputURL string) string {
	detectedURL, err := AutoDetectProtocolWithError(inputURL)
	if err != nil {
		return inputURL
	}
	return detectedURL
}

func AutoDetectProtocolWithError(inputURL string) (string, error) {
	formattedURL, err := formatURL(inputURL)
	if err != nil {
		return "", fmt.Errorf("normalizing URL: %w", err)
	}
	if !isUrl(formattedURL) {
		return "", fmt.Errorf("invalid URL %q", inputURL)
	}

	resp, err := TryHTTPSConnection(formattedURL)
	if err == nil && resp.StatusCode < 400 {
		return formattedURL, nil
	}

	if strings.HasPrefix(formattedURL, "https://") {
		fallbackURL := strings.Replace(formattedURL, "https://", "http://", 1)
		resp, err := TryHTTPSConnection(fallbackURL)
		if err == nil && resp.StatusCode < 400 {
			return fallbackURL, nil
		}
	}

	return formattedURL, nil
}

func makeHTTPRequest(urlStr string, options HTTPRequestOptions, config NetworkConfig) *HTTPResponse {
	result := &HTTPResponse{
		URL:            urlStr,
		Method:         options.Method,
		RequestBody:    options.Body,
		LastCheckTime:  time.Now(),
		RequestHeaders: make(http.Header),
	}

	tracer := &requestTracer{}
	trace := tracer.clientTrace()

	// Keep-alives off: the transport is discarded per request, so an idle
	// connection would be leaked rather than reused.
	dialer := &net.Dialer{}
	transport := &http.Transport{
		// #nosec G402 - InsecureSkipVerify is intentionally configurable for testing and IP addresses
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: config.SkipSSL || isIPAddress(urlStr)},
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, config.IPVersion.network(), addr)
		},
	}

	client := &http.Client{
		Timeout:   config.Timeout,
		Transport: transport,
	}
	if !config.FollowRedirects {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	var reqBody io.Reader
	if options.Body != "" {
		reqBody = bytes.NewBufferString(options.Body)
	}

	req, err := http.NewRequest(options.Method, urlStr, reqBody)
	if err != nil {
		result.Error = err
		return result
	}

	for name, value := range options.Headers {
		if strings.EqualFold(name, "Host") {
			req.Host = value
		} else {
			req.Header.Set(name, value)
		}
		result.RequestHeaders.Set(name, value)
	}

	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", _userAgent)
		result.RequestHeaders.Set("User-Agent", _userAgent)
	}

	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))

	tracer.start = time.Now()
	resp, err := client.Do(req)
	result.ResponseTime = time.Since(tracer.start)

	if err != nil {
		result.Error = err
		return result
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			diagnostics.Warning(fmt.Sprintf("failed to close response body: %v", err))
		}
	}()

	body := resp.Body
	if config.BodySizeLimit > 0 {
		limit := config.BodySizeLimit
		// MaxBytesReader internally does limit+1, so clamp MaxInt64 to avoid overflow.
		if limit == math.MaxInt64 {
			limit = math.MaxInt64 - 1
		}
		body = http.MaxBytesReader(nil, resp.Body, limit)
	}
	bodyBytes, err := io.ReadAll(body)
	done := time.Now()
	result.ResponseTime = done.Sub(tracer.start)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			result.ResponseTruncated = true
		} else {
			result.Error = err
			return result
		}
	}

	result.StatusCode = resp.StatusCode
	result.StatusText = resp.Status
	result.HTTPVersion = resp.Proto
	result.ResponseHeaders = resp.Header
	result.ResponseBody = string(bodyBytes)

	result.ResolvedIP, result.TraceInfo = tracer.snapshot(done)

	return result
}
