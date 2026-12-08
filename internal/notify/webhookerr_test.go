package notify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

func TestWebhookErrorsHideURL(t *testing.T) {
	tests := map[string]struct {
		status int
		name   string
		want   string
	}{
		"server error": {http.StatusInternalServerError, "ops", "webhook ops: 500"},
		"redirect":     {http.StatusFound, "ops", "webhook ops: 302"},
		"unknown":      {http.StatusOK, "pager", "webhook pager is not configured"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, w, url := newFakeReceiver(t, tt.status, "")
			err := w.Send(context.Background(), sample(domain.StatusHealthy), tt.name)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want %q", err, tt.want)
			}
			if strings.Contains(err.Error(), url) || strings.Contains(err.Error(), "s3cret") {
				t.Errorf("error leaks the URL: %v", err)
			}
		})
	}
}

func TestWebhookUnreachableHidesURL(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	endpoint := srv.URL + "/hook?token=s3cret"
	srv.Close()
	w := NewWebhook(map[string]WebhookEndpoint{"ops": {URL: endpoint}}, srv.Client(), time.Now)
	err := w.Send(context.Background(), sample(domain.StatusHealthy), "ops")
	if err == nil || strings.Contains(err.Error(), "s3cret") || strings.Contains(err.Error(), srv.URL) {
		t.Errorf("got %v", err)
	}
}
