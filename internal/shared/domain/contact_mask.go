package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// maskRune is the character that replaces hidden digits and letters.
const maskRune = "•"

// Owner-facing documents never print an owner's full contact details: the
// phone keeps its country code and last four digits, the email keeps the first
// letter of its local part and domain name plus the domain suffix.

// twoDigitDialCodes are the ITU country calling codes made of two digits. A
// number that starts with a code that is neither "1", "7" nor listed here uses
// a three-digit code. Calling codes are prefix-free, so this is unambiguous.
var twoDigitDialCodes = map[string]bool{
	"20": true, "27": true,
	"30": true, "31": true, "32": true, "33": true, "34": true, "36": true, "39": true,
	"40": true, "41": true, "43": true, "44": true, "45": true, "46": true, "47": true, "48": true, "49": true,
	"51": true, "52": true, "53": true, "54": true, "55": true, "56": true, "57": true, "58": true,
	"60": true, "61": true, "62": true, "63": true, "64": true, "65": true, "66": true,
	"81": true, "82": true, "84": true, "86": true,
	"90": true, "91": true, "92": true, "93": true, "94": true, "95": true, "98": true,
}

// dialCodeLen returns the length of the country calling code at the start of
// an international digit string (no "+"), or 0 when it cannot be one.
func dialCodeLen(digits string) int {
	if digits == "" {
		return 0
	}
	switch digits[0] {
	case '1', '7':
		return 1
	case '0':
		return 0
	}
	if len(digits) >= 2 && twoDigitDialCodes[digits[:2]] {
		return 2
	}
	return 3
}

// MaskPhone partially hides a phone number for owner-facing documents.
//
//	"+2250708626631"      -> "+225 •• •• •• 66 31"
//	"+225 07 08 62 66 31" -> "+225 •• •• •• 66 31"
//
// The country code (international "+" or "00" form) and the last 4 digits are
// kept; the other digits become "•". Spacing of the original is kept; a number
// written without spaces is grouped by pairs. A number without a recognisable
// country code keeps only its last 4 digits, and fewer than 5 digits are
// masked entirely. An input without digits gives "".
func MaskPhone(raw string) string {
	raw = strings.TrimSpace(raw)
	var digits strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	all := digits.String()
	if all == "" {
		return ""
	}

	international := false
	body := all
	switch {
	case strings.HasPrefix(raw, "+"):
		international = true
	case strings.HasPrefix(raw, "00") && len(all) > 2:
		international = true
		body = all[2:]
	}

	ccLen := 0
	if international {
		ccLen = dialCodeLen(body)
		if ccLen > len(body) {
			ccLen = 0
			international = false
		}
	}
	if !international {
		return maskNational(raw, all)
	}
	cc := body[:ccLen]
	national := body[ccLen:]
	if national == "" {
		return "+" + cc
	}
	// The national part's original spacing: the raw text after the country code.
	nationalRaw := rawAfterDigits(raw, len(all)-len(national))
	return "+" + cc + " " + maskNational(nationalRaw, national)
}

// rawAfterDigits returns raw with its first n digits (and what precedes the
// n-th) dropped.
func rawAfterDigits(raw string, n int) string {
	seen := 0
	for i, r := range raw {
		if r >= '0' && r <= '9' {
			seen++
			if seen == n {
				return raw[i+utf8.RuneLen(r):]
			}
		}
	}
	return raw
}

// maskNational masks all but the last 4 digits of digits, using the group
// sizes found in raw (separated by spaces, dashes, dots or parentheses) or
// pairs when raw is a single group.
func maskNational(raw, digits string) string {
	n := len(digits)
	keepFrom := n - 4
	if keepFrom < 0 {
		keepFrom = 0
	}
	if n < 5 {
		keepFrom = n // too short: mask everything
	}
	masked := make([]string, n)
	for i := 0; i < n; i++ {
		if i >= keepFrom {
			masked[i] = string(digits[i])
		} else {
			masked[i] = maskRune
		}
	}

	groups := groupSizes(raw)
	total := 0
	for _, g := range groups {
		total += g
	}
	if len(groups) <= 1 || total != n {
		groups = pairGroups(n)
	}
	var out []string
	pos := 0
	for _, g := range groups {
		out = append(out, strings.Join(masked[pos:pos+g], ""))
		pos += g
	}
	return strings.Join(out, " ")
}

// groupSizes returns the digit-run lengths of s split on non-digits.
func groupSizes(s string) []int {
	var sizes []int
	run := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			run++
			continue
		}
		if run > 0 {
			sizes = append(sizes, run)
			run = 0
		}
	}
	if run > 0 {
		sizes = append(sizes, run)
	}
	return sizes
}

// pairGroups splits n digits into groups of 2; an odd digit leads.
func pairGroups(n int) []int {
	var g []int
	if n%2 == 1 {
		g = append(g, 1)
	}
	for i := 0; i < n/2; i++ {
		g = append(g, 2)
	}
	return g
}

// MaskEmail partially hides an email address for owner-facing documents:
//
//	"koualyna@yahoo.fr"  -> "k•••@y•••.fr"
//	"x@mail.co.uk"       -> "x•••@m•••.co.uk"
//
// It keeps the first letter of the local part, the first letter of the
// domain's first label and everything from that label's first dot (the
// suffix). An invalid or empty address gives "".
func MaskEmail(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.Count(raw, "@") != 1 {
		return ""
	}
	for _, r := range raw {
		if unicode.IsSpace(r) {
			return ""
		}
	}
	local, domainPart, _ := strings.Cut(raw, "@")
	if local == "" || domainPart == "" {
		return ""
	}
	label, suffix := domainPart, ""
	if i := strings.Index(domainPart, "."); i >= 0 {
		label, suffix = domainPart[:i], domainPart[i:]
	}
	if label == "" {
		return ""
	}
	first := func(s string) string {
		r, _ := utf8.DecodeRuneInString(s)
		return string(r)
	}
	return first(local) + "•••@" + first(label) + "•••" + suffix
}
