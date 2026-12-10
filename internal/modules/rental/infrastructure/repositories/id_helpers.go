package repositories

import "maagi/internal/shared/domain"

// orZeroID returns id, or fallback when id is empty.
func orZeroID(id, fallback domain.ID) domain.ID {
	if id.IsEmpty() {
		return fallback
	}
	return id
}
