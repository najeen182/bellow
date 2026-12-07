package docker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/najeen182/bellow/internal/tracker"
)

const listJSON = `[
 {"Id":"c1","Image":"nginx:1.27.5","ImageID":"sha256:aaa","Labels":{"com.docker.compose.project":"shop","com.docker.compose.service":"web","com.docker.compose.config-hash":"h1","bellow.enabled":"true","traefik.enable":"true"}},
 {"Id":"c2","Image":"redis","ImageID":"sha256:bbb","Labels":{}},
 {"Id":"c3","Image":"nginx:1.27.5","Labels":{"com.docker.compose.project":"shop","com.docker.compose.service":"web","com.docker.compose.oneoff":"True"}}
]`

const eventsJSON = `{"Action":"create","Actor":{"ID":"c9","Attributes":{"name":"shop-web-1","image":"nginx:1.27.6","com.docker.compose.project":"shop","com.docker.compose.service":"web","com.docker.compose.image":"sha256:ccc"}},"timeNano":1796567957000000001}
{"Action":"die","Actor":{"ID":"c9","Attributes":{"exitCode":"3","com.docker.compose.project":"shop","com.docker.compose.service":"web"}},"timeNano":1796567958000000002}
{"Action":"start","Actor":{"ID":"x","Attributes":{"name":"not-compose"}},"timeNano":1796567959000000003}
`

func fakeDocker(t *testing.T) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case containersPath:
			_, _ = fmt.Fprint(w, listJSON)
		case eventsPath:
			if !strings.Contains(r.URL.Query().Get("filters"), "health_status") {
				t.Error("events asked without filters")
			}
			_, _ = fmt.Fprint(w, eventsJSON)
		case "/containers/c9/json":
			_, _ = fmt.Fprint(w, `{"Image":"sha256:ccc","Config":{"Healthcheck":{"Test":["CMD","true"]}}}`)
		case "/containers/nohc/json":
			_, _ = fmt.Fprint(w, `{"Image":"sha256:ddd","Config":{"Healthcheck":{"Test":["NONE"]}}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	c, err := New(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestContainersSkipsNonComposeAndOneOffs(t *testing.T) {
	list, err := fakeDocker(t).Containers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Key() != "shop/web" || list[0].ImageID != "sha256:aaa" || list[0].ConfigHash != "h1" ||
		len(list[0].Labels) != 1 || list[0].Labels["bellow.enabled"] != "true" {
		t.Errorf("got %+v", list)
	}
}

func TestEvents(t *testing.T) {
	var got []tracker.Event
	last, err := fakeDocker(t).Events(context.Background(), time.Unix(0, 0), func(e tracker.Event) { got = append(got, e) })
	if err == nil {
		t.Fatal("a closed stream should be an error")
	}
	if len(got) != 2 || got[0].Action != tracker.ActionCreate || got[1].ExitCode != 3 {
		t.Fatalf("got %+v", got)
	}
	if got[0].Container.Image != "nginx:1.27.6" || got[0].Container.ImageID != "sha256:ccc" {
		t.Errorf("create event %+v", got[0].Container)
	}
	if last.UnixNano() != 1796567959000000003 {
		t.Errorf("resume point %d", last.UnixNano())
	}
	if sinceParam(last) != "1796567959.000000004" {
		t.Errorf("since = %s", sinceParam(last))
	}
}
