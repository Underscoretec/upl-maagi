package domain

import "context"

// NoopUnitOfWork is a no-op implementation of UnitOfWork.
// It is useful when a service requires the UnitOfWork interface but the
// actual transactional consistency is managed directly via gorm.DB.Transaction.
type NoopUnitOfWork struct {
	repos map[string]interface{}
}

// NewNoopUnitOfWork returns a NoopUnitOfWork that satisfies the UnitOfWork interface.
func NewNoopUnitOfWork() *NoopUnitOfWork {
	return &NoopUnitOfWork{repos: make(map[string]interface{})}
}

func (n *NoopUnitOfWork) Begin(_ context.Context) error       { return nil }
func (n *NoopUnitOfWork) Commit() error                       { return nil }
func (n *NoopUnitOfWork) Rollback() error                     { return nil }
func (n *NoopUnitOfWork) RegisterRepository(name string, repo interface{}) {
	n.repos[name] = repo
}
func (n *NoopUnitOfWork) GetRepository(name string) interface{} {
	return n.repos[name]
}
func (n *NoopUnitOfWork) Execute(_ context.Context, fn func(uow UnitOfWork) error) error {
	return fn(n)
}
