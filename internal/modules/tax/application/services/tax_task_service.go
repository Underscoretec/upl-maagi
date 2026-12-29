package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_task_service.go — tax tasks (property tax redesign P0.5a). Tax opens a task in the tasks module when a record
// needs work and closes it when the record no longer does: a statement recorded without its file, a statement row
// with a difference to review, a payment to the tax authority without its receipt, a taxpayer with a tax file and no
// taxpayer account number. The tasks are recomputed from the records, never from events alone, so an action that
// raises no event (an owner payment, a receipt removed) is covered too: after each tax action that can change one
// (a background job, collapsed when several actions ask at once) and by a nightly pass per agency.

// TaxTaskSource is the source name of the tasks tax opens.
const TaxTaskSource = "tax"

// Kinds of tax tasks; a task's key is "<kind>:<record id>" (receipts: "receipt_to_collect:<payment kind>:<id>").
const (
	TaxTaskStatementFileMissing   = "statement_file_missing"
	TaxTaskStatementDifference    = "statement_difference"
	TaxTaskReceiptToCollect       = "receipt_to_collect"
	TaxTaskTaxpayerAccountMissing = "taxpayer_account_missing"
	// P0.5b: the documents asked for at one accounting post, and the year's account statement not yet asked for.
	TaxTaskDocumentsAtOffice  = "documents_at_office"
	TaxTaskStatementToRequest = "statement_to_request"
	// P0.5b2: documents asked of the owner and not answered; documents the owner answered for, to check.
	TaxTaskDocumentsFromOwner = "documents_from_owner"
	TaxTaskDocumentsToCheck   = "documents_to_check"
)

// StatementTaskFrom is the day of the year from which a missing statement of the year opens a task (RG3): the agency
// has the year's notices by then.
var StatementTaskFrom = struct {
	Month time.Month
	Day   int
}{time.February, 1}

// ReceiptTaskDueAfter is how long after a payment its receipt task is due (RG2).
const ReceiptTaskDueAfter = 14 * 24 * time.Hour

// TaxTaskSpec is one task tax wants open. RelatedEntityType names the record the screens link to
// (tax_account_statement, disbursement, tax_file, tax_taxpayer). Params word the task; params["kind"] is its kind.
type TaxTaskSpec struct {
	Key               string
	Kind              string
	Title             string
	Priority          string
	RelatedEntityType string
	RelatedEntityID   *sharedDomain.ID
	DueAt             *time.Time
	Params            map[string]interface{}
}

// TaxTaskSink opens and closes tax tasks in the tasks module (a bootstrap adapter).
type TaxTaskSink interface {
	SyncTaxTasks(ctx context.Context, tenantID sharedDomain.ID, wanted []TaxTaskSpec) error
}

// TaxTaskSyncTrigger asks for an agency's tax tasks to be brought in step soon (a background job). Services call it
// after an action commits; nil leaves it to the nightly pass.
type TaxTaskSyncTrigger interface {
	RequestTaxTaskSync(ctx context.Context, tenantID sharedDomain.ID)
}

// taskSync is embedded in the services whose actions can open or close a tax task.
type taskSync struct{ taskTrigger TaxTaskSyncTrigger }

func (t *taskSync) syncTasks(ctx context.Context, tenantID sharedDomain.ID) {
	if t != nil && t.taskTrigger != nil {
		t.taskTrigger.RequestTaxTaskSync(ctx, tenantID)
	}
}

// TaxTaskService computes the tax tasks of an agency from its records and hands them to the sink.
type TaxTaskService struct {
	records   interfaces.TaxTaskRecordRepository
	documents interfaces.TaxDocumentRepository // nil: no document tasks (P0.5b)
	reminders OwnerDocumentReminders           // nil: no reminders to owners (P0.5b2)
	sink      TaxTaskSink
	now       func() time.Time
}

// WithDocuments adds the document tasks: documents at the tax office, the year's statement to request (P0.5b).
func (s *TaxTaskService) WithDocuments(d interfaces.TaxDocumentRepository) *TaxTaskService {
	s.documents = d
	return s
}

// OwnerDocumentReminders sends the reminders of requests to owners left unanswered.
type OwnerDocumentReminders interface {
	RemindOwners(ctx context.Context, tenantID sharedDomain.ID) error
}

// WithOwnerReminders sends, at each sync, the reminders of requests to owners left unanswered (P0.5b2).
func (s *TaxTaskService) WithOwnerReminders(r OwnerDocumentReminders) *TaxTaskService {
	s.reminders = r
	return s
}

