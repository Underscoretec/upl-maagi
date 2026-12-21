package modules

import (
	"context"
	"fmt"
	"strings"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"
)

// payment_link_wiring.go — delivery adapters for payment links (pay without
// signing in). Each channel implements financialServices.PaymentLinkNotifier;
// email ships first (SMTP works today), SMS and WhatsApp plug in the same way.

// paymentLinkEmailNotifier sends a link with the payment_link_{en,fr} template,
// in the renter's language.
type paymentLinkEmailNotifier struct {
	emailService notificationInterfaces.EmailService
}

func (paymentLinkEmailNotifier) Channel() string { return "email" }

func (n paymentLinkEmailNotifier) Send(ctx context.Context, msg financialServices.PaymentLinkMessage) error {
	locale := strings.ToLower(msg.Contact.Language)
	if locale != "fr" && locale != "en" {
		locale = "fr"
	}
	agency := msg.AgencyName
	if agency == "" {
		agency = "MAAGI"
	}
	name := strings.TrimSpace(msg.Contact.AddressedAs(locale, sharedDomain.PartyTitlesShown(ctx, msg.TenantID)))
	if name == "" {
		name = map[string]string{"fr": "Cher locataire", "en": "Dear tenant"}[locale]
	}
	subject := map[string]string{
		"fr": "Payez votre loyer en ligne — " + agency,
		"en": "Pay your rent online — " + agency,
	}[locale]
	data := map[string]interface{}{
		"RenterName":    name,
		"AgencyName":    agency,
		"PropertyLabel": msg.Contact.PropertyLabel,
		"PaymentURL":    msg.URL,
		"ExpiresAt":     formatLinkExpiry(msg.ExpiresAt, locale),
		"CurrentYear":   time.Now().Year(),
	}
	if nt := msg.Notice; nt != nil {
		// Sent with a rent notice: the email announces the notice too.
		subject = map[string]string{
			"fr": "Votre avis d'échéance " + nt.StatementNumber + " — payez en ligne",
			"en": "Your rent notice " + nt.StatementNumber + " — pay online",
		}[locale]
		data["NoticeNumber"] = nt.StatementNumber
		data["NoticePeriod"] = formatAvisPeriod(nt.PeriodStart, locale)
		data["NoticeAmount"] = formatLinkAmount(nt.AmountDue, nt.Currency)
		data["NoticeDueDate"] = formatLinkDate(nt.DueDate, locale)
	}
	_, err := n.emailService.SendLocalizedTemplatedEmail(ctx, "payment_link", locale, subject, msg.Contact.Email, data)
	return err
}

// formatLinkAmount renders minor units in the currency's own decimals, with
// thousands grouped ("150 000 XOF").
func formatLinkAmount(minor int64, currency string) string {
	amount := sharedDomain.Money{Amount: minor, Currency: currency}.FormatAmount()
	whole, frac := amount, ""
	if i := strings.IndexByte(amount, '.'); i >= 0 {
		whole, frac = amount[:i], amount[i:]
	}
	neg := strings.HasPrefix(whole, "-")
	whole = strings.TrimPrefix(whole, "-")
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteRune(' ')
		}
		b.WriteRune(r)
	}
	out := b.String() + frac
	if neg {
		out = "-" + out
	}
	return strings.TrimSpace(out + " " + currency)
}

// formatLinkDate renders a due date (a calendar day).
func formatLinkDate(t time.Time, locale string) string {
	if locale == "fr" {
		return t.UTC().Format("02/01/2006")
	}
	return t.UTC().Format("Jan 2, 2006")
}

// formatLinkExpiry renders the expiry for the message, in UTC (the link page
// shows it in the reader's own time zone).
func formatLinkExpiry(t time.Time, locale string) string {
	if locale == "fr" {
		return t.UTC().Format("02/01/2006 15:04") + " (UTC)"
	}
	return t.UTC().Format("Jan 2, 2006 15:04") + " (UTC)"
}

// ─── SMS and WhatsApp ─────────────────────────────────────────────────────────

