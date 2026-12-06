package notify

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/najeen182/bellow/internal/domain"
)

const (
	// SlackAPI is Slack's Web API.
	SlackAPI      = "https://slack.com/api"
	postMethod    = "/chat.postMessage"
	updateMethod  = "/chat.update"
	keepPostedFor = 24 * time.Hour
)

// posted is a progressing message that the result will replace.
type posted struct {
	channelID string
	ts        string
	at        time.Time
}

// Slack posts with a bot token, so labels can name any channel the bot is
// in. A rollout's result replaces its progressing message, the way Argo CD
// updates a sync, instead of adding a second one.
type Slack struct {
	token   string
	client  *http.Client
	baseURL string
	mu      sync.Mutex
	posts   map[string]posted
}

// NewSlack returns a Slack notifier. baseURL is SlackAPI except in tests.
func NewSlack(token string, client *http.Client, baseURL string) *Slack {
	return &Slack{token: token, client: client, baseURL: baseURL, posts: map[string]posted{}}
}

// Send posts m to channel, or updates the progressing message posted there
// for the same rollout.
func (s *Slack) Send(ctx context.Context, m Message, channel string) error {
	key := m.Rollout.Key() + "|" + channel
	payload := slackPayload(m)
	s.mu.Lock()
	prev, update := s.posts[key]
	s.mu.Unlock()

	if update {
		payload["channel"], payload["ts"] = prev.channelID, prev.ts
		_, err := s.call(ctx, updateMethod, payload)
		if !isMessageGone(err) {
			if err == nil {
				s.forget(key)
			}
			return err
		}
		s.forget(key) // deleted by someone; post a fresh one instead
		delete(payload, "ts")
	}
	payload["channel"] = channel
	resp, err := s.call(ctx, postMethod, payload)
	if err != nil {
		return err
	}
	if m.Rollout.Status == domain.StatusProgressing {
		s.remember(key, posted{channelID: resp.Channel, ts: resp.TS, at: m.At})
	} else {
		s.forget(key)
	}
	return nil
}

// remember keeps a progressing post, dropping ones too old to matter so
// rollouts that never finish do not pile up.
func (s *Slack) remember(key string, p posted) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, old := range s.posts {
		if p.at.Sub(old.at) > keepPostedFor {
			delete(s.posts, k)
		}
	}
	s.posts[key] = p
}

func (s *Slack) forget(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.posts, key)
}
