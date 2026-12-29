package countrypack

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	taxdomain "maagi/internal/modules/tax/domain"
)

// receipt_lookup_ci.go — the receipt_lookup capability of Côte d'Ivoire's country pack (property tax redesign
// P0.4d, section 8). The DGI prints a QR code on its receipts (quittances); it holds a link to the official PDF
// of the receipt on the DGI's tax portal. The link is the only thing the lookup ever sends to the DGI.

// ReceiptLookupFor returns a country's receipt_lookup capability, or false when the pack has none.
func ReceiptLookupFor(countryCode string) (taxdomain.ReceiptLookup, bool) {
	switch strings.ToUpper(strings.TrimSpace(countryCode)) {
	case "CI":
		return ivoryCoastReceiptLookup{}, true
	}
	return nil, false
}

type ivoryCoastReceiptLookup struct{}

const (
	ciReceiptHost = "e-impots.gouv.ci"
	ciReceiptPath = "/services/index/document-qrcode/"
)

var (
	ciLinkToken  = regexp.MustCompile(`^[A-Za-z0-9%._~=+-]{1,512}$`)
	ciLinkNumber = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)
	ciLinkHex    = regexp.MustCompile(`^[0-9A-Fa-f]{1,128}$`)
)

func (ivoryCoastReceiptLookup) AllowedHost() string { return ciReceiptHost }

// ParseLink accepts https://e-impots.gouv.ci/services/index/document-qrcode/id1/<token>/id2/<number>/id3/<hex>
// and nothing else: no other host, scheme, port, user, query, fragment or extra path.
func (ivoryCoastReceiptLookup) ParseLink(raw string) (taxdomain.ReceiptLink, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 2000 {
		return taxdomain.ReceiptLink{}, false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != ciReceiptHost || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		u.ForceQuery || u.Opaque != "" {
		return taxdomain.ReceiptLink{}, false
	}
	path := u.EscapedPath()
	if !strings.HasPrefix(path, ciReceiptPath) {
		return taxdomain.ReceiptLink{}, false
	}
	parts := strings.Split(strings.TrimPrefix(path, ciReceiptPath), "/")
	if len(parts) != 6 || parts[0] != "id1" || parts[2] != "id2" || parts[4] != "id3" {
		return taxdomain.ReceiptLink{}, false
	}
	token, number, hex := parts[1], parts[3], parts[5]
	if dec, err := url.PathUnescape(token); err != nil || strings.Trim(dec, ".") == "" || strings.ContainsAny(dec, "/\\") {
		return taxdomain.ReceiptLink{}, false
	}
	if !ciLinkToken.MatchString(token) || !ciLinkNumber.MatchString(number) || !ciLinkHex.MatchString(hex) {
		return taxdomain.ReceiptLink{}, false
	}
	canonical := "https://" + ciReceiptHost + ciReceiptPath + "id1/" + token + "/id2/" + number + "/id3/" + hex
	return taxdomain.ReceiptLink{Number: number, Canonical: canonical}, true
}

// OfficialDocumentURL is the link with /direct/1: the PDF itself rather than the portal's page.
func (ivoryCoastReceiptLookup) OfficialDocumentURL(link taxdomain.ReceiptLink) string {
	return link.Canonical + "/direct/1"
}

var (
	ciDate        = regexp.MustCompile(`\b(\d{2}/\d{2}/\d{4})\b`)
	ciPostCode    = regexp.MustCompile(`\b(\d{3})\b`)
	ciNCC         = regexp.MustCompile(`\bNCC\s*:[ \t]*([A-Za-z0-9]+)`)
	ciPayer       = regexp.MustCompile(`RAISON SOCIALE\s*:[ \t]*(.+)`)
	ciMode        = regexp.MustCompile(`MODE DE PAIEMENT\s*:[ \t]*(.+)`)
	ciReference   = regexp.MustCompile(`\bREFERENCE\s*:[ \t]*(\S+)`)
	ciAmount      = regexp.MustCompile(`MONTANT DU PAIEMENT\s*:[ \t]*(\d{1,3}(?: \d{3})+|\d+)`)
	ciOperation   = regexp.MustCompile(`DATE OPERATION\s*:[ \t]*(\d{2}/\d{2}/\d{4})`)
	ciRefLine     = regexp.MustCompile(`r[ée]f[ée]rence\s*:[ \t]*(\S+)`)
	ciRow         = regexp.MustCompile(`^\s*(\d+)\s+(\S+)\s+(\d{4})\s+(\d{13})\s+(.+?)\s+(\d{1,3}(?: \d{3})*)\s*$`)
	ciGap         = regexp.MustCompile(`\s{3,}`)
	ciRowsHeading = "IMPOTS ET TAXES PRIS EN CHARGE"
)

func ciUnreadable(why string) error {
	return taxdomain.NewFiscalError(taxdomain.ErrCodeReceiptUnreadable, "the receipt's text is not in the expected layout: "+why)
}

// ciNormalize turns the text into plain lines: non-breaking and narrow spaces become spaces, carriage returns go.
func ciNormalize(text string) []string {
	r := strings.NewReplacer(" ", " ", " ", " ", " ", " ", " ", " ", "\r", "", "\t", "  ", "’", "'")
	return strings.Split(r.Replace(text), "\n")
}

// ciValue cuts a value at the first run of three spaces (the next column of the layout) and trims it. "-" is
// how the receipt prints nothing.
func ciValue(s string) string {
	s = strings.TrimSpace(ciGap.Split(strings.TrimSpace(s), 2)[0])
	if s == "-" {
		return ""
	}
	return s
}

func ciAmountOf(s string) (int64, bool) {
	n, err := strconv.ParseInt(strings.ReplaceAll(s, " ", ""), 10, 64)
	return n, err == nil && n >= 0
}

func ciDateOf(s string) (time.Time, bool) {
	t, err := time.Parse("02/01/2006", s)
	return t, err == nil
}

// nextLine returns the index of the first line at or after i that is not blank, or -1.
func ciNextLine(lines []string, i int) int {
	for ; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) != "" {
			return i
		}
	}
	return -1
}

