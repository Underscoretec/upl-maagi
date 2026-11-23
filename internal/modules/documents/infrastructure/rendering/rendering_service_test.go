package rendering

import (
	sharedLogger "maagi/internal/shared/infrastructure/logger"
	"testing"
)

func TestExtractDataFieldNames(t *testing.T) {
	logger := sharedLogger.NewDefaultDomainLogger()
	svc, err := NewRenderingService(logger)
	if err != nil {
		t.Fatalf("failed to create rendering service: %v", err)
	}

	tpl := `
        {{data.InvoiceNumber}}
        {{#each data.Items}}
            {{this.Description}} {{this.Quantity}}
        {{/each}}
        {{data.Client.Name}}
        {{formatCurrency data.TotalAmount "USD"}}
        {{branding.logo_url}}
        {{language}}
    `

	names := svc.ExtractDataFieldNames(tpl)

	expected := map[string]bool{
		"InvoiceNumber": true,
		"Items":         true,
		"Client":        true, // From dotted path; later treated as object by kinds
		"TotalAmount":   true,
	}
	for k := range expected {
		found := false
		for _, n := range names {
			if n == k {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected name %s to be present; got %v", k, names)
		}
	}
}

func TestExtractFieldKinds(t *testing.T) {
	logger := sharedLogger.NewDefaultDomainLogger()
	svc, err := NewRenderingService(logger)
	if err != nil {
		t.Fatalf("failed to create rendering service: %v", err)
	}

	tpl := `
        {{#each data.Items}}
            {{this.Description}} {{this.Quantity}}
        {{/each}}
        {{data.Client.Name}}
        {{data.TotalAmount}}
    `

	kinds := svc.ExtractFieldKinds(tpl)

	if kinds["Items"] != "array" {
		t.Fatalf("expected Items to be array, got %s", kinds["Items"])
	}
	if kinds["Client"] != "object" {
		t.Fatalf("expected Client to be object, got %s", kinds["Client"])
	}
	if kinds["TotalAmount"] == "" {
		t.Fatalf("expected TotalAmount to have a kind (string by default)")
	}
}

func TestExtractStructuredFields(t *testing.T) {
	logger := sharedLogger.NewDefaultDomainLogger()
	svc, err := NewRenderingService(logger)
	if err != nil {
		t.Fatalf("failed to create rendering service: %v", err)
	}

	tpl := `
		{{#each data.Items}}
			<tr>
				<td>{{this.Description}}</td>
				<td>{{this.Quantity}}</td>
				<td>{{this.UnitPrice}}</td>
				<td>{{this.Total}}</td>
			</tr>
		{{/each}}
		{{data.Client.Name}}
		{{data.Client.Email}}
		{{data.Client.Address.Street}}
		{{data.TotalAmount}}
	`

	structured := svc.ExtractStructuredFields(tpl)

	// Arrays: Items should have itemProps collected
	items, ok := structured["Items"]
	if !ok {
		t.Fatalf("expected Items entry in structured fields")
	}
	if items["kind"] != "array" {
		t.Fatalf("expected Items kind=array, got %v", items["kind"])
	}
	ip, ok := items["itemProps"].([]string)
	if !ok || len(ip) == 0 {
		t.Fatalf("expected Items.itemProps to be non-empty slice")
	}
	// Must contain specific props
	requiredItemProps := map[string]bool{"Description": true, "Quantity": true, "UnitPrice": true, "Total": true}
	for _, p := range ip {
		delete(requiredItemProps, p)
	}
	if len(requiredItemProps) != 0 {
		t.Fatalf("missing expected itemProps: %v", requiredItemProps)
	}

	// Objects: Client should have props collected (first-level only)
	client, ok := structured["Client"]
	if !ok {
		t.Fatalf("expected Client entry in structured fields")
	}
	if client["kind"] != "object" {
		t.Fatalf("expected Client kind=object, got %v", client["kind"])
	}
	cp, ok := client["props"].([]string)
	if !ok || len(cp) == 0 {
		t.Fatalf("expected Client.props to be non-empty slice")
	}
	// Should include Name and Email; Address is first-level prop even though Street is nested
	needClientProps := map[string]bool{"Name": true, "Email": true, "Address": true}
	for _, p := range cp {
		delete(needClientProps, p)
	}
	if len(needClientProps) != 0 {
		t.Fatalf("missing expected client props: %v", needClientProps)
	}
}
