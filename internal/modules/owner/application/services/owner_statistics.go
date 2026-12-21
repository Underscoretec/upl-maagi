package services

import (
	"context"
	"fmt"
	"math"
	"time"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// OwnerStatCount is one card: the count now, the count at the start of the
// month, and the change between them.
type OwnerStatCount struct {
	Count int64 `json:"count"`
	// PreviousMonth counts the owners that already existed before the start of
	// this month. A status or type is the owner's current one (no history is kept).
	PreviousMonth int64 `json:"previous_month"`
	Change        int64 `json:"change"`
	// ChangePercent is Change relative to PreviousMonth; absent when there was
	// nothing last month to compare with.
	ChangePercent *float64 `json:"change_percent,omitempty"`
}

// OwnerStatistics backs the owner list's summary cards.
type OwnerStatistics struct {
	Total       OwnerStatCount            `json:"total"`
	ByStatus    map[string]OwnerStatCount `json:"by_status"`
	ByOwnerType map[string]OwnerStatCount `json:"by_owner_type"`
}

func statCount(current, previous int64) OwnerStatCount {
	c := OwnerStatCount{Count: current, PreviousMonth: previous, Change: current - previous}
	if previous > 0 {
		p := math.Round(float64(c.Change)/float64(previous)*1000) / 10
		c.ChangePercent = &p
	}
	return c
}

// GetOwnerStatistics counts the tenant's owners by status and by owner type, with
// the change since the start of the current month (UTC).
func (s *OwnerService) GetOwnerStatistics(ctx context.Context, tenantID domain.ID) (*OwnerStatistics, error) {
	reader, ok := s.ownerRepo.(ownerDomain.OwnerStatsReader)
	if !ok {
		return nil, fmt.Errorf("owner repository does not support statistics")
	}
	now := time.Now().UTC()
	cutoff := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	rows, err := reader.OwnerStatsRows(ctx, tenantID, cutoff)
	if err != nil {
		return nil, fmt.Errorf("failed to count owners: %w", err)
	}
	return buildOwnerStatistics(rows), nil
}

func buildOwnerStatistics(rows []ownerDomain.OwnerStatsRow) *OwnerStatistics {
	var total, totalPrev int64
	status := map[string][2]int64{}
	kind := map[string][2]int64{}
	for _, r := range rows {
		total += r.Current
		totalPrev += r.Previous
		st := status[r.Status]
		status[r.Status] = [2]int64{st[0] + r.Current, st[1] + r.Previous}
		ty := kind[r.OwnerType]
		kind[r.OwnerType] = [2]int64{ty[0] + r.Current, ty[1] + r.Previous}
	}
	out := &OwnerStatistics{
		Total:       statCount(total, totalPrev),
		ByStatus:    map[string]OwnerStatCount{},
		ByOwnerType: map[string]OwnerStatCount{},
	}
	for k, v := range status {
		out.ByStatus[k] = statCount(v[0], v[1])
	}
	for k, v := range kind {
		if k == "" {
			k = "unknown"
		}
		out.ByOwnerType[k] = statCount(v[0], v[1])
	}
	return out
}