func ciFindLine(lines []string, from int, label string) int {
	for i := from; i < len(lines); i++ {
		if strings.Contains(lines[i], label) {
			return i
		}
	}
	return -1
}

// ParseReceipt reads the text layer of a DGI receipt of Côte d'Ivoire. The labels of the layout are what it
// follows, so the spacing of the extractor does not matter much: columns may be separated by runs of spaces or by
// one. The post's name shares its lines with the officer's column; it is the text at the left margin.
func (ivoryCoastReceiptLookup) ParseReceipt(text string) (taxdomain.ParsedReceipt, error) {
	lines := ciNormalize(text)
	whole := strings.Join(lines, "\n")
	var out taxdomain.ParsedReceipt
	if !strings.Contains(whole, "QUITTANCE DE PAIEMENT") {
		return out, ciUnreadable("no receipt title")
	}

	// Number, date and accounting period: the line under the labels DATE DU JOUR / PERIODE COMPTABLE / NUMERO DE QUITTANCE.
	if h := ciFindLine(lines, 0, "NUMERO DE QUITTANCE"); h >= 0 {
		if v := ciNextLine(lines, h+1); v >= 0 {
			fields := strings.Fields(lines[v])
			if len(fields) >= 2 {
				if m := ciDate.FindString(lines[v]); m != "" {
					if d, ok := ciDateOf(m); ok {
						out.Date = d
					}
				}
				out.Number = fields[len(fields)-1]
				var mid []string
				for _, f := range fields[:len(fields)-1] {
					if !ciDate.MatchString(f) {
						mid = append(mid, f)
					}
				}
				out.AccountingPeriod = strings.Join(mid, " ")
			}
		}
	}
	if out.Number == "" || ciDate.MatchString(out.Number) {
		if m := ciRefLine.FindStringSubmatch(whole); m != nil {
			out.Number = m[1]
		}
	}
	if out.Date.IsZero() {
		if h := ciFindLine(lines, 0, "DATE DU JOUR"); h >= 0 {
			if m := ciDate.FindString(strings.Join(lines[h:min(h+2, len(lines))], " ")); m != "" {
				out.Date, _ = ciDateOf(m)
			}
		}
	}
	if out.Number == "" || out.Date.IsZero() {
		return out, ciUnreadable("number or date")
	}
	// The reference the receipt prints about itself must be its number.
	if m := ciRefLine.FindStringSubmatch(whole); m != nil && !strings.EqualFold(m[1], out.Number) && ciLooksLikeReceiptNumber(m[1]) {
		return out, ciUnreadable("two receipt numbers")
	}

	// Accounting post: its code is the first three-digit token under CODE DU POSTE COMPTABLE; its name is the text at
	// the left margin under APPELLATION DU POSTE COMPTABLE (the officer's column is on the right).
	h := ciFindLine(lines, 0, "CODE DU POSTE COMPTABLE")
	if h < 0 {
		return out, ciUnreadable("accounting post")
	}
	if v := ciNextLine(lines, h+1); v >= 0 {
		if m := ciPostCode.FindStringSubmatch(lines[v]); m != nil {
			out.PostCode = m[1]
		}
	}
	if out.PostCode == "" {
		return out, ciUnreadable("accounting post code")
	}
	if a := ciFindLine(lines, h, "APPELLATION DU POSTE COMPTABLE"); a >= 0 {
		for i := a + 1; i < len(lines) && i <= a+4; i++ {
			l := lines[i]
			if strings.TrimSpace(l) == "" {
				continue
			}
			if strings.Contains(l, "PARTIE VERSANTE") {
				break
			}
			if len(l)-len(strings.TrimLeft(l, " ")) > 3 {
				continue // the right-hand column
			}
			name := ciValue(l)
			name = strings.TrimSpace(strings.TrimSuffix(name, "SIGICI"))
			out.PostName = name
			break
		}
	}

	if m := ciNCC.FindStringSubmatch(whole); m != nil {
		out.PayerID = m[1]
	}
	if m := ciPayer.FindStringSubmatch(whole); m != nil {
		out.PayerName = ciValue(m[1])
	}
	if m := ciMode.FindStringSubmatch(whole); m != nil {
		v := ciValue(m[1])
		if i := strings.Index(v, "MONTANT DU PAIEMENT"); i >= 0 {
			v = strings.TrimSpace(v[:i])
		}
		out.PaymentMode = v
	}
	if m := ciReference.FindStringSubmatch(whole); m != nil {
		if v := strings.TrimSpace(m[1]); v != "-" {
			out.Reference = v
		}
	}
	if m := ciOperation.FindStringSubmatch(whole); m != nil {
		if d, ok := ciDateOf(m[1]); ok {
			out.OperationDate = &d
		}
	}
	m := ciAmount.FindStringSubmatch(whole)
	if m == nil {
		return out, ciUnreadable("amount")
	}
	amount, ok := ciAmountOf(m[1])
	if !ok || amount <= 0 {
		return out, ciUnreadable("amount")
	}
	out.Amount = amount

	// Rows of section 04.
	s := ciFindLine(lines, 0, ciRowsHeading)
	if s < 0 {
		return out, ciUnreadable("no rows section")
	}
	var sum int64
	for i := s + 1; i < len(lines); i++ {
		l := lines[i]
		if strings.TrimSpace(l) == "" {
			continue
		}
		rm := ciRow.FindStringSubmatch(l)
		if rm == nil {
			if len(out.Rows) > 0 {
				break
			}
			continue // the column headings
		}
		a, ok := ciAmountOf(rm[6])
		if !ok || a <= 0 {
			return out, ciUnreadable("a row's amount")
		}
		out.Rows = append(out.Rows, taxdomain.ParsedReceiptRow{Tax: rm[2], Period: rm[3], ArticleNumber: rm[4],
			Designation: strings.TrimSpace(rm[5]), Amount: a})
		sum += a
	}
	if len(out.Rows) == 0 {
		return out, ciUnreadable("no rows")
	}
	if sum != out.Amount {
		return out, ciUnreadable("the rows do not add up to the amount")
	}
	return out, nil
}

// ciLooksLikeReceiptNumber: the reference printed on top is a receipt number (letters then digits), not the word
// that happens to follow a colon.
func ciLooksLikeReceiptNumber(s string) bool {
	digits := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits++
		}
	}
	return digits >= 6
}
