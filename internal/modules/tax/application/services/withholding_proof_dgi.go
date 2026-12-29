package services

import (
	"context"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"
)

// withholding_proof_dgi.go — renter withholding the DGI already applied (property tax redesign P0.5d2). Part 3 of a
// recorded DGI account statement lists the tax a renter withheld and the DGI applied to the owner's notices, with the
// renter's taxpayer number. A withholding proof of the same owner, renter (by taxpayer number) and fiscal year is
// flagged "on the DGI statement". The flag changes nothing: the proof is verified and credited as before, with the
// renter's documents (WH-d); the agency decides what the DGI's line is worth to it.

// AppliedWithholding is one Part 3 line of a recorded statement.
type AppliedWithholding = interfaces.AppliedWithholding

// AppliedWithholdingReader reads the Part 3 lines of the owners' recorded statements.
type AppliedWithholdingReader interface {
	AppliedWithholdingsForOwners(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) ([]AppliedWithholding, error)
}

// WithholdingDgiStatement says a recorded DGI account statement lists the renter's withholding for the proof's year.
type WithholdingDgiStatement struct {
	StatementID    sharedDomain.ID `json:"statement_id"`
	StatementAt    time.Time       `json:"statement_at"`
	FiscalYear     int             `json:"fiscal_year"`
	AppliedAmount  int64           `json:"applied_amount"`
	ReceiptNumbers []string        `json:"receipt_numbers"`
}

// WithAppliedWithholdings wires the flag from DGI statements; without it proofs carry no dgi_statement.
func (s *WithholdingProofService) WithAppliedWithholdings(r AppliedWithholdingReader) *WithholdingProofService {
	s.applied = r
	return s
}

func normalizeTaxNumber(n string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", ".", "", "-", "").Replace(strings.TrimSpace(n)))
}

// proofFiscalYears are the fiscal years a proof's rent falls in.
func proofFiscalYears(from, to string) []int {
	var out []int
	for _, d := range []string{from, to} {
		if t, err := time.Parse("2006-01-02", d); err == nil {
			y := t.Year()
			if len(out) == 0 || out[len(out)-1] != y {
				out = append(out, y)
			}
		}
	}
	return out
}

// FlagDgiStatements sets dgi_statement on each proof whose owner's latest recorded statement listing the renter's
// taxpayer number in Part 3 covers one of the proof's fiscal years. A renter without taxpayer number cannot be matched.
func FlagDgiStatements(items []WithholdingProofResponse, lines []AppliedWithholding) {
	type key struct {
		owner sharedDomain.ID
		payer string
		year  int
	}
	flags := map[key]*WithholdingDgiStatement{}
	for _, l := range lines {
		k := key{l.OwnerID, normalizeTaxNumber(l.PayerAccountNumber), l.FiscalYear}
		if k.payer == "" || k.year == 0 {
			continue
		}
		f, ok := flags[k]
		if !ok {
			f = &WithholdingDgiStatement{StatementID: l.StatementID, StatementAt: l.StatementAt, FiscalYear: l.FiscalYear, ReceiptNumbers: []string{}}
			flags[k] = f
		}
		if l.StatementID != f.StatementID {
			continue // lines come newest statement first: keep the latest statement's
		}
		f.AppliedAmount += l.AppliedAmount
		if l.ReceiptNumber != "" {
			f.ReceiptNumbers = append(f.ReceiptNumbers, l.ReceiptNumber)
		}
	}
	for i := range items {
		payer := normalizeTaxNumber(items[i].RenterTaxNumber)
		if payer == "" {
			continue
		}
		for _, y := range proofFiscalYears(items[i].PeriodFrom, items[i].PeriodTo) {
			if f, ok := flags[key{items[i].OwnerID, payer, y}]; ok {
				items[i].DgiStatement = f
				break
			}
		}
	}
}

func (s *WithholdingProofService) flagDgi(ctx context.Context, tenantID sharedDomain.ID, items []WithholdingProofResponse) error {
	if s.applied == nil || len(items) == 0 {
		return nil
	}
	seen := map[sharedDomain.ID]bool{}
	var owners []sharedDomain.ID
	for _, it := range items {
		if !seen[it.OwnerID] {
			seen[it.OwnerID] = true
			owners = append(owners, it.OwnerID)
		}
	}
	lines, err := s.applied.AppliedWithholdingsForOwners(ctx, tenantID, owners)
	if err != nil {
		return err
	}
	FlagDgiStatements(items, lines)
	return nil
}
