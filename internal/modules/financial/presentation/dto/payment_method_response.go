package dto

import "maagi/internal/modules/financial/application/services"

// PaymentMethodRequiredFieldDTO is the wire representation of a required
// field descriptor for a given payment method.
type PaymentMethodRequiredFieldDTO struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

// PaymentMethodResponse is the wire representation of a single catalog entry
// returned by GET /api/v1/payments/methods.
// Every field carries an explicit json tag (snake_case) per API guidelines.
type PaymentMethodResponse struct {
	Code           string                          `json:"code"`
	LabelEN        string                          `json:"label_en"`
	LabelFR        string                          `json:"label_fr"`
	SortOrder      int                             `json:"sort_order"`
	SettlesAsync   bool                            `json:"settles_async"`
	RequiresFields []PaymentMethodRequiredFieldDTO `json:"requires_fields"`
}

// FromDescriptor maps a service-layer PaymentMethodDescriptor to the wire DTO.
// RequiresFields is always an empty slice (not nil) when the method has no
// required fields, so the JSON output is "[]" rather than "null".
func FromDescriptor(d services.PaymentMethodDescriptor) PaymentMethodResponse {
	fields := make([]PaymentMethodRequiredFieldDTO, 0, len(d.RequiresFields))
	for _, f := range d.RequiresFields {
		fields = append(fields, PaymentMethodRequiredFieldDTO{
			Name:     f.Name,
			Type:     f.Type,
			Required: f.Required,
		})
	}
	return PaymentMethodResponse{
		Code:           d.Code,
		LabelEN:        d.LabelEN,
		LabelFR:        d.LabelFR,
		SortOrder:      d.SortOrder,
		SettlesAsync:   d.SettlesAsync,
		RequiresFields: fields,
	}
}
