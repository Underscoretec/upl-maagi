package domain

import "fmt"

// ListingStatus represents the lifecycle status of a sales listing.
type ListingStatus string

const (
	ListingStatusDraft     ListingStatus = "draft"
	ListingStatusActive    ListingStatus = "active"
	ListingStatusPaused    ListingStatus = "paused"
	ListingStatusSold      ListingStatus = "sold"
	ListingStatusExpired   ListingStatus = "expired"
	ListingStatusWithdrawn ListingStatus = "withdrawn"
)

// IsValid returns true if the status is a recognized value.
func (s ListingStatus) IsValid() bool {
	switch s {
	case ListingStatusDraft, ListingStatusActive, ListingStatusPaused,
		ListingStatusSold, ListingStatusExpired, ListingStatusWithdrawn:
		return true
	}
	return false
}

// String returns the string representation of the status.
func (s ListingStatus) String() string {
	return string(s)
}

// CanTransitionTo returns true if the current status can transition to the target status.
func (s ListingStatus) CanTransitionTo(target ListingStatus) bool {
	switch s {
	case ListingStatusDraft:
		return target == ListingStatusActive || target == ListingStatusWithdrawn
	case ListingStatusActive:
		return target == ListingStatusPaused || target == ListingStatusSold ||
			target == ListingStatusExpired || target == ListingStatusWithdrawn
	case ListingStatusPaused:
		return target == ListingStatusActive || target == ListingStatusWithdrawn
	case ListingStatusSold, ListingStatusExpired, ListingStatusWithdrawn:
		return false // terminal states
	}
	return false
}

// ParseListingStatus parses a string into a ListingStatus.
func ParseListingStatus(s string) (ListingStatus, error) {
	status := ListingStatus(s)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid listing status: %s", s)
	}
	return status, nil
}

// OfferStatus represents the status of a sales offer.
type OfferStatus string

const (
	OfferStatusPending    OfferStatus = "pending"
	OfferStatusAccepted   OfferStatus = "accepted"
	OfferStatusRejected   OfferStatus = "rejected"
	OfferStatusCountered  OfferStatus = "countered"
	OfferStatusWithdrawn  OfferStatus = "withdrawn"
	OfferStatusExpired    OfferStatus = "expired"
)

// IsValid returns true if the status is a recognized value.
func (s OfferStatus) IsValid() bool {
	switch s {
	case OfferStatusPending, OfferStatusAccepted, OfferStatusRejected,
		OfferStatusCountered, OfferStatusWithdrawn, OfferStatusExpired:
		return true
	}
	return false
}

// String returns the string representation of the status.
func (s OfferStatus) String() string {
	return string(s)
}

// CanTransitionTo returns true if the current status can transition to the target status.
func (s OfferStatus) CanTransitionTo(target OfferStatus) bool {
	switch s {
	case OfferStatusPending:
		return target == OfferStatusAccepted || target == OfferStatusRejected ||
			target == OfferStatusCountered || target == OfferStatusWithdrawn || target == OfferStatusExpired
	case OfferStatusCountered:
		return target == OfferStatusAccepted || target == OfferStatusRejected ||
			target == OfferStatusWithdrawn || target == OfferStatusExpired
	case OfferStatusAccepted, OfferStatusRejected, OfferStatusWithdrawn, OfferStatusExpired:
		return false // terminal states
	}
	return false
}

// ParseOfferStatus parses a string into an OfferStatus.
func ParseOfferStatus(s string) (OfferStatus, error) {
	status := OfferStatus(s)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid offer status: %s", s)
	}
	return status, nil
}

// ViewingStatus represents the status of a property viewing.
type ViewingStatus string

const (
	ViewingStatusScheduled  ViewingStatus = "scheduled"
	ViewingStatusConfirmed  ViewingStatus = "confirmed"
	ViewingStatusCompleted  ViewingStatus = "completed"
	ViewingStatusCancelled  ViewingStatus = "cancelled"
	ViewingStatusNoShow     ViewingStatus = "no_show"
)

// IsValid returns true if the status is a recognized value.
func (s ViewingStatus) IsValid() bool {
	switch s {
	case ViewingStatusScheduled, ViewingStatusConfirmed, ViewingStatusCompleted,
		ViewingStatusCancelled, ViewingStatusNoShow:
		return true
	}
	return false
}

// String returns the string representation of the status.
func (s ViewingStatus) String() string {
	return string(s)
}

// CanTransitionTo returns true if the current status can transition to the target status.
func (s ViewingStatus) CanTransitionTo(target ViewingStatus) bool {
	switch s {
	case ViewingStatusScheduled:
		return target == ViewingStatusConfirmed || target == ViewingStatusCancelled
	case ViewingStatusConfirmed:
		return target == ViewingStatusCompleted || target == ViewingStatusNoShow || target == ViewingStatusCancelled
	case ViewingStatusCompleted, ViewingStatusCancelled, ViewingStatusNoShow:
		return false // terminal states
	}
	return false
}

// ParseViewingStatus parses a string into a ViewingStatus.
func ParseViewingStatus(s string) (ViewingStatus, error) {
	status := ViewingStatus(s)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid viewing status: %s", s)
	}
	return status, nil
}

// ViewingType represents the type of property viewing.
type ViewingType string

const (
	ViewingTypeInPerson    ViewingType = "in_person"
	ViewingTypeVirtual     ViewingType = "virtual"
	ViewingTypeSelfGuided  ViewingType = "self_guided"
)

// IsValid returns true if the type is a recognized value.
func (t ViewingType) IsValid() bool {
	switch t {
	case ViewingTypeInPerson, ViewingTypeVirtual, ViewingTypeSelfGuided:
		return true
	}
	return false
}

// String returns the string representation of the type.
func (t ViewingType) String() string {
	return string(t)
}

// ParseViewingType parses a string into a ViewingType.
func ParseViewingType(s string) (ViewingType, error) {
	vtype := ViewingType(s)
	if !vtype.IsValid() {
		return "", fmt.Errorf("invalid viewing type: %s", s)
	}
	return vtype, nil
}

// TransactionStatus represents the status of a sales transaction.
type TransactionStatus string

const (
	TransactionStatusPending    TransactionStatus = "pending"
	TransactionStatusInProgress TransactionStatus = "in_progress"
	TransactionStatusCompleted  TransactionStatus = "completed"
	TransactionStatusCancelled  TransactionStatus = "cancelled"
)

// IsValid returns true if the status is a recognized value.
func (s TransactionStatus) IsValid() bool {
	switch s {
	case TransactionStatusPending, TransactionStatusInProgress,
		TransactionStatusCompleted, TransactionStatusCancelled:
		return true
	}
	return false
}

// String returns the string representation of the status.
func (s TransactionStatus) String() string {
	return string(s)
}

// CanTransitionTo returns true if the current status can transition to the target status.
func (s TransactionStatus) CanTransitionTo(target TransactionStatus) bool {
	switch s {
	case TransactionStatusPending:
		return target == TransactionStatusInProgress || target == TransactionStatusCancelled
	case TransactionStatusInProgress:
		return target == TransactionStatusCompleted || target == TransactionStatusCancelled
	case TransactionStatusCompleted, TransactionStatusCancelled:
		return false // terminal states
	}
	return false
}

// ParseTransactionStatus parses a string into a TransactionStatus.
func ParseTransactionStatus(s string) (TransactionStatus, error) {
	status := TransactionStatus(s)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid transaction status: %s", s)
	}
	return status, nil
}
