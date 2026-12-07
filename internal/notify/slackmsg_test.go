package notify

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/najeen182/bellow/internal/domain"
)

func slackJSON(t *testing.T, m Message) string {
	t.Helper()
	b, err := json.Marshal(slackPayload(m))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSlackPayload(t *testing.T) {
	got := slackJSON(t, sample(domain.StatusDegraded))
	for _, want := range []string{
		`"color":"#e01e5a"`, `:x: *Degraded: shop*`, `prod-1 · after 42s`,
		`\u003e api exited with code 1`, "*web*\\n`1.0` → `1.1`", `:red_circle: exit 1`,
		"Logs: `docker logs shop-api-1`",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("payload misses %q:\n%s", want, got)
		}
	}
	m := sample(domain.StatusHealthy)
	m.Rollout.Project = "<!channel> & co"
	m.Rollout.Changes[0].To = "web:`x`"
	got = slackJSON(t, m)
	if strings.Contains(got, `\u003c!channel`) || strings.Contains(got, "`x`") {
		t.Errorf("markup not escaped:\n%s", got)
	}
}

func TestSlackTimesUseReaderTimeZone(t *testing.T) {
	got := slackJSON(t, sample(domain.StatusHealthy))
	for _, want := range []string{
		`Started \u003c!date^1796558400^{time_secs}|12:00:00 UTC\u003e`,
		`finished \u003c!date^1796558442^{time_secs}|12:00:42 UTC\u003e`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("payload misses %q:\n%s", want, got)
		}
	}
}

func TestSlackRowsAreCapped(t *testing.T) {
	rows := make([]row, 23)
	blocks := slackRows(rows)
	// 20 rows in sections of 5, then a note for the rest.
	if len(blocks) != 5 || !strings.Contains(slackJSONOf(t, blocks[4]), "and 3 more") {
		t.Errorf("got %d blocks", len(blocks))
	}
}

func slackJSONOf(t *testing.T, v any) string {
	t.Helper()
	b, _ := json.Marshal(v)
	return string(b)
}
