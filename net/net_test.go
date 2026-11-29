package net

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestIsUrl(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "valid domain",
			input: "https://example.com",
			want:  true,
		},
		{
			name:  "domain with port",
			input: "https://example.com:8080",
			want:  true,
		},
		{
			name:  "IPv4 address",
			input: "https://192.168.1.1",
			want:  true,
		},
		{
			name:  "IPv4 with port",
			input: "https://192.168.1.1:8080",
			want:  true,
		},
		{
			name:  "IPv6 address",
			input: "https://[::1]",
			want:  true,
		},
		{
			name:  "localhost hostname",
			input: "https://localhost",
			want:  true,
		},
		{
			name:  "localhost with port",
			input: "https://localhost:3000",
			want:  true,
		},
		{
			name:  "single-label hostname",
			input: "https://myserver",
			want:  true,
		},
		{
			name:  "missing protocol",
			input: "example.com",
			want:  false,
		},
		{
			name:  "invalid URL format",
			input: "not a url",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isUrl(tt.input)
			if got != tt.want {
				t.Errorf("isUrl(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsIPAddress(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "IPv4 address",
			input: "https://192.168.1.1",
			want:  true,
		},
		{
			name:  "IPv6 address",
			input: "https://[::1]",
			want:  true,
		},
		{
			name:  "domain name",
			input: "https://example.com",
			want:  false,
		},
		{
			name:  "localhost",
			input: "https://localhost",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isIPAddress(tt.input)
			if got != tt.want {
				t.Errorf("isIPAddress(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestAutoDetectProtocol(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantHTTPS string
		wantHTTP  string
	}{
		{
			name:      "add protocol to domain",
			input:     "example.com",
			wantHTTPS: "https://example.com",
			wantHTTP:  "http://example.com",
		},
		{
			name:      "preserve existing protocol",
			input:     "https://google.com",
			wantHTTPS: "https://google.com",
			wantHTTP:  "https://google.com",
		},
		{
			name:      "add protocol to IP with port",
			input:     "192.168.1.1:8080",
			wantHTTPS: "https://192.168.1.1:8080",
			wantHTTP:  "http://192.168.1.1:8080",
		},
		{
			name:      "add protocol to localhost",
			input:     "localhost:3000",
			wantHTTPS: "https://localhost:3000",
			wantHTTP:  "http://localhost:3000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AutoDetectProtocol(tt.input)
			if got != tt.wantHTTPS && got != tt.wantHTTP {
				t.Errorf("AutoDetectProtocol(%q) = %v, want %v or %v", tt.input, got, tt.wantHTTPS, tt.wantHTTP)
			}
		})
	}
}

func TestFormatURL(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "add https to domain",
			input: "example.com",
			want:  "https://example.com",
		},
		{
			name:  "preserve existing protocol",
			input: "http://example.com",
			want:  "http://example.com",
		},
		{
			name:  "trim whitespace",
			input: "  example.com  ",
			want:  "https://example.com",
		},
		{
			name:  "localhost with port",
			input: "localhost:3000",
			want:  "https://localhost:3000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := formatURL(tt.input)
			if err != nil {
				t.Errorf("formatURL(%q) returned error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("formatURL(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestCheckWebsite(t *testing.T) {
	tests := []struct {
		name            string
		statusCode      int
		responseBody    string
		config          NetworkConfig
		expectSuccess   bool
		expectAssertion bool
	}{
		{
			name:            "successful request",
			statusCode:      200,
			responseBody:    "OK",
			config:          NetworkConfig{Timeout: 5 * time.Second},
			expectSuccess:   true,
			expectAssertion: true,
		},
		{
			name:            "server error",
			statusCode:      500,
			responseBody:    "Internal Server Error",
			config:          NetworkConfig{Timeout: 5 * time.Second},
			expectSuccess:   false,
			expectAssertion: true,
		},
		{
			name:            "assertion success",
			statusCode:      200,
			responseBody:    "Hello World",
			config:          NetworkConfig{AssertText: "Hello", Timeout: 5 * time.Second},
			expectSuccess:   true,
			expectAssertion: true,
		},
		{
			name:            "assertion failure",
			statusCode:      200,
			responseBody:    "Hello World",
			config:          NetworkConfig{AssertText: "Goodbye", Timeout: 5 * time.Second},
			expectSuccess:   false,
			expectAssertion: false,
		},
		{
			name:            "should fail inverted",
			statusCode:      500,
			responseBody:    "Error",
			config:          NetworkConfig{ShouldFail: true, Timeout: 5 * time.Second},
			expectSuccess:   true,
			expectAssertion: true,
		},
		{
			name:            "redirect without accept redirects",
			statusCode:      301,
			responseBody:    "Moved Permanently",
			config:          NetworkConfig{AcceptRedirects: false, Timeout: 5 * time.Second},
			expectSuccess:   false,
			expectAssertion: true,
		},
		{
			name:            "redirect with accept redirects",
			statusCode:      301,
			responseBody:    "Moved Permanently",
			config:          NetworkConfig{AcceptRedirects: true, Timeout: 5 * time.Second},
			expectSuccess:   true,
			expectAssertion: true,
		},
		{
			name:            "302 redirect with accept redirects",
			statusCode:      302,
			responseBody:    "Found",
			config:          NetworkConfig{AcceptRedirects: true, Timeout: 5 * time.Second},
			expectSuccess:   true,
			expectAssertion: true,
		},
		{
			name:            "304 not modified with accept redirects",
			statusCode:      304,
			responseBody:    "Not Modified",
			config:          NetworkConfig{AcceptRedirects: true, Timeout: 5 * time.Second},
			expectSuccess:   true,
			expectAssertion: true,
		},
		{
			name:            "redirect with accept redirects and assertion failure",
			statusCode:      301,
			responseBody:    "Moved Permanently",
			config:          NetworkConfig{AcceptRedirects: true, AssertText: "Not Found", Timeout: 5 * time.Second},
			expectSuccess:   false,
			expectAssertion: false,
		},
		{
			name:            "redirect with accept redirects and should fail",
			statusCode:      301,
			responseBody:    "Moved Permanently",
			config:          NetworkConfig{AcceptRedirects: true, ShouldFail: true, Timeout: 5 * time.Second},
			expectSuccess:   false,
			expectAssertion: true,
		},
		{
			name:            "redirect follow false accept false",
			statusCode:      301,
			responseBody:    "Moved Permanently",
			config:          NetworkConfig{FollowRedirects: false, AcceptRedirects: false, Timeout: 5 * time.Second},
			expectSuccess:   false,
			expectAssertion: true,
		},
		{
			name:            "redirect follow false accept true",
			statusCode:      301,
			responseBody:    "Moved Permanently",
			config:          NetworkConfig{FollowRedirects: false, AcceptRedirects: true, Timeout: 5 * time.Second},
			expectSuccess:   true,
			expectAssertion: true,
		},
		{
			name:            "redirect follow true accept false",
			statusCode:      301,
			responseBody:    "Moved Permanently",
			config:          NetworkConfig{FollowRedirects: true, AcceptRedirects: false, Timeout: 5 * time.Second},
			expectSuccess:   false,
			expectAssertion: true,
		},
		{
			name:            "redirect follow true accept true",
			statusCode:      301,
			responseBody:    "Moved Permanently",
			config:          NetworkConfig{FollowRedirects: true, AcceptRedirects: true, Timeout: 5 * time.Second},
			expectSuccess:   true,
			expectAssertion: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.responseBody))
			}))
			defer server.Close()

			result := CheckWebsite(server.URL, tt.config)

			if result.IsUp != tt.expectSuccess {
				t.Errorf("CheckWebsite() IsUp = %v, want %v", result.IsUp, tt.expectSuccess)
			}
			if result.AssertionPassed != tt.expectAssertion {
				t.Errorf("CheckWebsite() AssertionPassed = %v, want %v", result.AssertionPassed, tt.expectAssertion)
			}
			if result.StatusCode != tt.statusCode {
				t.Errorf("CheckWebsite() StatusCode = %d, want %d", result.StatusCode, tt.statusCode)
			}
			if result.ResponseTime <= 0 {
				t.Error("CheckWebsite() ResponseTime should be positive")
			}
		})
	}
}

func TestCheckWebsiteWithHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(401)
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("Authorized"))
	}))
	defer server.Close()

	config := NetworkConfig{
		Timeout: 5 * time.Second,
		Headers: []string{"Authorization: Bearer test-token", "Content-Type: application/json"},
	}

	result := CheckWebsite(server.URL, config)

	if !result.IsUp {
		t.Error("CheckWebsite() with headers should succeed")
	}
	if result.StatusCode != 200 {
		t.Errorf("CheckWebsite() StatusCode = %d, want 200", result.StatusCode)
	}
}

func TestCheckWebsiteWithHostHeader(t *testing.T) {
	const wantHost = "virtual.example.com"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != wantHost {
			w.WriteHeader(400)
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("OK"))
	}))
	defer server.Close()

	config := NetworkConfig{
		Timeout: 5 * time.Second,
		Headers: []string{"Host: " + wantHost},
	}

	result := CheckWebsite(server.URL, config)

	if !result.IsUp {
		t.Errorf("CheckWebsite() with Host header should succeed, got status %d", result.StatusCode)
	}
	if result.StatusCode != 200 {
		t.Errorf("CheckWebsite() StatusCode = %d, want 200", result.StatusCode)
	}
	if got := result.RequestHeaders.Get("Host"); got != wantHost {
		t.Errorf("RequestHeaders Host = %q, want %q", got, wantHost)
	}
}

