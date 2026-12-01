package auth

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
)

func TestIsLoopbackHost(t *testing.T) {
	cases := []struct {
		host string
		want bool
	}{
		{"localhost", true},
		{"localhost:8080", true},
		{"LOCALHOST:18080", true},
		{"localhost.", true},
		{"localhost.:8080", true},
		{"api.localhost:8080", true},
		{"127.0.0.1:8000", true},
		{"127.0.0.5", true},
		{"[::1]:8000", true},
		{"::1", true},
		{"admin.example.com", false},
		{"admin.example.com:443", false},
		{"192.168.1.10:8000", false},
		{"10.0.0.5", false},
		{"0.0.0.0:8000", false},
		{"", false},
		{"   ", false},
	}
	for _, tc := range cases {
		if got := isLoopbackHost(tc.host); got != tc.want {
			t.Errorf("isLoopbackHost(%q) = %v, want %v", tc.host, got, tc.want)
		}
	}
}

func TestExplicitCookieSecure(t *testing.T) {
	cases := []struct {
		env        string
		wantValue  bool
		wantDecide bool
	}{
		{"", false, false},
		{"true", true, true},
		{"TRUE", true, true},
		{"1", true, true},
		{"false", false, true},
		{"0", false, true},
		{"maybe", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.env, func(t *testing.T) {
			t.Setenv("SECURITY_COOKIE_SECURE", tc.env)
			value, decided := explicitCookieSecure(context.Background())
			if value != tc.wantValue || decided != tc.wantDecide {
				t.Fatalf("explicitCookieSecure() = (%v, %v), want (%v, %v)", value, decided, tc.wantValue, tc.wantDecide)
			}
		})
	}
}

// TestCookieSecureDefaultsToHostRule covers the decision the refresh cookie
// relies on: without an explicit setting the flag follows the request host, so
// only local development talks plain HTTP.
func TestCookieSecureDefaultsToHostRule(t *testing.T) {
	server := g.Server(guid.S())
	server.SetAddr("127.0.0.1:0")
	server.SetDumpRouterMap(false)
	server.BindHandler("/probe", func(r *ghttp.Request) {
		r.Response.Write(strconv.FormatBool(cookieSecure(r.Context())))
	})
	if err := server.Start(); err != nil {
		t.Fatalf("start probe server: %v", err)
	}
	defer func() { _ = server.Shutdown() }()
	address := fmt.Sprintf("127.0.0.1:%d", server.GetListenedPort())

	cases := []struct {
		name string
		env  string
		host string
		want string
	}{
		{"loopback defaults off", "", "127.0.0.1:8000", "false"},
		{"public host defaults on", "", "admin.example.com", "true"},
		{"explicit false wins on public host", "false", "admin.example.com", "false"},
		{"explicit true wins on loopback", "true", "localhost", "true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SECURITY_COOKIE_SECURE", tc.env)
			req, err := http.NewRequest(http.MethodGet, "http://"+address+"/probe", nil)
			if err != nil {
				t.Fatalf("build request: %v", err)
			}
			req.Host = tc.host
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("probe request: %v", err)
			}
			defer func() { _ = res.Body.Close() }()
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatalf("read probe body: %v", err)
			}
			if string(body) != tc.want {
				t.Fatalf("cookieSecure = %q, want %q", body, tc.want)
			}
		})
	}
}