// paymentLinkText is the short message sent by SMS / WhatsApp, in the renter's
// language: agency, link, expiry. Kept short enough for one SMS with a link.
func paymentLinkText(msg financialServices.PaymentLinkMessage) string {
	agency := msg.AgencyName
	if agency == "" {
		agency = "MAAGI"
	}
	if nt := msg.Notice; nt != nil {
		// Sent with a rent notice: amount and due date first, then the link.
		amount := formatLinkAmount(nt.AmountDue, nt.Currency)
		if strings.ToLower(msg.Contact.Language) == "en" {
			return fmt.Sprintf("%s: rent notice %s, %s due by %s. Pay online, no account needed: %s",
				agency, nt.StatementNumber, amount, formatLinkDate(nt.DueDate, "en"), msg.URL)
		}
		return fmt.Sprintf("%s : avis d'échéance %s, %s à payer avant le %s. Payez en ligne, sans compte : %s",
			agency, nt.StatementNumber, amount, formatLinkDate(nt.DueDate, "fr"), msg.URL)
	}
	if strings.ToLower(msg.Contact.Language) == "en" {
		return fmt.Sprintf("%s: pay your rent online, no account needed: %s (valid until %s UTC)",
			agency, msg.URL, msg.ExpiresAt.UTC().Format("Jan 2 15:04"))
	}
	return fmt.Sprintf("%s : payez votre loyer en ligne, sans compte : %s (valable jusqu'au %s UTC)",
		agency, msg.URL, msg.ExpiresAt.UTC().Format("02/01 15:04"))
}

// dialCodes maps the countries served today to their calling code, to complete
// renter numbers stored without one.
var dialCodes = map[string]string{
	"CI": "+225", "SN": "+221", "BJ": "+229", "BF": "+226", "ML": "+223",
	"NE": "+227", "TG": "+228", "GW": "+245", "CM": "+237", "GN": "+224",
}

// internationalPhone returns the number in +<code><number> form, using the
// agency's country for numbers stored without a calling code. "" when unusable.
func internationalPhone(phone, country string) string {
	p := strings.NewReplacer(" ", "", "-", "", ".", "", "(", "", ")", "").Replace(strings.TrimSpace(phone))
	if p == "" {
		return ""
	}
	if strings.HasPrefix(p, "+") {
		return p
	}
	if strings.HasPrefix(p, "00") {
		return "+" + p[2:]
	}
	code := dialCodes[strings.ToUpper(country)]
	if code == "" {
		return ""
	}
	if digits := strings.TrimPrefix(code, "+"); strings.HasPrefix(p, digits) && len(p) > len(digits)+7 {
		return "+" + p
	}
	return code + p
}

// paymentLinkPhoneNotifier sends a link by SMS or WhatsApp.
type paymentLinkPhoneNotifier struct {
	channel  string // "sms" | "whatsapp"
	sms      notificationInterfaces.SMSService
	whatsApp notificationInterfaces.WhatsAppService
	country  func(ctx context.Context, tenantID sharedDomain.ID) string
}

func (n paymentLinkPhoneNotifier) Channel() string { return n.channel }

func (n paymentLinkPhoneNotifier) Send(ctx context.Context, msg financialServices.PaymentLinkMessage) error {
	to := internationalPhone(msg.Contact.Phone, n.country(ctx, msg.TenantID))
	if to == "" {
		return financialServices.ErrPaymentLinkNoRecipient
	}
	text := paymentLinkText(msg)
	if n.channel == "whatsapp" {
		_, err := n.whatsApp.Send(ctx, notificationInterfaces.WhatsAppMessage{
			To: to, Text: text, Template: "payment_link", Language: msg.Contact.Language,
			Params: map[string]string{"agency": msg.AgencyName, "url": msg.URL},
		})
		return err
	}
	_, err := n.sms.SendSMS(ctx, notificationInterfaces.SMSRequest{To: to, Message: text})
	return err
}

// ─── Receipts (payments made through a link) ──────────────────────────────────

