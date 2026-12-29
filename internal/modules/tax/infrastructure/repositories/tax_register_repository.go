package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/tax/application/interfaces"
	taxsqlc "maagi/internal/modules/tax/infrastructure/sqlc"
	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// tax_register_repository.go — the tax status register's read (property tax redesign P0.5a).

// SqlcTaxRegisterRepository implements interfaces.TaxRegisterRepository.
type SqlcTaxRegisterRepository struct{ pool *pgxpool.Pool }

// NewSqlcTaxRegisterRepository builds the repository.
func NewSqlcTaxRegisterRepository(pool *pgxpool.Pool) *SqlcTaxRegisterRepository {
	return &SqlcTaxRegisterRepository{pool: pool}
}

// ListRegisterRows returns the tax files of a fiscal year with their figures.
func (r *SqlcTaxRegisterRepository) ListRegisterRows(ctx context.Context, tenantID sharedDomain.ID, f interfaces.RegisterFilter) ([]interfaces.RegisterRow, error) {
	out := []interfaces.RegisterRow{}
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role(ctx), func(ctx context.Context, tx pgx.Tx) error {
		rows, err := taxsqlc.NewQuerier(tx).ListRegisterRows(ctx, taxdb.ListRegisterRowsParams{
			TenantID: idToPgUUID(tenantID), FiscalYearID: idToPgUUID(f.FiscalYearID), OwnerID: optPgUUID(f.OwnerID),
			Search: optText(strings.TrimSpace(f.Search)),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			var props []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
				Code  string `json:"code"`
			}
			if len(row.Properties) > 0 {
				if err := json.Unmarshal(row.Properties, &props); err != nil {
					return fmt.Errorf("decode register properties: %w", err)
				}
			}
			reg := interfaces.RegisterRow{
				DossierID: pgUUIDToID(row.ID), TaxableAssetID: pgUUIDToID(row.TaxableAssetID), TaxpayerProfileID: pgUUIDToIDPtr(row.TaxpayerProfileID),
				OwnerID: pgUUIDToID(row.TaxpayerOwnerID), OwnerName: row.OwnerName, OwnerSalutation: row.OwnerSalutation, OwnerCode: row.OwnerCode, TaxpayerType: row.TaxpayerType,
				AccountNumberMissing: row.AccountNumberMissing, Currency: row.Currency, Status: row.Status, Origin: row.Origin,
				AssetLabel: row.AssetLabel, AssetAuthorityReference: row.AssetAuthorityReference, Properties: []interfaces.DossierProperty{},
				ArticleNumber: row.ArticleNumber, AccountingPost: row.AccountingPost, OwnerNote: row.OwnerNote,
				OwnerNoteUpdatedAt: tstzToTimePtr(row.OwnerNoteUpdatedAt),
				Assessed:           row.Assessed, NoticeCount: row.NoticeCount, LinesToComplete: row.LinesToComplete, NoticesImported: row.NoticesImported,
				PreviousAssessed: row.PreviousAssessed, PreviousHasNotice: row.PreviousHasNotice,
				PreviousYearTotal: int64PtrFromPg(row.PreviousYearTotal), EstimatedTotal: int64PtrFromPg(row.EstimatedTotal),
				ObligationsTotal: row.ObligationsTotal, PaidTotal: row.PaidTotal, CarriedForward: row.CarriedForwardArrears,
				NextDueDate: tstzToTimePtr(row.NextDueDate), NextDueAmount: row.NextDueAmount, OverdueAmount: row.OverdueAmount,
				OverdueCount: row.OverdueCount, PlannedAmount: row.PlannedAmount,
				PaidFromReserve: row.PaidFromReserve, PaidByAdvance: row.PaidByAdvance, PaidByOwner: row.PaidByOwner, PaidOpening: row.PaidOpening,
				CreditsWithholding: row.CreditsWithholding, CreditsRelief: row.CreditsRelief, CreditsApplied: row.CreditsApplied,
				CreditsHeld: row.CreditsHeld, ReceiptsMissing: row.CenterReceiptsMissing + row.OwnerReceiptsMissing,
				OwnerReceiptsMissing: row.OwnerReceiptsMissing, LastStatementAt: tstzToTimePtr(row.LastStatementAt),
				StatementFilesMissing: row.StatementFilesMissing, OpenDifferenceRows: row.OpenDifferenceRows, PaidNotBooked: row.PaidNotBooked,
				HasActivePlan: row.HasActivePlan, HasProposedPlan: row.HasProposedPlan,
			}
			for _, p := range props {
				id, err := sharedDomain.ParseID(p.ID)
				if err != nil {
					continue
				}
				reg.Properties = append(reg.Properties, interfaces.DossierProperty{ID: id, Title: p.Title, Code: p.Code})
			}
			out = append(out, reg)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list register rows: %w", err)
	}
	return out, nil
}

var _ interfaces.TaxRegisterRepository = (*SqlcTaxRegisterRepository)(nil)
