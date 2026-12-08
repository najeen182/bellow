package config

import (
	"strings"
	"testing"
)

const pinned = valid + `projects:
  shop:
    slack: [shop-deploys]
    email: [team@example.com]
`

func TestProjectsPolicy(t *testing.T) {
	cfg, err := Parse([]byte(pinned), "test")
	if err != nil {
		t.Fatal(err)
	}
	p := cfg.Policy()
	if !p.Allows("shop", "email", "team@example.com") || p.Allows("shop", "email", "intruder@example.com") {
		t.Errorf("shop not pinned: %+v", p)
	}
	if !p.Allows("blog", "email", "anyone@example.org") {
		t.Error("unlisted project should only follow the global lists")
	}
}

func TestProjectsErrors(t *testing.T) {
	tests := map[string]struct{ from, to, want string }{
		"no targets":     {"    slack: [shop-deploys]\n    email: [team@example.com]\n", "    {}\n", "list slack, email or webhook"},
		"bad address":    {"email: [team@example.com]", "email: [\"Team <team@example.com>\"]", "projects.shop.email"},
		"bad channel":    {"slack: [shop-deploys]", "slack: [\"Shop Deploys\"]", "projects.shop.slack"},
		"outside global": {"from: bellow@example.com", "from: bellow@example.com\n  allowed_domains: [example.org]", "outside the global allow list"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(strings.Replace(pinned, tt.from, tt.to, 1)), "test")
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want error containing %q", err, tt.want)
			}
		})
	}
}
