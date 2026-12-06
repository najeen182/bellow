package notify

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"strings"

	"github.com/najeen182/bellow/internal/domain"
)

const (
	subjectPrefix = "[bellow] "
	crlf          = "\r\n"
	timeLayout    = "2006-01-02 15:04:05 MST"
)

// message builds the full mail: headers, then a quoted-printable body.
func (e Email) message(m Message) []byte {
	var b bytes.Buffer
	header := func(name, value string) { b.WriteString(name + ": " + value + crlf) }
	header("From", e.From)
	header("To", strings.Join(e.To, ", "))
	header("Subject", mime.QEncoding.Encode("utf-8", Subject(m)))
	header("Date", m.At.Format("Mon, 02 Jan 2006 15:04:05 -0700"))
	header("Message-ID", messageID(e.From))
	header("MIME-Version", "1.0")
	header("Content-Type", "text/plain; charset=utf-8")
	header("Content-Transfer-Encoding", "quoted-printable")
	b.WriteString(crlf)

	qp := quotedprintable.NewWriter(&b)
	_, _ = qp.Write([]byte(Body(m))) // writes to a bytes.Buffer do not fail
	_ = qp.Close()
	return b.Bytes()
}

// Subject is the mail subject for m.
func Subject(m Message) string {
	return fmt.Sprintf("%s%s %s on %s", subjectPrefix, clip(m.Rollout.Project), m.Rollout.Status, clip(m.Server))
}

// Body is the plain-text mail body for m.
func Body(m Message) string {
	r := m.Rollout
	var b strings.Builder
	b.WriteString(Headline(m) + crlf + crlf)
	for _, line := range ChangeLines(r) {
		b.WriteString("  " + line + crlf)
	}
	b.WriteString(crlf + "Started:  " + r.Started.Format(timeLayout) + crlf)
	if r.Status != domain.StatusProgressing {
		b.WriteString("Finished: " + r.Finished.Format(timeLayout) + crlf)
	}
	return b.String()
}

// messageID makes a unique Message-ID on the sender's domain.
func messageID(from string) string {
	buf := make([]byte, 12)
	_, _ = rand.Read(buf) // crypto/rand.Read never fails on supported platforms
	domainPart := from[strings.LastIndex(from, "@")+1:]
	domainPart = strings.Trim(domainPart, "<> ")
	return "<" + hex.EncodeToString(buf) + "@" + domainPart + ">"
}