func TestCheckWebsiteBodyLimit(t *testing.T) {
	tests := []struct {
		name           string
		bodySize       int
		bodySizeLimit  int64
		wantTruncated  bool
		wantBodyLength int
	}{
		{
			name:           "body under custom limit",
			bodySize:       500,
			bodySizeLimit:  1000,
			wantTruncated:  false,
			wantBodyLength: 500,
		},
		{
			name:           "body equals custom limit",
			bodySize:       1000,
			bodySizeLimit:  1000,
			wantTruncated:  false,
			wantBodyLength: 1000,
		},
		{
			name:           "body exceeds custom limit",
			bodySize:       2000,
			bodySizeLimit:  1000,
			wantTruncated:  true,
			wantBodyLength: 1000,
		},
		{
			name:           "zero BodySizeLimit means unlimited",
			bodySize:       2 * 1024 * 1024,
			bodySizeLimit:  0,
			wantTruncated:  false,
			wantBodyLength: 2 * 1024 * 1024,
		},
		{
			name:           "DefaultBodySizeLimit caps at 1 MiB",
			bodySize:       2 * 1024 * 1024,
			bodySizeLimit:  DefaultBodySizeLimit,
			wantTruncated:  true,
			wantBodyLength: 1 << 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := make([]byte, tt.bodySize)
			for i := range payload {
				payload[i] = 'x'
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(200)
				_, _ = w.Write(payload)
			}))
			defer server.Close()

			config := NetworkConfig{Timeout: 5 * time.Second, BodySizeLimit: tt.bodySizeLimit}
			result := CheckWebsite(server.URL, config)

			if result.ResponseTruncated != tt.wantTruncated {
				t.Errorf("ResponseTruncated = %v, want %v", result.ResponseTruncated, tt.wantTruncated)
			}
			if len(result.ResponseBody) != tt.wantBodyLength {
				t.Errorf("ResponseBody length = %d, want %d", len(result.ResponseBody), tt.wantBodyLength)
			}
		})
	}
}

func TestCheckWebsiteClosesConnections(t *testing.T) {
	var newConns, closedConns atomic.Int64

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	}))
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		switch state {
		case http.StateNew:
			newConns.Add(1)
		case http.StateClosed, http.StateHijacked:
			closedConns.Add(1)
		}
	}
	srv.Start()
	defer srv.Close()

	config := NetworkConfig{Timeout: 5 * time.Second}
	for i := 0; i < 5; i++ {
		CheckWebsite(srv.URL, config)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if closedConns.Load() >= newConns.Load() {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if got := newConns.Load(); got != 5 {
		t.Errorf("new connections = %d, want 5 (one per check)", got)
	}
	if closed := closedConns.Load(); closed != newConns.Load() {
		t.Errorf("closed connections = %d of %d, want all closed (leaked %d)",
			closed, newConns.Load(), newConns.Load()-closed)
	}
}

func TestCheckWebsiteResolvedIPFromConnection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	}))
	defer srv.Close()

	result := CheckWebsite(srv.URL, NetworkConfig{Timeout: 5 * time.Second})
	if result.ResolvedIP == "" {
		t.Fatal("ResolvedIP is empty")
	}
	if net.ParseIP(result.ResolvedIP) == nil {
		t.Errorf("ResolvedIP = %q, want a bare IP address", result.ResolvedIP)
	}
}

