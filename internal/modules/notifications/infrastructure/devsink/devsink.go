// Package devsink delivers SMS and WhatsApp messages to the local mail catcher
// (MailHog) instead of a phone, for development and live tests: each message
// becomes a plain-text email to <digits>@<channel>.local, so it can be read
// (and its links clicked) in the same inbox as the app's emails. Used only by
// the "mock" SMS / WhatsApp providers; never in production.
package devsink

import (
	"fmt"
	"net/smtp"
	"strings"
	"time"
)

// Message is one message to deliver to the sink.
type Message struct {
	Channel string // "sms" | "whatsapp"
	To      string // E.164 phone number
	From    string // sender id / number shown in the subject
	Body    string
}

// Address returns the sink address used for a phone number on a channel,
// e.g. 2250707123456@sms.local.
func Address(channel, phone string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)
	return digits + "@" + channel + ".local"
}

// Deliver sends the message to the SMTP sink at addr (host:port).
func Deliver(addr string, m Message) (string, error) {
	if addr == "" {
		return "", fmt.Errorf("devsink: no SMTP address configured")
	}
	to := Address(m.Channel, m.To)
	id := fmt.Sprintf("%s-%d", m.Channel, time.Now().UnixNano())
	subject := fmt.Sprintf("%s to %s", strings.ToUpper(m.Channel), m.To)
	if m.From != "" {
		subject += " from " + m.From
	}
	raw := "From: " + m.Channel + "-sink@maagi.local\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"Message-ID: <" + id + "@maagi.local>\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"\r\n" + m.Body + "\r\n"
	if err := smtp.SendMail(addr, nil, m.Channel+"-sink@maagi.local", []string{to}, []byte(raw)); err != nil {
		return "", fmt.Errorf("devsink: %w", err)
	}
	return id, nil
}
