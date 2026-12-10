package services

import (
	"context"
	"errors"
	"testing"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/documentrender"
	"maagi/internal/shared/domain"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
)

type statementFakeQueue struct {
	reqs []documentrender.Request
	err  error
}

func (f *statementFakeQueue) Enqueue(_ context.Context, reqs ...documentrender.Request) error {
	f.reqs = append(f.reqs, reqs...)
	return f.err
}

func TestQueueStatementPDF(t *testing.T) {
	statement := &ownerDomain.OwnerStatement{
		AggregateRoot:   domain.NewAggregateRoot(domain.NewID(), domain.NewID(), domain.NewID()),
		StatementNumber: "STMT-2026-0042",
	}

	t.Run("queues the render with the statement number as label", func(t *testing.T) {
		queue := &statementFakeQueue{}
		s := &OwnerStatementService{logger: sharedLogger.NewDefaultDomainLogger()}
		s.SetRenderQueue(queue)
		if !s.queueStatementPDF(context.Background(), statement) {
			t.Fatal("want queued")
		}
		want := documentrender.Request{
			Kind: documentrender.KindOwnerStatement, TenantID: statement.TenantID, EntityID: statement.ID,
			Label: "STMT-2026-0042",
		}
		if len(queue.reqs) != 1 || queue.reqs[0] != want {
			t.Fatalf("queued %+v, want %+v", queue.reqs, want)
		}
	})

	t.Run("reports not queued so the caller renders itself", func(t *testing.T) {
		s := &OwnerStatementService{logger: sharedLogger.NewDefaultDomainLogger()}
		if s.queueStatementPDF(context.Background(), statement) {
			t.Fatal("no queue: want not queued")
		}
		s.SetRenderQueue(&statementFakeQueue{err: errors.New("jobs not running")})
		if s.queueStatementPDF(context.Background(), statement) {
			t.Fatal("queue error: want not queued")
		}
	})
}
