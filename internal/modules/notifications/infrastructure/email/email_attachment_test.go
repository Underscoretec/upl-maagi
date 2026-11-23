package email

import (
	"encoding/base64"
	"strings"
	"testing"

	"maagi/internal/modules/notifications/application/interfaces"
)

func TestPrepareMessage_Attachments(t *testing.T) {
	s := &EmailService{fromEmail: "noreply@maagi.test", fromName: "MAAGI"}
	pdf := []byte("%PDF-1.4 receipt bytes")

	plain, err := s.prepareMessage(interfaces.EmailRequest{To: "a@example.com", Subject: "Hi", Body: "<p>x</p>", IsHTML: true})
	if err != nil || !strings.Contains(string(plain), "Content-Type: text/html; charset=UTF-8\r\n\r\n<p>x</p>") {
		t.Fatalf("plain message: %v\n%s", err, plain)
	}

	msg, err := s.prepareMessage(interfaces.EmailRequest{
		To: "a@example.com", Subject: "Receipt", Body: "<p>Paid</p>", IsHTML: true,
		Attachments: []interfaces.Attachment{{Filename: "REC-1.pdf", ContentType: "application/pdf", Content: pdf}},
	})
	if err != nil {
		t.Fatal(err)
	}
	out := string(msg)
	for _, want := range []string{
		"Content-Type: multipart/mixed; boundary=",
		"<p>Paid</p>",
		"Content-Type: application/pdf; name=\"REC-1.pdf\"",
		"Content-Disposition: attachment; filename=\"REC-1.pdf\"",
		base64.StdEncoding.EncodeToString(pdf),
	} {
		if !strings.Contains(out, want) {
			t.Errorf("message lacks %q:\n%s", want, out)
		}
	}
}
