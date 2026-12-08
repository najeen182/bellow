package notify

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

// fakeReceiver records the last request and answers with status.
type fakeReceiver struct {
	status int
	header http.Header
	body   []byte
}

func (f *fakeReceiver) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.header = r.Header.Clone()
	f.body, _ = io.ReadAll(r.Body)
	if f.status == http.StatusFound {
		http.Redirect(w, r, "http://elsewhere.example.com/", f.status)
		return
	}
	w.WriteHeader(f.status)
}

func newFakeReceiver(t *testing.T, status int, secret string) (*fakeReceiver, *Webhook, string) {
	t.Helper()
	fake := &fakeReceiver{status: status}
	srv := httptest.NewTLSServer(fake)
	t.Cleanup(srv.Close)
	endpoints := map[string]WebhookEndpoint{"ops": {URL: srv.URL + "/hook?token=s3cret", Secret: secret}}
	return fake, NewWebhook(endpoints, srv.Client(), func() time.Time { return t0 }), srv.URL
}

func TestWebhookSendsSignedJSON(t *testing.T) {
	fake, w, _ := newFakeReceiver(t, http.StatusNoContent, "shh")
	if err := w.Send(context.Background(), sample(domain.StatusDegraded), "ops"); err != nil {
		t.Fatal(err)
	}
	timestamp := fake.header.Get(HeaderTimestamp)
	if timestamp != "1796558400" || fake.header.Get(HeaderSignature) != Sign("shh", timestamp, fake.body) {
		t.Errorf("headers %v", fake.header)
	}
	for _, want := range []string{
		`"status":"degraded"`, `"project":"shop"`, `"summary":"Degraded: shop · prod-1 · after 42s · api exited with code 1"`,
		`"from":"api:2","to":"api:2","phase":"failed","state":"exit 1"`, `"logs":"docker logs shop-api-1"`, `"finished":`,
	} {
		if !strings.Contains(string(fake.body), want) {
			t.Errorf("body lacks %s\n%s", want, fake.body)
		}
	}
}

func TestWebhookUnsignedOmitsSignature(t *testing.T) {
	fake, w, _ := newFakeReceiver(t, http.StatusOK, "")
	if err := w.Send(context.Background(), sample(domain.StatusProgressing), "ops"); err != nil {
		t.Fatal(err)
	}
	if fake.header.Get(HeaderSignature) != "" || strings.Contains(string(fake.body), `"finished"`) {
		t.Errorf("headers %v body %s", fake.header, fake.body)
	}
}
