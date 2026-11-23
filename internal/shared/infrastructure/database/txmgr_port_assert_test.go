package database_test
import (
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/infrastructure/database"
	"testing"
)
func TestPgxTxManager_SatisfiesPort(t *testing.T) {
	var _ persistence.TxManager = database.NewPgxTxManager(nil)
}
