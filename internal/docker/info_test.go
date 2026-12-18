package docker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServicesAsksInfoFirst(t *testing.T) {
	tests := []struct {
		name         string
		info         string // empty: the proxy blocks /info
		services     int    // status the proxy gives /services
		want         int
		wantErr      bool
		wantServices bool
	}{
		{"not in a swarm", `{"Swarm":{"LocalNodeState":"inactive"}}`, http.StatusForbidden, 0, false, false},
		{"swarm worker", `{"Swarm":{"LocalNodeState":"active","ControlAvailable":false}}`, http.StatusForbidden, 0, false, false},
		{"swarm manager", `{"Swarm":{"LocalNodeState":"active","ControlAvailable":true}}`, http.StatusOK, 1, false, true},
		{"info blocked, services allowed", "", http.StatusOK, 1, false, true},
		{"info and services blocked", "", http.StatusForbidden, 0, true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			asked := false
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.URL.Path == infoPath && tt.info != "":
					_, _ = fmt.Fprint(w, tt.info)
				case r.URL.Path == servicesPath && tt.services == http.StatusOK:
					asked = true
					_, _ = fmt.Fprint(w, "["+serviceJSON+"]")
				case r.URL.Path == servicesPath:
					asked = true
					http.Error(w, "forbidden", tt.services)
				default:
					http.Error(w, "forbidden", http.StatusForbidden)
				}
			}))
			t.Cleanup(srv.Close)
			c, err := New(srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			list, err := c.Services(context.Background())
			if len(list) != tt.want || (err != nil) != tt.wantErr || asked != tt.wantServices {
				t.Errorf("got %d services, err %v, asked services %v", len(list), err, asked)
			}
		})
	}
}
