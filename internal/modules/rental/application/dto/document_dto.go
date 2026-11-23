package dto

import "time"

// LeaseDocumentData contains all data needed for lease document generation
type LeaseDocumentData struct {
	// Lease Information
	LeaseID          string
	LeaseNumber      string
	StartDate        string
	EndDate          string
	MonthlyRent      string
	SecurityDeposit  string
	PaymentDueDay    int
	
	// Property Information
	PropertyAddress  string
	PropertyType     string
	Bedrooms         int
	Bathrooms        int
	SquareFootage    float64
	PropertyFeatures []string
	
	// Tenant Information
	TenantName       string
	TenantEmail      string
	TenantPhone      string
	TenantIDNumber   string
	TenantAddress    string
	
	// Landlord Information
	LandlordName     string
	LandlordEmail    string
	LandlordPhone    string
	LandlordAddress  string
	LandlordCompany  string
	
	// Terms and Conditions
	LeaseTerms       LeaseTermsData
	UtilitiesIncluded []string
	Rules            []string
	
	// Signatures
	TenantSignature  string
	LandlordSignature string
	SignedDate       string
	WitnessName      string
	WitnessSignature string
	
	// Metadata
	GeneratedDate    string
	DocumentVersion  string
}

// LeaseTermsData contains lease terms for document generation
type LeaseTermsData struct {
	PaymentFrequency      string
	LateFeeAmount         string
	LateFeeGraceDays      int
	MaxOccupants          int
	PetsAllowed           bool
	PetDeposit            string
	ParkingSpaces         int
	MaintenanceResponsibility string
	TerminationNoticeDays int
	RenewalTerms          string
	SpecialConditions     []string
}

// ReceiptData contains data for rent receipt generation
type ReceiptData struct {
	PaymentID       string
	PaymentDate     string
	Amount          string
	PaymentMethod   string
	ReferenceNumber string
	TenantName      string
	PropertyAddress string
	PeriodCovered   string
	ReceiptNumber   string
	GeneratedDate   string
}

// TerminationNoticeData contains data for termination notice generation
type TerminationNoticeData struct {
	LeaseID             string
	TenantName          string
	PropertyAddress     string
	TerminationDate     string
	Reason              string
	NoticeDays          int
	NoticeDate          string
	SecurityDepositInfo string
	NextSteps           []string
}

// RenewalOfferData contains data for renewal offer generation
type RenewalOfferData struct {
	CurrentLeaseID  string
	CurrentEndDate  string
	ProposedEndDate string
	CurrentRent     string
	ProposedRent    string
	RenewalDeadline string
	Benefits        []string
}

// DocumentResponse represents a generated document response
type DocumentResponse struct {
	DocumentID   string    `json:"document_id"`
	DocumentType string    `json:"document_type"`
	FileName     string    `json:"file_name"`
	URL          string    `json:"url"`
	Size         int       `json:"size"`
	ContentType  string    `json:"content_type"`
	GeneratedAt  time.Time `json:"generated_at"`
}