// SendReceipt emails the receipt with the PDF attached (when the email service
// can attach files and the PDF was loaded).
func (n paymentLinkEmailNotifier) SendReceipt(ctx context.Context, msg financialServices.PaymentReceiptMessage) error {
	locale := strings.ToLower(msg.Contact.Language)
	if locale != "fr" && locale != "en" {
		locale = "fr"
	}
	agency := msg.AgencyName
	if agency == "" {
		agency = "MAAGI"
	}
	name := strings.TrimSpace(msg.Contact.AddressedAs(locale, sharedDomain.PartyTitlesShown(ctx, msg.TenantID)))
	if name == "" {
		name = map[string]string{"fr": "Cher locataire", "en": "Dear tenant"}[locale]
	}
	subject := map[string]string{
		"fr": "Reçu " + msg.ReceiptNumber + " — paiement reçu",
		"en": "Receipt " + msg.ReceiptNumber + " — payment received",
	}[locale]
	data := map[string]interface{}{
		"RenterName":    name,
		"AgencyName":    agency,
		"PropertyLabel": msg.Contact.PropertyLabel,
		"Amount":        formatLinkAmount(msg.Amount, msg.Currency),
		"ReceiptNumber": msg.ReceiptNumber,
		"PaidAt":        formatLinkDate(msg.PaidAt, locale),
		"HasPDF":        false,
		"CurrentYear":   time.Now().Year(),
	}
	if sender, ok := n.emailService.(notificationInterfaces.LocalizedAttachmentEmailSender); ok && len(msg.PDF) > 0 {
		data["HasPDF"] = true
		_, err := sender.SendLocalizedTemplatedEmailWithAttachments(ctx, "payment_receipt", locale, subject, msg.Contact.Email, data,
			[]notificationInterfaces.Attachment{{Filename: msg.ReceiptNumber + ".pdf", ContentType: "application/pdf", Content: msg.PDF}})
		return err
	}
	_, err := n.emailService.SendLocalizedTemplatedEmail(ctx, "payment_receipt", locale, subject, msg.Contact.Email, data)
	return err
}

// paymentReceiptText is the SMS / WhatsApp confirmation: amount and receipt
// number. The PDF is on the payment page and in the portal.
func paymentReceiptText(msg financialServices.PaymentReceiptMessage) string {
	agency := msg.AgencyName
	if agency == "" {
		agency = "MAAGI"
	}
	amount := formatLinkAmount(msg.Amount, msg.Currency)
	if strings.ToLower(msg.Contact.Language) == "en" {
		return fmt.Sprintf("%s: payment of %s received, thank you. Receipt %s. Download it from the payment page.", agency, amount, msg.ReceiptNumber)
	}
	return fmt.Sprintf("%s : paiement de %s reçu, merci. Reçu %s, téléchargeable depuis la page de paiement.", agency, amount, msg.ReceiptNumber)
}

// SendReceipt sends the receipt confirmation by SMS or WhatsApp.
func (n paymentLinkPhoneNotifier) SendReceipt(ctx context.Context, msg financialServices.PaymentReceiptMessage) error {
	to := internationalPhone(msg.Contact.Phone, n.country(ctx, msg.TenantID))
	if to == "" {
		return financialServices.ErrPaymentLinkNoRecipient
	}
	text := paymentReceiptText(msg)
	if n.channel == "whatsapp" {
		_, err := n.whatsApp.Send(ctx, notificationInterfaces.WhatsAppMessage{
			To: to, Text: text, Template: "payment_receipt", Language: msg.Contact.Language,
			Params: map[string]string{"agency": msg.AgencyName, "receipt": msg.ReceiptNumber},
		})
		return err
	}
	_, err := n.sms.SendSMS(ctx, notificationInterfaces.SMSRequest{To: to, Message: text})
	return err
}

// paymentLinkReceiptDelivery implements financialServices.ReceiptDeliverer:
// the receipt of a payment made through a link goes to the renter on the
// link's channel, with the saved PDF attached by email.
type paymentLinkReceiptDelivery struct {
	links *financialServices.PaymentLinkService
	pdf   interface {
		GetDocumentPDF(ctx context.Context, documentID, tenantID sharedDomain.ID) ([]byte, error)
	}
}

func (d paymentLinkReceiptDelivery) DeliverReceipt(ctx context.Context, tenantID sharedDomain.ID, payment *financialDomain.Payment, receipt *financialDomain.Receipt) error {
	paidAt := receipt.IssuedAt
	load := func(ctx context.Context) ([]byte, error) {
		if d.pdf == nil || receipt.DocumentID == nil || receipt.DocumentID.IsEmpty() {
			return nil, fmt.Errorf("no receipt document")
		}
		return d.pdf.GetDocumentPDF(ctx, *receipt.DocumentID, tenantID)
	}
	_, err := d.links.SendReceipt(ctx, tenantID, financialServices.PaymentReceiptInfo{
		PaymentID: payment.ID, ReceiptNumber: receipt.ReceiptNumber,
		Amount: receipt.Amount.Amount, Currency: receipt.Amount.Currency, PaidAt: paidAt,
	}, load)
	return err
}
