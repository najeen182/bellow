package notify

import (
	"strings"
)

const (
	timeLayout = "2006-01-02 15:04:05 MST"
	indent     = "  "
	columnGap  = 3
)

// Body is the plain-text mail body for m, laid out like the Slack message.
func Body(m Message) string {
	v, r := newView(m), m.Rollout
	var b strings.Builder
	line := func(s string) { b.WriteString(s + crlf) }
	line(v.title)
	line(strings.Join(v.context, separator))
	line("")
	if v.reason != "" {
		line(indent + v.reason)
		line("")
	}
	for _, s := range table(v.rows) {
		line(indent + s)
	}
	line("")
	if v.logs != "" {
		line("Logs:     docker logs " + v.logs)
	}
	line("Started:  " + r.Started.Format(timeLayout))
	if v.finished != "" {
		line("Finished: " + r.Finished.Format(timeLayout))
	}
	return b.String()
}

// table pads services and changes into columns so states line up.
func table(rows []row) []string {
	nameWidth, changeWidth := 0, 0
	for _, r := range rows {
		nameWidth = max(nameWidth, len([]rune(r.service)))
		changeWidth = max(changeWidth, len([]rune(r.change())))
	}
	lines := make([]string, 0, len(rows))
	for _, r := range rows {
		lines = append(lines, pad(r.service, nameWidth)+pad(r.change(), changeWidth)+r.state)
	}
	return lines
}

func pad(s string, width int) string {
	return s + strings.Repeat(" ", width-len([]rune(s))+columnGap)
}
