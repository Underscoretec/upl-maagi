package modules

import (
	"context"

	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Agency settings that tune the INTERNAL declaration calendar. Defaults come from the country pack; an
// agency can override them. None of them changes a statutory date.
const (
	declarationReminderDaysKey      = "tax.declaration.reminder_days"
	supplementaryInternalDaysKey    = "tax.supplementary_declaration.internal_days"
	declarationInternalOverridesKey = "tax.declaration.internal_target_overrides"
)

// declarationSettingsAdapter reads an agency's overrides of the internal declaration calendar from its
// settings (the config layer snapshot the other agency settings use).
type declarationSettingsAdapter struct {
	snap func() configSnapshotReader
}

func asInt(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	}
	return 0, false
}

func (a declarationSettingsAdapter) InternalOverrides(ctx context.Context, tenantID sharedDomain.ID) (taxDomain.InternalOverrides, error) {
	var out taxDomain.InternalOverrides
	if a.snap == nil || tenantID.IsEmpty() {
		return out, nil
	}
	reader := a.snap()
	if reader == nil {
		return out, nil
	}
	snap, err := reader.GetConfigLayerSnapshot(ctx, tenantID)
	if err != nil {
		return out, err
	}
	if v, ok := snap.Override(declarationReminderDaysKey); ok {
		if list, ok := v.([]any); ok {
			for _, item := range list {
				if n, ok := asInt(item); ok && n >= 0 {
					out.ReminderDays = append(out.ReminderDays, n)
				}
			}
		}
	}
	if v, ok := snap.Override(supplementaryInternalDaysKey); ok {
		if n, ok := asInt(v); ok && n > 0 {
			out.SupplementaryInternalDay = n
		}
	}
	if v, ok := snap.Override(declarationInternalOverridesKey); ok {
		if m, ok := v.(map[string]any); ok {
			out.Targets = map[string]taxDomain.InternalOverride{}
			for key, raw := range m {
				switch t := raw.(type) {
				case string:
					out.Targets[key] = taxDomain.InternalOverride{MonthDay: t}
				default:
					if n, ok := asInt(raw); ok {
						days := n
						out.Targets[key] = taxDomain.InternalOverride{DaysBeforeDeadline: &days}
					}
				}
			}
		}
	}
	return out, nil
}
