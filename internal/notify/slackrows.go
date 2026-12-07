package notify

import (
	"fmt"

	"github.com/najeen182/bellow/internal/domain"
)

const (
	// slackTextLimit is Slack's limit for one text object.
	slackTextLimit = 3000
	// rowsPerSection fits Slack's limit of 10 fields per section, two per row.
	rowsPerSection = 5
	// maxRows keeps a big stack under Slack's 50 blocks per message.
	maxRows = 20
)

var phaseIcons = map[domain.Phase]string{
	domain.PhaseStarting: ":hourglass_flowing_sand:",
	domain.PhaseReady:    ":large_green_circle:",
	domain.PhaseFailed:   ":red_circle:",
}

// slackRows lays out one service per row: name and versions on the left,
// state on the right.
func slackRows(rows []row) []any {
	shown := rows
	if len(shown) > maxRows {
		shown = shown[:maxRows]
	}
	var blocks []any
	for start := 0; start < len(shown); start += rowsPerSection {
		end := min(start+rowsPerSection, len(shown))
		var fields []any
		for _, r := range shown[start:end] {
			fields = append(fields,
				slackText("*"+slackEscape(r.service)+"*\n"+slackChange(r)),
				slackText(phaseIcons[r.phase]+" "+slackEscape(r.state)))
		}
		blocks = append(blocks, map[string]any{"type": "section", "fields": fields})
	}
	if hidden := len(rows) - len(shown); hidden > 0 {
		blocks = append(blocks, slackContext(fmt.Sprintf("and %d more", hidden)))
	}
	return blocks
}

func slackChange(r row) string {
	if r.redeploy {
		return slackCode(r.to) + " redeployed"
	}
	switch r.from {
	case "":
		return "new " + slackCode(r.to)
	case r.to:
		return slackCode(r.to) + " config changed"
	default:
		return slackCode(r.from) + " → " + slackCode(r.to)
	}
}