func TestCheckWebsiteTracePhases(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	}))
	defer srv.Close()

	result := CheckWebsite(srv.URL, NetworkConfig{Timeout: 5 * time.Second, SkipSSL: true})
	if result.TraceInfo == nil {
		t.Fatal("TraceInfo is nil")
	}

	trace := result.TraceInfo
	if trace.TCPConnection <= 0 {
		t.Errorf("TCPConnection = %v, want > 0", trace.TCPConnection)
	}
	if trace.TLSHandshake <= 0 {
		t.Errorf("TLSHandshake = %v, want > 0 for an https target", trace.TLSHandshake)
	}
	if trace.TimeToFirstByte <= 0 {
		t.Errorf("TimeToFirstByte = %v, want > 0", trace.TimeToFirstByte)
	}
	combined := trace.TCPConnection + trace.TLSHandshake
	if combined <= trace.TCPConnection {
		t.Errorf("TCPConnection (%v) should exclude TLS (%v)", trace.TCPConnection, trace.TLSHandshake)
	}
}

func TestCheckWebsiteTracePhasesPlainHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	}))
	defer srv.Close()

	result := CheckWebsite(srv.URL, NetworkConfig{Timeout: 5 * time.Second})
	if result.TraceInfo == nil {
		t.Fatal("TraceInfo is nil")
	}
	if got := result.TraceInfo.TLSHandshake; got != 0 {
		t.Errorf("TLSHandshake = %v, want 0 for an http target", got)
	}
	if result.TraceInfo.TCPConnection <= 0 {
		t.Errorf("TCPConnection = %v, want > 0", result.TraceInfo.TCPConnection)
	}
}

func TestHTTPSHostPort(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{name: "hostname default port", url: "https://example.com", want: "example.com:443"},
		{name: "hostname custom port", url: "https://example.com:8443", want: "example.com:8443"},
		{name: "ipv4 default port", url: "https://192.168.1.1", want: "192.168.1.1:443"},
		{name: "ipv4 custom port", url: "https://192.168.1.1:8443", want: "192.168.1.1:8443"},
		{name: "ipv6 default port", url: "https://[::1]", want: "[::1]:443"},
		{name: "ipv6 custom port", url: "https://[::1]:8443", want: "[::1]:8443"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := url.Parse(tt.url)
			if err != nil {
				t.Fatalf("parse %q: %v", tt.url, err)
			}
			if got := httpsHostPort(u); got != tt.want {
				t.Errorf("httpsHostPort(%q) = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}

func TestCheckWebsiteIPVersion(t *testing.T) {
	v4 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	}))
	defer v4.Close()

	v6 := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	}))
	ln, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Skipf("ipv6 loopback unavailable: %v", err)
	}
	v6.Listener = ln
	v6.Start()
	defer v6.Close()

	tests := []struct {
		name    string
		url     string
		version IPVersion
		wantUp  bool
	}{
		{name: "ivp4 over ipv4", url: v4.URL, version: IPv4Only, wantUp: true},
		{name: "ipv6 over ipv6", url: "http://" + ln.Addr().String(), version: IPv6Only, wantUp: true},
		{name: "ipv4 over ipv6 only listener", url: "http://" + ln.Addr().String(), version: IPv4Only, wantUp: false},
		{name: "any over ipv4", url: v4.URL, version: IPAny, wantUp: true},
		{name: "any over ipv6", url: "http://" + ln.Addr().String(), version: IPAny, wantUp: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckWebsite(tt.url, NetworkConfig{Timeout: 3 * time.Second, IPVersion: tt.version})
			if result.IsUp != tt.wantUp {
				t.Errorf("IsUp = %v, want %v", result.IsUp, tt.wantUp)
			}
		})
	}
}

func TestCheckWebsiteTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	defer srv.Close()
	defer close(release)

	start := time.Now()
	result := CheckWebsite(srv.URL, NetworkConfig{Timeout: 100 * time.Millisecond})
	elapsed := time.Since(start)

	if result.IsUp {
		t.Error("IsUp = true, want false when the server exceeds the timeout")
	}
	if elapsed > 2*time.Second {
		t.Errorf("check took %v, timeout of 100ms was not honored", elapsed)
	}
}

func TestCheckWebsiteTimingPhasesCoverResponseTime(t *testing.T) {
	handler := http.NewServeMux()
	handler.HandleFunc("/final", func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(40 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("payload"))
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		time.Sleep(30 * time.Millisecond)
		_, _ = w.Write([]byte("more payload"))
	})
	server := httptest.NewServer(handler)
	defer server.Close()

	config := NetworkConfig{Timeout: 5 * time.Second, FollowRedirects: true}
	result := CheckWebsite(server.URL+"/final", config)

	assertPhasesTile(t, result)
	if result.TraceInfo.TimeToFirstByte < 30*time.Millisecond {
		t.Errorf("TTFB = %v, want the server think time", result.TraceInfo.TimeToFirstByte)
	}
	if result.TraceInfo.DownloadDuration < 25*time.Millisecond {
		t.Errorf("download = %v, want the body writing time", result.TraceInfo.DownloadDuration)
	}
}