// NewTaxTaskService builds the service.
func NewTaxTaskService(records interfaces.TaxTaskRecordRepository, sink TaxTaskSink) *TaxTaskService {
	return &TaxTaskService{records: records, sink: sink, now: time.Now}
}

// Sync brings the agency's tax tasks in step with its records.
func (s *TaxTaskService) Sync(ctx context.Context, tenantID sharedDomain.ID) error {
	if s.sink == nil {
		return fmt.Errorf("tax tasks: the tasks module is not wired")
	}
	if s.reminders != nil {
		if err := s.reminders.RemindOwners(ctx, tenantID); err != nil {
			return fmt.Errorf("tax tasks: owner reminders: %w", err)
		}
	}
	wanted, err := s.Wanted(ctx, tenantID)
	if err != nil {
		return err
	}
	return s.sink.SyncTaxTasks(ctx, tenantID, wanted)
}

// Wanted is every tax task the agency's records call for.
func (s *TaxTaskService) Wanted(ctx context.Context, tenantID sharedDomain.ID) ([]TaxTaskSpec, error) {
	var out []TaxTaskSpec
	statements, err := s.records.StatementsWithoutFile(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	for _, st := range statements {
		id := st.StatementID
		out = append(out, TaxTaskSpec{
			Key: TaxTaskStatementFileMissing + ":" + id.String(), Kind: TaxTaskStatementFileMissing,
			Title:    "Attach the account statement file: " + titledOwner(ctx, tenantID, st.OwnerName, st.OwnerSalutation, "en"),
			Priority: "medium", RelatedEntityType: "tax_account_statement", RelatedEntityID: &id,
			Params: map[string]interface{}{"kind": TaxTaskStatementFileMissing, "owner_name": st.OwnerName, "owner_salutation": st.OwnerSalutation, "owner_code": st.OwnerCode,
				"owner_id": st.OwnerID.String(), "statement_id": id.String(), "statement_at": st.StatementAt.Format(time.RFC3339)},
		})
	}
	diffs, err := s.records.OpenStatementDifferences(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	for _, d := range diffs {
		statementID := d.StatementID
		params := map[string]interface{}{"kind": TaxTaskStatementDifference, "owner_name": d.OwnerName, "owner_salutation": d.OwnerSalutation, "owner_code": d.OwnerCode,
			"owner_id": d.OwnerID.String(), "statement_id": statementID.String(), "row_id": d.RowID.String(), "position": d.Position,
			"fiscal_year": d.FiscalYear, "article_number": d.ArticleNumber, "differences": stringsToAny(d.Codes),
			"statement_at": d.StatementAt.Format(time.RFC3339), "file_missing": d.FileMissing}
		if d.DossierID != nil {
			params["dossier_id"] = d.DossierID.String()
		}
		out = append(out, TaxTaskSpec{
			Key: TaxTaskStatementDifference + ":" + d.RowID.String(), Kind: TaxTaskStatementDifference,
			Title:    fmt.Sprintf("Review the statement difference (row %d, %d): %s", d.Position, d.FiscalYear, titledOwner(ctx, tenantID, d.OwnerName, d.OwnerSalutation, "en")),
			Priority: "medium", RelatedEntityType: "tax_account_statement", RelatedEntityID: &statementID, Params: params,
		})
	}
	payments, err := s.records.PaymentsWithoutReceipt(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	for _, p := range payments {
		key := p.Key
		params := map[string]interface{}{"kind": TaxTaskReceiptToCollect, "payment_kind": p.Kind, "owner_name": p.OwnerName, "owner_salutation": p.OwnerSalutation,
			"owner_count": p.OwnerCount, "payment_count": p.PaymentCount, "amount": p.Amount, "currency": p.Currency,
			"accounting_post": p.AccountingPost}
		var due *time.Time
		if !p.PaidAt.IsZero() {
			d := p.PaidAt.Add(ReceiptTaskDueAfter)
			due = &d
			params["paid_at"] = p.PaidAt.Format(time.RFC3339)
		}
		spec := TaxTaskSpec{
			Key: TaxTaskReceiptToCollect + ":" + p.Kind + ":" + key.String(), Kind: TaxTaskReceiptToCollect,
			Title: "Collect the tax receipt: " + titledOwner(ctx, tenantID, p.OwnerName, p.OwnerSalutation, "en"), Priority: "medium", DueAt: due, Params: params,
		}
		switch p.Kind {
		case "payment_center":
			spec.RelatedEntityType, spec.RelatedEntityID = "disbursement", &key
			params["disbursement_id"] = key.String()
		default:
			if p.DossierID != nil {
				spec.RelatedEntityType, spec.RelatedEntityID = "tax_file", p.DossierID
				params["dossier_id"] = p.DossierID.String()
			}
			if p.OwnerID != nil {
				params["owner_id"] = p.OwnerID.String()
			}
			params["payment_id"] = key.String()
		}
		out = append(out, spec)
	}
	taxpayers, err := s.records.TaxpayersWithoutAccountNumber(ctx, tenantID, s.now().UTC().Year())
	if err != nil {
		return nil, err
	}
	for _, tp := range taxpayers {
		id := tp.TaxpayerProfileID
		out = append(out, TaxTaskSpec{
			Key: TaxTaskTaxpayerAccountMissing + ":" + id.String(), Kind: TaxTaskTaxpayerAccountMissing,
			Title:    "Enter the taxpayer account number: " + titledOwner(ctx, tenantID, tp.OwnerName, tp.OwnerSalutation, "en"),
			Priority: "high", RelatedEntityType: "tax_taxpayer", RelatedEntityID: &id,
			Params: map[string]interface{}{"kind": TaxTaskTaxpayerAccountMissing, "owner_name": tp.OwnerName, "owner_salutation": tp.OwnerSalutation, "owner_code": tp.OwnerCode,
				"owner_id": tp.OwnerID.String(), "taxpayer_profile_id": id.String(), "dossier_count": tp.DossierCount},
		})
	}
	docTasks, err := s.documentTasks(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return append(out, docTasks...), nil
}

// documentTasks are the P0.5b tasks: one per accounting post where documents asked for at the tax office are not held
// yet, and one per taxpayer whose statement of the year is neither recorded nor asked for (from 1 February).
func (s *TaxTaskService) documentTasks(ctx context.Context, tenantID sharedDomain.ID) ([]TaxTaskSpec, error) {
	if s.documents == nil {
		return nil, nil
	}
	var out []TaxTaskSpec
	now := s.now().UTC()
	items, err := s.documents.OfficeItems(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	// Keep the items whose document is still not held (a notice recorded meanwhile closes its line).
	open := map[sharedDomain.ID]map[string]bool{}
	for _, it := range items {
		if _, ok := open[it.TaxpayerProfileID]; ok {
			continue
		}
		f, err := s.documents.TaxpayerDocumentFacts(ctx, tenantID, it.TaxpayerProfileID)
		if err != nil {
			return nil, err
		}
		keys := map[string]bool{}
		if f != nil {
			for _, d := range BuildTaxpayerDocuments(f, nil, 2000, now).Documents {
				if d.Status == "requested" && d.RequestedFrom == "tax_office" {
					keys[d.Key] = true
				}
			}
		}
		open[it.TaxpayerProfileID] = keys
	}
	type postTask struct {
		count  int
		owners []interface{}
		seen   map[string]bool
		since  time.Time
	}
	posts := map[string]*postTask{}
	var order []string
	for _, it := range items {
		if !open[it.TaxpayerProfileID][it.Key] {
			continue
		}
		pt, ok := posts[it.AccountingPost]
		if !ok {
			pt = &postTask{seen: map[string]bool{}, since: it.CreatedAt}
			posts[it.AccountingPost] = pt
			order = append(order, it.AccountingPost)
		}
		pt.count++
		if !pt.seen[it.OwnerName] && len(pt.owners) < 5 {
			pt.seen[it.OwnerName] = true
			pt.owners = append(pt.owners, it.OwnerName)
		}
		if it.CreatedAt.Before(pt.since) {
			pt.since = it.CreatedAt
		}
	}
	for _, post := range order {
		pt := posts[post]
		key := post
		if key == "" {
			key = "none"
		}
		out = append(out, TaxTaskSpec{
			Key: TaxTaskDocumentsAtOffice + ":" + key, Kind: TaxTaskDocumentsAtOffice,
			Title: fmt.Sprintf("Collect %d documents at the tax office %s", pt.count, post), Priority: "medium",
			RelatedEntityType: "tax_accounting_post",
			Params: map[string]interface{}{"kind": TaxTaskDocumentsAtOffice, "accounting_post": post, "document_count": pt.count,
				"owners": pt.owners, "since": pt.since.Format(time.RFC3339)},
		})
	}
	owner, err := s.ownerDocumentTasks(ctx, tenantID, now)
	if err != nil {
		return nil, err
	}
	out = append(out, owner...)
	if now.Before(time.Date(now.Year(), StatementTaskFrom.Month, StatementTaskFrom.Day, 0, 0, 0, 0, time.UTC)) {
		return out, nil
	}
	taxpayers, err := s.documents.TaxpayersMissingYearStatement(ctx, tenantID, now.Year())
	if err != nil {
		return nil, err
	}
	for _, tp := range taxpayers {
		id := tp.TaxpayerProfileID
		out = append(out, TaxTaskSpec{
			Key: fmt.Sprintf("%s:%s:%d", TaxTaskStatementToRequest, id, now.Year()), Kind: TaxTaskStatementToRequest,
			Title: fmt.Sprintf("Request the %d account statement: %s", now.Year(), titledOwner(ctx, tenantID, tp.OwnerName, tp.OwnerSalutation, "en")), Priority: "low",
			RelatedEntityType: "tax_taxpayer", RelatedEntityID: &id,
			Params: map[string]interface{}{"kind": TaxTaskStatementToRequest, "owner_name": tp.OwnerName, "owner_salutation": tp.OwnerSalutation, "owner_code": tp.OwnerCode,
				"owner_id": tp.OwnerID.String(), "taxpayer_profile_id": id.String(), "fiscal_year": now.Year()},
		})
	}
	return out, nil
}

func stringsToAny(in []string) []interface{} {
	out := make([]interface{}, 0, len(in))
	for _, s := range in {
		out = append(out, s)
	}
	return out
}

// ownerDocumentTasks: per taxpayer, documents asked of the owner and not answered (documents_from_owner), and documents
// the owner answered for, to check (documents_to_check: a file to record, or "I do not have it" to decide on).
func (s *TaxTaskService) ownerDocumentTasks(ctx context.Context, tenantID sharedDomain.ID, now time.Time) ([]TaxTaskSpec, error) {
	items, err := s.documents.OwnerItems(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	var out []TaxTaskSpec
	done := map[sharedDomain.ID]bool{}
	for _, it := range items {
		if done[it.TaxpayerProfileID] {
			continue
		}
		done[it.TaxpayerProfileID] = true
		f, err := s.documents.TaxpayerDocumentFacts(ctx, tenantID, it.TaxpayerProfileID)
		if err != nil {
			return nil, err
		}
		if f == nil {
			continue
		}
		waiting, toCheck := 0, 0
		var since time.Time
		for _, d := range BuildTaxpayerDocuments(f, nil, 2000, now).Documents {
			if d.RequestedFrom != domain.RequestedFromOwner {
				continue
			}
			switch d.Status {
			case domain.DocumentRequested:
				waiting++
				if d.RequestedAt != nil && (since.IsZero() || d.RequestedAt.Before(since)) {
					since = *d.RequestedAt
				}
			case domain.DocumentReceived, domain.DocumentNotHeld:
				toCheck++
			}
		}
		id := f.ProfileID
		params := func(kind string, count int) map[string]interface{} {
			p := map[string]interface{}{"kind": kind, "owner_name": f.OwnerName, "owner_salutation": f.OwnerSalutation, "owner_code": f.OwnerCode, "owner_id": f.OwnerID.String(),
				"taxpayer_profile_id": id.String(), "document_count": count}
			if !since.IsZero() && kind == TaxTaskDocumentsFromOwner {
				p["since"] = since.Format(time.RFC3339)
			}
			return p
		}
		if waiting > 0 {
			out = append(out, TaxTaskSpec{Key: TaxTaskDocumentsFromOwner + ":" + id.String(), Kind: TaxTaskDocumentsFromOwner,
				Title: fmt.Sprintf("Waiting for %d documents from %s", waiting, titledOwner(ctx, tenantID, f.OwnerName, f.OwnerSalutation, "en")), Priority: "low",
				RelatedEntityType: "tax_taxpayer", RelatedEntityID: &id, Params: params(TaxTaskDocumentsFromOwner, waiting)})
		}
		if toCheck > 0 {
			out = append(out, TaxTaskSpec{Key: TaxTaskDocumentsToCheck + ":" + id.String(), Kind: TaxTaskDocumentsToCheck,
				Title: fmt.Sprintf("Check %d documents sent by %s", toCheck, titledOwner(ctx, tenantID, f.OwnerName, f.OwnerSalutation, "en")), Priority: "medium",
				RelatedEntityType: "tax_taxpayer", RelatedEntityID: &id, Params: params(TaxTaskDocumentsToCheck, toCheck)})
		}
	}
	return out, nil
}
