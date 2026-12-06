package notify

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"mime"
	"mime/quotedprintable"
	"strings"
)

const (
	subjectPrefix = "[bellow] "
	crlf          = "\r\n"
)

// message builds the full mail: headers, then a quoted-printable body.
func (e Email) message(m Message, to string) []byte {
	var b bytes.Buffer
	header := func(name, value string) { b.WriteString(name + ": " + value + crlf) }
	header("From", e.From)
	header("To", to)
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

// Subject is the mail subject for m, e.g. "[bellow] Degraded: shop on prod-1".
func Subject(m Message) string {
	return subjectPrefix + newView(m).title + " on " + clip(m.Server)
}

// messageID makes a unique Message-ID on the sender's domain.
func messageID(from string) string {
	buf := make([]byte, 12)
	_, _ = rand.Read(buf) // crypto/rand.Read never fails on supported platforms
	domainPart := from[strings.LastIndex(from, "@")+1:]
	domainPart = strings.Trim(domainPart, "<> ")
	return "<" + hex.EncodeToString(buf) + "@" + domainPart + ">"
}
