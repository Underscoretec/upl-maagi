package domain

import "time"

// declaration_form.go — what a property declaration prints (property tax redesign P1.3): the taxpayer, the parcel
// and its properties, and one row per lease in force during the reference year. A snapshot taken when the
// declaration is prepared, refreshed while it is in preparation; the printed form is produced from it.

// DeclarationFormTaxpayer is the taxpayer part of the form.
type DeclarationFormTaxpayer struct {
	OwnerID            string `json:"owner_id"`
	Name               string `json:"name"`
	Salutation         string `json:"salutation,omitempty"`
	OwnerCode          string `json:"owner_code,omitempty"`
	TaxpayerType       string `json:"taxpayer_type,omitempty"`
	LegalForm          string `json:"legal_form,omitempty"`
	HasAccountNumber   bool   `json:"has_account_number"`
	AccountNumberLast4 string `json:"account_number_last4,omitempty"`
	Phone              string `json:"phone,omitempty"`
	Email              string `json:"email,omitempty"`
	Address            string `json:"address,omitempty"`
	City               string `json:"city,omitempty"`
}

// DeclarationFormProperty is one property of the parcel.
type DeclarationFormProperty struct {
	PropertyID      string `json:"property_id"`
	Title           string `json:"title"`
	Code            string `json:"code,omitempty"`
	PropertyType    string `json:"property_type,omitempty"`
	Address         string `json:"address,omitempty"`
	City            string `json:"city,omitempty"`
	Municipality    string `json:"municipality,omitempty"`
	District        string `json:"district,omitempty"`
	Neighborhood    string `json:"neighborhood,omitempty"`
	Estate          string `json:"estate,omitempty"`
	LotNumber       string `json:"lot_number,omitempty"`
	Block           string `json:"block,omitempty"`
	Parcel          string `json:"parcel,omitempty"`
	Section         string `json:"section,omitempty"`
	TitleDeedNumber string `json:"title_deed_number,omitempty"`
	LandRegistryRef string `json:"land_registry_ref,omitempty"`
}

// DeclarationFormLease is one lease row: the monthly rent and the rent annualised (the form's note 5), with the
// months of the reference year it covered.
type DeclarationFormLease struct {
	LeaseID       string     `json:"lease_id"`
	LeaseNumber   string     `json:"lease_number,omitempty"`
	PropertyID    string     `json:"property_id"`
	Unit          string     `json:"unit,omitempty"`
	LeaseType     string     `json:"lease_type,omitempty"`
	RenterName    string     `json:"renter_name"`
	StartDate     *time.Time `json:"start_date,omitempty"`
	EndDate       *time.Time `json:"end_date,omitempty"`
	MonthsInYear  int        `json:"months_in_year"`
	MonthlyRent   int64      `json:"monthly_rent"`
	AnnualRent    int64      `json:"annual_rent"`
	Included      bool       `json:"included"`
	ExcludeReason string     `json:"exclude_reason,omitempty"`
}

// DeclarationForm is the whole snapshot.
type DeclarationForm struct {
	ReferenceYear      int                       `json:"reference_year"`
	Currency           string                    `json:"currency"`
	Taxpayer           DeclarationFormTaxpayer   `json:"taxpayer"`
	AssetLabel         string                    `json:"asset_label"`
	CadastralReference string                    `json:"cadastral_reference,omitempty"`
	Properties         []DeclarationFormProperty `json:"properties"`
	Leases             []DeclarationFormLease    `json:"leases"`
}

// AnnualRentalValue is the sum of the included rows' annualised rents.
func (f DeclarationForm) AnnualRentalValue() int64 {
	var total int64
	for _, l := range f.Leases {
		if l.Included {
			total += l.AnnualRent
		}
	}
	return total
}

// KeepExclusions carries the agent's excluded rows over a refresh: a lease left out before stays out, with its
// reason.
func (f *DeclarationForm) KeepExclusions(previous DeclarationForm) {
	out := map[string]string{}
	for _, l := range previous.Leases {
		if !l.Included {
			out[l.LeaseID] = l.ExcludeReason
		}
	}
	for i := range f.Leases {
		if reason, ok := out[f.Leases[i].LeaseID]; ok {
			f.Leases[i].Included, f.Leases[i].ExcludeReason = false, reason
		}
	}
}

// SetLeaseIncluded includes or leaves out one lease row; leaving one out needs a reason. Reports whether the lease
// is on the form.
func (f *DeclarationForm) SetLeaseIncluded(leaseID string, included bool, reason string) bool {
	for i := range f.Leases {
		if f.Leases[i].LeaseID == leaseID {
			f.Leases[i].Included = included
			if included {
				f.Leases[i].ExcludeReason = ""
			} else {
				f.Leases[i].ExcludeReason = reason
			}
			return true
		}
	}
	return false
}