func TestCheckWebsiteTimingPhasesCoverResponseTimeWithRedirects(t *testing.T) {
	handler := http.NewServeMux()
	handler.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(40 * time.Millisecond)
		http.Redirect(w, r, "/final", http.StatusFound)
	})
	handler.HandleFunc("/final", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("payload"))
	})
	server := httptest.NewServer(handler)
	defer server.Close()

	config := NetworkConfig{Timeout: 5 * time.Second, FollowRedirects: true}
	result := CheckWebsite(server.URL+"/redirect", config)

	if result.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want the redirect followed", result.StatusCode)
	}
	assertPhasesTile(t, result)
	if result.TraceInfo.TimeToFirstByte < 35*time.Millisecond {
		t.Errorf("TTFB = %v, want the think time of every response", result.TraceInfo.TimeToFirstByte)
	}
}

func assertPhasesTile(t *testing.T, result WebsiteCheckResult) {
	t.Helper()

	trace := result.TraceInfo
	if trace == nil {
		t.Fatal("TraceInfo is nil")
	}
	if !result.IsUp {
		t.Fatalf("check failed: %d", result.StatusCode)
	}

	phases := trace.Wait + trace.DNSLookup + trace.TCPConnection +
		trace.TLSHandshake + trace.TimeToFirstByte + trace.DownloadDuration
	overshoot := phases - result.ResponseTime
	if overshoot > 15*time.Millisecond {
		t.Errorf("phases sum to %v, %v over the %v response time", phases, overshoot, result.ResponseTime)
	}
	if shortfall := result.ResponseTime - phases; shortfall > 30*time.Millisecond {
		t.Errorf("phases sum to %v, %v under the %v response time", phases, shortfall, result.ResponseTime)
	}
}

func TestRequestTracerParallelConnects(t *testing.T) {
	tracer := &requestTracer{start: time.Now()}
	ct := tracer.clientTrace()

	// Mirror Happy Eyeballs: two goroutines dial concurrently with no
	// synchronization between their ConnectStart/ConnectDone callbacks.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		ct.ConnectStart("tcp6", "[::1]:443")
		time.Sleep(65 * time.Millisecond)
		ct.ConnectDone("tcp6", "[::1]:443", context.Canceled)
	}()
	go func() {
		defer wg.Done()
		time.Sleep(10 * time.Millisecond)
		ct.ConnectStart("tcp4", "127.0.0.1:443")
		time.Sleep(50 * time.Millisecond)
		ct.ConnectDone("tcp4", "127.0.0.1:443", nil)
	}()
	wg.Wait()

	_, info := tracer.snapshot(time.Now())
	// Wall time from first ConnectStart (t=0) to winning ConnectDone (t=60ms) is ~60ms.
	if info.TCPConnection < 45*time.Millisecond || info.TCPConnection > 85*time.Millisecond {
		t.Errorf("TCPConnection = %v, want ~60ms (wall time of parallel dials)", info.TCPConnection)
	}
}

func TestRequestTracerZeroLastHopEnd(t *testing.T) {
	tracer := &requestTracer{start: time.Now()}
	_, info := tracer.snapshot(time.Now())
	if info.DownloadDuration != 0 {
		t.Errorf("DownloadDuration = %v, want 0 when GotFirstResponseByte never fired", info.DownloadDuration)
	}
}

func TestRequestTracerReusedConnRedirect(t *testing.T) {
	tracer := &requestTracer{start: time.Now()}
	ct := tracer.clientTrace()

	// Hop 1: normal connect + response.
	ct.ConnectStart("tcp", "127.0.0.1:443")
	ct.ConnectDone("tcp", "127.0.0.1:443", nil)
	ct.GotConn(httptrace.GotConnInfo{})
	ct.GotFirstResponseByte()

	// Inter-hop redirect gap of 40ms, then Hop 2 reuses a connection (no DNS/Connect).
	time.Sleep(40 * time.Millisecond)
	ct.GotConn(httptrace.GotConnInfo{Reused: true})
	ct.GotFirstResponseByte()

	_, info := tracer.snapshot(time.Now())
	if info.Wait < 30*time.Millisecond {
		t.Errorf("Wait = %v, want >= 30ms to include inter-hop gap before reused conn", info.Wait)
	}
}
