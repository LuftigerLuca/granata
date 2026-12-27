package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LuftigerLuca/granata/backend/internal/live"
	"github.com/LuftigerLuca/granata/backend/internal/server"
)

func TestTheClientAddress(t *testing.T) {
	const peer = "10.0.0.9:4711"
	for name, tc := range map[string]struct {
		proxies   int
		peer      string
		forwarded []string
		want      string
	}{
		"the connection": {0, peer, nil, "10.0.0.9"},
		"without trusted proxies the header is void": {0, peer, []string{"203.0.113.7"}, "10.0.0.9"},
		"behind a proxy":             {1, peer, []string{"203.0.113.7"}, "203.0.113.7"},
		"a forged entry comes first": {1, peer, []string{"6.6.6.6, 203.0.113.7"}, "203.0.113.7"},
		"a forged header of its own": {1, peer, []string{"6.6.6.6", "203.0.113.7"}, "203.0.113.7"},
		"behind two proxies":         {2, peer, []string{"6.6.6.6, 203.0.113.7, 10.0.0.1"}, "203.0.113.7"},
		"fewer entries than proxies": {2, peer, []string{"6.6.6.6"}, "10.0.0.9"},
		"no header behind a proxy":   {1, peer, nil, "10.0.0.9"},
		"no address in the header":   {1, peer, []string{"unknown"}, "10.0.0.9"},
		"with a port":                {1, peer, []string{"203.0.113.7:5000"}, "203.0.113.7"},
		"IPv4 in IPv6":               {1, peer, []string{"::ffff:203.0.113.7"}, "203.0.113.7"},
		"IPv6 as its network":        {1, peer, []string{"2001:db8:1:2:3:4:5:6"}, "2001:db8:1:2::/64"},
		"an IPv6 connection":         {0, "[fe80::1%eth0]:4711", nil, "fe80::/64"},
		"an unknown connection":      {0, "@", nil, ""},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeAuth{}
			h := server.New(fakePinger{}, f, &fakeMaps{}, &fakeLineups{}, &fakeDemos{}, &fakeStrats{}, &fakeUsage{}, &fakeNews{}, live.NewHub(), server.Options{TrustedProxies: tc.proxies})
			for path, body := range map[string]string{
				"/auth/login":    `{"username":"alice","password":"x"}`,
				"/auth/register": `{"username":"alice","password":"x","invitationCode":"y"}`,
			} {
				req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				req.RemoteAddr = tc.peer
				for _, value := range tc.forwarded {
					req.Header.Add("X-Forwarded-For", value)
				}
				f.client = "not called"
				h.ServeHTTP(httptest.NewRecorder(), req)
				if f.client != tc.want {
					t.Errorf("%s: client = %q, want %q", path, f.client, tc.want)
				}
			}
		})
	}
}
