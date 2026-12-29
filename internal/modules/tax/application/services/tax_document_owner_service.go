package services

import (
	"context"
	"sort"
	"strings"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_document_owner_service.go — collecting documents on the owner's behalf (property tax redesign P0.5b2). The
// owner's tax authorization lets the agency obtain documents from the tax authority (a clause of the signed contract,
// or the owner's approval in the portal); the visit sheet lists, per accounting post, what to obtain and for whom;
// requests to the owner are the exception: one message, an upload per document in the portal, one reminder after
// OwnerReminderAfter.

// OwnerReminderAfter is how long after a request to the owner the reminder goes (RG4).
const OwnerReminderAfter = 7 * 24 * time.Hour

// DocumentRequestNotifier sends the owner the message of a request (reminder: the reminder of it), and the message
// asking them to approve a proposed authorization.
type DocumentRequestNotifier interface {
	NotifyDocumentRequest(ctx context.Context, tenantID, requestID sharedDomain.ID, reminder bool) error
	NotifyAuthorizationProposed(ctx context.Context, tenantID, authorizationID sharedDomain.ID) error
}

// OwnerFileLinkExpiry is how long a link to a document opened from the owner portal works.
const OwnerFileLinkExpiry = 15 * time.Minute

// WithFileLinks adds the links to stored files, so the owner can open the documents the agency holds.
func (s *TaxDocumentService) WithFileLinks(l OwnerTaxFileLinks) *TaxDocumentService {
	s.fileLinks = l
	return s
}

// TaxpayerAccountNumbers reads a taxpayer's account number at the tax authority (the NCC), audited as read for the
// reason given.
type TaxpayerAccountNumbers func(ctx context.Context, tenantID, profileID, by sharedDomain.ID, reason string) (string, error)

// WithAuthorizations adds the owners' tax authorizations: asking the tax office then needs one covering the documents.
func (s *TaxDocumentService) WithAuthorizations(a interfaces.TaxAuthorizationRepository) *TaxDocumentService {
	s.auths = a
	return s
}

// WithOwnerRequests adds the owner messages of requests to the owner and their reminders.
func (s *TaxDocumentService) WithOwnerRequests(n DocumentRequestNotifier, logger sharedDomain.Logger) *TaxDocumentService {
	s.notifier, s.logger = n, logger
	return s
}

// WithAccountNumbers adds the taxpayer account numbers, shown on the visit sheet.
func (s *TaxDocumentService) WithAccountNumbers(a TaxpayerAccountNumbers) *TaxDocumentService {
	s.accountNumbers = a
	return s
}

func (s *TaxDocumentService) warnNotSent(msg string, tenantID, subjectID sharedDomain.ID, err error) {
	if s.logger != nil {
		s.logger.Warn(msg,
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "subject_id", Value: subjectID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}
}

func (s *TaxDocumentService) notifyOwner(ctx context.Context, tenantID, requestID sharedDomain.ID, reminder bool) {
	if s.notifier == nil {
		return
	}
	if err := s.notifier.NotifyDocumentRequest(context.WithoutCancel(ctx), tenantID, requestID, reminder); err != nil && s.logger != nil {
		s.logger.Warn("tax document request: owner message not sent",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "request_id", Value: requestID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}
}

// checkAuthorized refuses to ask the tax office for documents the owner's authorization does not cover.
func (s *TaxDocumentService) checkAuthorized(ctx context.Context, tenantID, profileID sharedDomain.ID, docs []TaxDocumentResponse, now time.Time) error {
	if s.auths == nil {
		return nil
	}
	a, err := s.auths.Live(ctx, tenantID, profileID)
	if err != nil {
		return err
	}
	for _, d := range docs {
		if !a.Covers(d.Kind, now) {
			return domain.NewFiscalError(domain.ErrCodeDocumentAuthorizationRequired, "the owner has not authorized the agency to obtain this document").
				WithData("key", d.Key).WithData("kind", d.Kind)
		}
	}
	return nil
}

// --- Authorizations -------------------------------------------------------------------------------------------------

// TaxAuthorizationResponse is an owner's tax authorization.
type TaxAuthorizationResponse struct {
	ID                sharedDomain.ID  `json:"id"`
	TaxpayerProfileID sharedDomain.ID  `json:"taxpayer_profile_id"`
	OwnerID           sharedDomain.ID  `json:"owner_id"`
	Kinds             []string         `json:"kinds"`
	Source            string           `json:"source"`
	Status            string           `json:"status"`
	EngagementID      *sharedDomain.ID `json:"engagement_id,omitempty"`
	ContractSignedOn  *time.Time       `json:"contract_signed_on,omitempty"`
	ValidFrom         time.Time        `json:"valid_from"`
	ValidTo           *time.Time       `json:"valid_to,omitempty"`
	FileID            *sharedDomain.ID `json:"file_id,omitempty"`
	ApprovedAt        *time.Time       `json:"approved_at,omitempty"`
	RevokedAt         *time.Time       `json:"revoked_at,omitempty"`
	CreatedAt         time.Time        `json:"created_at"`
}

func authorizationResponse(a domain.TaxAuthorization) TaxAuthorizationResponse {
	return TaxAuthorizationResponse{ID: a.ID, TaxpayerProfileID: a.TaxpayerProfileID, OwnerID: a.OwnerID, Kinds: a.Kinds, Source: a.Source, Status: a.Status,
		EngagementID: a.EngagementID, ContractSignedOn: a.ContractSignedOn, ValidFrom: a.ValidFrom, ValidTo: a.ValidTo, FileID: a.FileID,
		ApprovedAt: a.ApprovedAt, RevokedAt: a.RevokedAt, CreatedAt: a.CreatedAt}
}

// AuthorizationRequest records an authorization. Source contract: the owner's signed engagement contract grants it
// (contract_signed_on required; approved at once). Source owner_portal: proposed, the owner approves it in the portal.
type AuthorizationRequest struct {
	TaxpayerProfileID sharedDomain.ID  `json:"taxpayer_profile_id" validate:"required"`
	Kinds             []string         `json:"kinds" validate:"required,min=1,max=4"`
	Source            string           `json:"source" validate:"required,oneof=contract owner_portal"`
	EngagementID      *sharedDomain.ID `json:"engagement_id"`
	ContractSignedOn  *time.Time       `json:"contract_signed_on"`
	ValidFrom         *time.Time       `json:"valid_from"`
	ValidTo           *time.Time       `json:"valid_to"`
	FileID            *sharedDomain.ID `json:"file_id"`
}

// ListAuthorizations returns the agency's authorizations, optionally of one taxpayer.
func (s *TaxDocumentService) ListAuthorizations(ctx context.Context, tenantID sharedDomain.ID, profileID *sharedDomain.ID) ([]TaxAuthorizationResponse, error) {
	rows, err := s.authRepo().List(ctx, tenantID, profileID, nil)
	if err != nil {
		return nil, err
	}
	out := make([]TaxAuthorizationResponse, 0, len(rows))
	for _, a := range rows {
		out = append(out, authorizationResponse(a))
	}
	return out, nil
}

func (s *TaxDocumentService) authRepo() interfaces.TaxAuthorizationRepository {
	if s.auths == nil {
		return noAuthorizations{}
	}
	return s.auths
}

// CreateAuthorization records the owner's authorization for a taxpayer.
func (s *TaxDocumentService) CreateAuthorization(ctx context.Context, tenantID sharedDomain.ID, req AuthorizationRequest, userID sharedDomain.ID) (*TaxAuthorizationResponse, error) {
	f, err := s.facts(ctx, tenantID, req.TaxpayerProfileID)
	if err != nil {
		return nil, err
	}
	kinds, err := domain.NormalizeAuthorizationKinds(req.Kinds)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	from := dayPtr(req.ValidFrom)
	to := dayPtr(req.ValidTo)
	signed := dayPtr(req.ContractSignedOn)
	a := &domain.TaxAuthorization{ID: sharedDomain.NewID(), TenantID: tenantID, TaxpayerProfileID: f.ProfileID, OwnerID: f.OwnerID, Kinds: kinds,
		Source: req.Source, EngagementID: req.EngagementID, ContractSignedOn: signed, ValidTo: to, FileID: req.FileID, CreatedBy: userID,
		CreatedAt: now, UpdatedAt: now}
	switch req.Source {
	case domain.AuthorizationFromContract:
		if signed == nil || signed.After(now) {
			return nil, domain.NewFiscalError(domain.ErrCodeAuthorizationInvalidDates, "give the date the owner signed the contract")
		}
		a.Status, a.ApprovedAt, a.ApprovedBy, a.ApprovedFrom = domain.AuthorizationApproved, signed, &userID, domain.AuthorizationFromContract
		if from == nil {
			from = signed
		}
	case domain.AuthorizationFromOwnerPortal:
		a.Status = domain.AuthorizationProposed
	default:
		return nil, domain.NewFiscalError(domain.ErrCodeAuthorizationInvalidKinds, "unknown source")
	}
	if from == nil {
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		from = &today
	}
	if to != nil && to.Before(*from) {
		return nil, domain.NewFiscalError(domain.ErrCodeAuthorizationInvalidDates, "the end date is before the start date")
	}
	a.ValidFrom = *from
	if err := s.authRepo().Insert(ctx, a); err != nil {
		return nil, err
	}
	if a.Status == domain.AuthorizationProposed && s.notifier != nil {
		if err := s.notifier.NotifyAuthorizationProposed(context.WithoutCancel(ctx), tenantID, a.ID); err != nil {
			s.warnNotSent("tax authorization: owner message not sent", tenantID, a.ID, err)
		}
	}
	res := authorizationResponse(*a)
	return &res, nil
}

// RevokeAuthorization ends an authorization (the agency's side).
func (s *TaxDocumentService) RevokeAuthorization(ctx context.Context, tenantID, id, userID sharedDomain.ID) (*TaxAuthorizationResponse, error) {
	a, err := s.authRepo().Get(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, domain.NewFiscalError(domain.ErrCodeAuthorizationNotFound, "authorization not found")
	}
	if err := a.Revoke(userID, s.now()); err != nil {
		return nil, err
	}
	if err := s.authRepo().UpdateStatus(ctx, a); err != nil {
		return nil, err
	}
	res := authorizationResponse(*a)
	return &res, nil
}

// --- Owner portal ---------------------------------------------------------------------------------------------------

// OwnerTaxpayerDocuments is one taxpayer profile of the owner: what the agency asked them for, and what it holds.
type OwnerTaxpayerDocuments struct {
	TaxpayerProfileID sharedDomain.ID       `json:"taxpayer_profile_id"`
	Requested         []TaxDocumentResponse `json:"requested"`
	Held              []TaxDocumentResponse `json:"held"`
}

// OwnerTaxDocumentsResponse is the owner portal's tax documents page.
type OwnerTaxDocumentsResponse struct {
	Taxpayers      []OwnerTaxpayerDocuments   `json:"taxpayers"`
	Authorizations []TaxAuthorizationResponse `json:"authorizations"`
}

// MyDocuments returns the owner's documents: those the agency asked them for (not answered, or answered) and those it
// holds, per taxpayer profile, with their authorizations.
func (s *TaxDocumentService) MyDocuments(ctx context.Context, tenantID, ownerID sharedDomain.ID) (*OwnerTaxDocumentsResponse, error) {
	profiles, err := s.repo.OwnerProfiles(ctx, tenantID, ownerID)
	if err != nil {
		return nil, err
	}
	out := &OwnerTaxDocumentsResponse{Taxpayers: []OwnerTaxpayerDocuments{}, Authorizations: []TaxAuthorizationResponse{}}
	now := s.now()
	for _, pid := range profiles {
		f, err := s.repo.TaxpayerDocumentFacts(ctx, tenantID, pid)
		if err != nil {
			return nil, err
		}
		if f == nil {
			continue
		}
		docs := BuildTaxpayerDocuments(f, nil, 0, now)
		tp := OwnerTaxpayerDocuments{TaxpayerProfileID: pid, Requested: []TaxDocumentResponse{}, Held: []TaxDocumentResponse{}}
		for _, d := range docs.Documents {
			switch {
			case d.Status == domain.DocumentHeld && !d.FileMissing:
				tp.Held = append(tp.Held, d)
			case d.RequestedFrom == domain.RequestedFromOwner && (d.Status == domain.DocumentRequested || d.Status == domain.DocumentReceived || d.Status == domain.DocumentNotHeld):
				tp.Requested = append(tp.Requested, d)
			}
		}
		out.Taxpayers = append(out.Taxpayers, tp)
	}
	auths, err := s.authRepo().List(ctx, tenantID, nil, &ownerID)
	if err != nil {
		return nil, err
	}
	for _, a := range auths {
		out.Authorizations = append(out.Authorizations, authorizationResponse(a))
	}
	return out, nil
}

// OwnerAnswerRequest is the owner's answer for one document asked of them: upload (file_id) or not_held (note).
type OwnerAnswerRequest struct {
	TaxpayerProfileID sharedDomain.ID  `json:"taxpayer_profile_id" validate:"required"`
	Key               string           `json:"key" validate:"required,max=200"`
	Action            string           `json:"action" validate:"required,oneof=upload not_held"`
	FileID            *sharedDomain.ID `json:"file_id"`
	Note              string           `json:"note" validate:"omitempty,max=1000"`
}

// AnswerMyDocument stores the owner's answer for a document the agency asked them for.
func (s *TaxDocumentService) AnswerMyDocument(ctx context.Context, tenantID, ownerID sharedDomain.ID, req OwnerAnswerRequest) (*OwnerTaxDocumentsResponse, error) {
	if !s.ownsProfile(ctx, tenantID, ownerID, req.TaxpayerProfileID) {
		return nil, domain.NewFiscalError(domain.ErrCodeDocumentUnknown, "unknown document").WithData("key", req.Key)
	}
	status, note := domain.DocumentReceived, strings.TrimSpace(req.Note)
	switch req.Action {
	case "upload":
		if req.FileID == nil || req.FileID.IsEmpty() {
			return nil, domain.NewFiscalError(domain.ErrCodeCertificateFileRequired, "attach the file")
		}
	case "not_held":
		if note == "" {
			return nil, domain.NewFiscalError(domain.ErrCodeDocumentReasonRequired, "say why you do not have it")
		}
		status, req.FileID = domain.DocumentNotHeld, nil
	}
	ok, err := s.repo.SetOwnerAnswer(ctx, tenantID, req.TaxpayerProfileID, ownerID, strings.TrimSpace(req.Key), status, req.FileID, note, s.now().UTC())
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.NewFiscalError(domain.ErrCodeDocumentUnknown, "the agency has not asked you for this document").WithData("key", req.Key)
	}
	return s.MyDocuments(ctx, tenantID, ownerID)
}

func (s *TaxDocumentService) ownsProfile(ctx context.Context, tenantID, ownerID, profileID sharedDomain.ID) bool {
	profiles, err := s.repo.OwnerProfiles(ctx, tenantID, ownerID)
	if err != nil {
		return false
	}
	for _, p := range profiles {
		if p == profileID {
			return true
		}
	}
	return false
}

// OwnerDocumentFileResponse is a short-lived link to a document the agency holds.
type OwnerDocumentFileResponse struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

// MyDocumentFile returns a link to the file of a document the agency holds for the owner (key on one of their
// taxpayer profiles). A receipt opens only once verified, like the receipts of the owner's tax files.
func (s *TaxDocumentService) MyDocumentFile(ctx context.Context, tenantID, ownerID, profileID sharedDomain.ID, key string) (*OwnerDocumentFileResponse, error) {
	notFound := domain.NewFiscalError(domain.ErrCodeDocumentFileNotFound, "no file for this document")
	if s.fileLinks == nil || !s.ownsProfile(ctx, tenantID, ownerID, profileID) {
		return nil, notFound
	}
	f, err := s.repo.TaxpayerDocumentFacts(ctx, tenantID, profileID)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, notFound
	}
	for _, d := range BuildTaxpayerDocuments(f, nil, 2000, s.now()).Documents {
		if d.Key != strings.TrimSpace(key) || d.Status != domain.DocumentHeld || d.HeldBy == nil {
			continue
		}
		fileID, err := s.repo.HeldFile(ctx, tenantID, profileID, d.Kind, *d.HeldBy)
		if err != nil {
			return nil, err
		}
		if fileID == nil {
			return nil, notFound
		}
		url, err := s.fileLinks.FileURL(ctx, *fileID, OwnerFileLinkExpiry)
		if err != nil {
			if sharedDomain.IsNotFoundError(err) {
				return nil, notFound
			}
			return nil, err
		}
		return &OwnerDocumentFileResponse{URL: url, ExpiresAt: s.now().UTC().Add(OwnerFileLinkExpiry)}, nil
	}
	return nil, notFound
}

// DecideMyAuthorization approves a proposed authorization or revokes one, as the owner. from is where the approval
// came from (the client address), kept with it.
func (s *TaxDocumentService) DecideMyAuthorization(ctx context.Context, tenantID, ownerID, id sharedDomain.ID, action string, userID sharedDomain.ID, from string) (*TaxAuthorizationResponse, error) {
	a, err := s.authRepo().Get(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if a == nil || a.OwnerID != ownerID {
		return nil, domain.NewFiscalError(domain.ErrCodeAuthorizationNotFound, "authorization not found")
	}
	switch action {
	case "approve":
		err = a.Approve(userID, from, s.now())
	case "revoke":
		err = a.Revoke(userID, s.now())
	default:
		err = domain.NewFiscalError(domain.ErrCodeDocumentInvalidAction, "unknown action")
	}
	if err != nil {
		return nil, err
	}
	if err := s.authRepo().UpdateStatus(ctx, a); err != nil {
		return nil, err
	}
	res := authorizationResponse(*a)
	return &res, nil
}

// --- Reminders ------------------------------------------------------------------------------------------------------

// RemindOwners sends the reminder of each request to an owner sent more than OwnerReminderAfter ago with documents
// still unanswered (once per request).
func (s *TaxDocumentService) RemindOwners(ctx context.Context, tenantID sharedDomain.ID) error {
	if s.notifier == nil {
		return nil
	}
	now := s.now().UTC()
	reqs, err := s.repo.OwnerRequestsToRemind(ctx, tenantID, now.Add(-OwnerReminderAfter))
	if err != nil {
		return err
	}
	for _, r := range reqs {
		if err := s.repo.SetRequestReminded(ctx, tenantID, r.ID, now); err != nil {
			return err
		}
		s.notifyOwner(ctx, tenantID, r.ID, true)
	}
	return nil
}

// --- Visit sheet ----------------------------------------------------------------------------------------------------

// OfficeVisitAsset is a taxable asset of a taxpayer on the visit sheet.
type OfficeVisitAsset struct {
	Label      string `json:"label"`
	Reference  string `json:"reference"`
	Properties string `json:"properties"`
}

// OfficeVisitTaxpayer is one taxpayer on the visit sheet: who, the NCC, the assets, the documents to obtain, and the
// authorization the agency acts under.
type OfficeVisitTaxpayer struct {
	TaxpayerProfileID sharedDomain.ID           `json:"taxpayer_profile_id"`
	OwnerID           sharedDomain.ID           `json:"owner_id"`
	OwnerName         string                    `json:"owner_name"`
	OwnerSalutation   string                    `json:"owner_salutation"`
	OwnerCode         string                    `json:"owner_code"`
	AccountNumber     string                    `json:"account_number"`
	Assets            []OfficeVisitAsset        `json:"assets"`
	Documents         []TaxDocumentResponse     `json:"documents"`
	Authorization     *TaxAuthorizationResponse `json:"authorization"`
}

// OfficeVisitResponse is the visit sheet of an accounting post.
type OfficeVisitResponse struct {
	AccountingPost string                `json:"accounting_post"`
	GeneratedAt    time.Time             `json:"generated_at"`
	Taxpayers      []OfficeVisitTaxpayer `json:"taxpayers"`
}

// RecordOfficeVisitRequest marks a visit to an accounting post done.
type RecordOfficeVisitRequest struct {
	AccountingPost string     `json:"accounting_post" validate:"max=100"`
	VisitedOn      *time.Time `json:"visited_on"`
}

// RecordOfficeVisitResponse says for how many taxpayers the visit was recorded as work done.
type RecordOfficeVisitResponse struct {
	AccountingPost string    `json:"accounting_post"`
	VisitedOn      time.Time `json:"visited_on"`
	Taxpayers      int       `json:"taxpayers"`
	Recorded       int       `json:"recorded"`
}

// RecordOfficeVisit records a visit to the tax office as work of the expanded service for each taxpayer on the
// post's visit sheet (once per owner, post and day).
func (s *TaxDocumentService) RecordOfficeVisit(ctx context.Context, tenantID sharedDomain.ID, req RecordOfficeVisitRequest, by sharedDomain.ID) (*RecordOfficeVisitResponse, error) {
	now := s.now().UTC()
	day := dayPtr(req.VisitedOn)
	if day == nil {
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		day = &today
	}
	if day.After(now) {
		return nil, domain.NewFiscalError(domain.ErrCodeServiceInvalid, "the visit cannot be in the future")
	}
	// The sheet's account numbers are not needed here (and reading them is audited).
	sheet, err := s.officeVisit(ctx, tenantID, req.AccountingPost, by, false)
	if err != nil {
		return nil, err
	}
	out := &RecordOfficeVisitResponse{AccountingPost: sheet.AccountingPost, VisitedOn: *day, Taxpayers: len(sheet.Taxpayers)}
	if s.work == nil {
		return out, nil
	}
	for _, tp := range sheet.Taxpayers {
		created, err := s.work.RecordVisit(ctx, tenantID, tp.OwnerID, tp.TaxpayerProfileID, sheet.AccountingPost, *day, len(tp.Documents), &by)
		if err != nil {
			return nil, err
		}
		if created {
			out.Recorded++
		}
	}
	return out, nil
}

// OfficeVisit returns the visit sheet of an accounting post ("" or "none": documents without a post): per taxpayer,
// the documents asked for at the tax office and not held yet. Reading the account numbers is audited.
func (s *TaxDocumentService) OfficeVisit(ctx context.Context, tenantID sharedDomain.ID, post string, userID sharedDomain.ID) (*OfficeVisitResponse, error) {
	return s.officeVisit(ctx, tenantID, post, userID, true)
}

func (s *TaxDocumentService) officeVisit(ctx context.Context, tenantID sharedDomain.ID, post string, userID sharedDomain.ID, withNumbers bool) (*OfficeVisitResponse, error) {
	post = domain.NormalizeAccountingPost(post)
	if strings.EqualFold(post, "none") {
		post = ""
	}
	items, err := s.repo.OfficeItems(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := &OfficeVisitResponse{AccountingPost: post, GeneratedAt: now.UTC(), Taxpayers: []OfficeVisitTaxpayer{}}
	done := map[sharedDomain.ID]bool{}
	for _, it := range items {
		if it.AccountingPost != post || done[it.TaxpayerProfileID] {
			continue
		}
		done[it.TaxpayerProfileID] = true
		f, err := s.repo.TaxpayerDocumentFacts(ctx, tenantID, it.TaxpayerProfileID)
		if err != nil {
			return nil, err
		}
		if f == nil {
			continue
		}
		tp := OfficeVisitTaxpayer{TaxpayerProfileID: f.ProfileID, OwnerID: f.OwnerID, OwnerName: f.OwnerName, OwnerSalutation: f.OwnerSalutation, OwnerCode: f.OwnerCode, Assets: []OfficeVisitAsset{},
			Documents: []TaxDocumentResponse{}}
		for _, d := range BuildTaxpayerDocuments(f, nil, 2000, now).Documents {
			if d.Status == domain.DocumentRequested && d.RequestedFrom == domain.RequestedFromTaxOffice && domain.NormalizeAccountingPost(d.AccountingPost) == post {
				tp.Documents = append(tp.Documents, d)
			}
		}
		if len(tp.Documents) == 0 {
			continue
		}
		seen := map[string]bool{}
		for _, d := range f.Dossiers {
			k := d.AssetLabel + "|" + d.AssetReference
			if seen[k] {
				continue
			}
			seen[k] = true
			tp.Assets = append(tp.Assets, OfficeVisitAsset{Label: d.AssetLabel, Reference: d.AssetReference, Properties: d.Properties})
		}
		if withNumbers && s.accountNumbers != nil {
			if n, err := s.accountNumbers(ctx, tenantID, f.ProfileID, userID, "tax office visit sheet"); err == nil {
				tp.AccountNumber = n
			}
		}
		if s.auths != nil {
			if a, err := s.auths.Live(ctx, tenantID, f.ProfileID); err == nil && a != nil {
				r := authorizationResponse(*a)
				tp.Authorization = &r
			}
		}
		out.Taxpayers = append(out.Taxpayers, tp)
	}
	sort.SliceStable(out.Taxpayers, func(i, j int) bool { return out.Taxpayers[i].OwnerName < out.Taxpayers[j].OwnerName })
	return out, nil
}

// noAuthorizations stands in when authorizations are not wired: nothing recorded, nothing can be.
type noAuthorizations struct{}

func (noAuthorizations) Insert(context.Context, *domain.TaxAuthorization) error {
	return domain.NewFiscalError(domain.ErrCodeAuthorizationNotFound, "authorizations are not available")
}
func (noAuthorizations) Get(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.TaxAuthorization, error) {
	return nil, nil
}
func (noAuthorizations) Live(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.TaxAuthorization, error) {
	return nil, nil
}
func (noAuthorizations) List(context.Context, sharedDomain.ID, *sharedDomain.ID, *sharedDomain.ID) ([]domain.TaxAuthorization, error) {
	return []domain.TaxAuthorization{}, nil
}
func (noAuthorizations) UpdateStatus(context.Context, *domain.TaxAuthorization) error {
	return domain.NewFiscalError(domain.ErrCodeAuthorizationNotFound, "authorization not found")
}
