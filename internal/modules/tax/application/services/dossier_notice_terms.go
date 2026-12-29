package services

import (
	"context"
	"strings"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// dossier_notice_terms.go — property tax redesign P0.2e: the instalment terms printed on a DGI notice. The DGI
// prints them in the notice's footer (four instalments for individuals, two for individual enterprises and
// companies; some company notices carry the individual terms). The notice records them, defaulted from the
// taxpayer's category, and the tax file's instalments follow the notice.

// InstalmentTermsOption is one set of instalment terms of the year: the pack's category key, and the due dates
// with the share of each (percent), for the screens to describe ("4 instalments: 15 Mar, ...").
type InstalmentTermsOption struct {
	Terms       string   `json:"terms"`
	Dates       []string `json:"dates"`
	Percentages []int    `json:"percentages"`
}

// instalmentTermsOptions lists the year's instalment splits.
func instalmentTermsOptions(rs *domain.RuleSet) []InstalmentTermsOption {
	out := []InstalmentTermsOption{}
	if rs == nil {
		return out
	}
	for _, sp := range rs.Calendar.InstalmentSplits {
		out = append(out, InstalmentTermsOption{Terms: sp.TaxpayerCategory, Dates: append([]string{}, sp.Dates...), Percentages: append([]int{}, sp.Percentages...)})
	}
	return out
}

// defaultInstalmentTerms is the instalment split category the taxpayer's category gives, empty when unknown.
func defaultInstalmentTerms(rs *domain.RuleSet, taxpayerType string) string {
	if rs == nil {
		return ""
	}
	category, ok := rs.TaxpayerCategories.InstalmentCategoryFor(domain.TaxpayerType(taxpayerType))
	if !ok {
		return ""
	}
	if _, ok := rs.Calendar.InstalmentSplitFor(category); !ok {
		return ""
	}
	return category
}

// SetNoticeInstalmentTerms corrects the instalment terms of a notice to those the DGI printed (P0.2e): the tax file's
// instalments follow the notice, rescheduled from its total. Refused once something pays one of its instalments
// (tax.assessment.instalments_in_use): the notice is then cancelled and recorded again.
func (s *DossierService) SetNoticeInstalmentTerms(ctx context.Context, tenantID, id sharedDomain.ID, terms string, userID sharedDomain.ID) (*NoticeResponse, error) {
	a, err := s.repo.GetAssessment(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if a == nil || a.Status == domain.AssessmentStatusCancelled {
		return nil, domain.NewFiscalError(domain.ErrCodeAssessmentNotFound, "notice not found or cancelled")
	}
	d, err := s.repo.GetDossier(ctx, tenantID, a.DossierID)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierNotFound, "tax file not found")
	}
	if d.Dossier.Status == domain.DossierClosed || d.FiscalYearStatus == string(domain.FiscalYearClosed) {
		return nil, domain.NewFiscalError(domain.ErrCodeDossierClosed, "the tax file is closed")
	}
	rs, _ := s.ruleSets.Get(d.CountryCode, d.RuleSetID)
	terms = strings.TrimSpace(terms)
	var split domain.InstalmentSplit
	ok := false
	if rs != nil && terms != "" {
		split, ok = rs.Calendar.InstalmentSplitFor(terms)
	}
	if !ok {
		return nil, domain.NewFiscalError(domain.ErrCodeInvalidInstalmentTerms, "the year's rules have no such instalment terms")
	}
	schedule, err := domain.ScheduleObligations(a.Total(), split)
	if err != nil {
		return nil, err
	}
	if err := s.repo.RescheduleAssessment(ctx, tenantID, id, terms, d.FiscalYear, schedule, userID); err != nil {
		return nil, err
	}
	if s.expenseLinks != nil {
		if err := s.expenseLinks.ApplyPending(ctx, tenantID, d.Dossier.ID, userID); err != nil {
			return nil, err
		}
	}
	return s.GetNotice(ctx, tenantID, id)
}
