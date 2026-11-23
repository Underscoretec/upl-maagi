# HTML Template-Based PDF Generation System

## Overview

Replace the current `go-invoice-generator` approach with a flexible HTML template system that allows:
1. **Custom HTML templates** stored in the file storage module
2. **Dynamic data injection** using template variables ({{invoice_number}}, {{client_name}}, etc.)
3. **Chromedp** for HTML to PDF conversion
4. **Per-tenant/per-user template customization**

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     Invoice PDF Generation Flow                  │
└─────────────────────────────────────────────────────────────────┘

1. Invoice Created Event
   ↓
2. PDF Event Handler receives event
   ↓
3. Fetch Invoice data from repository
   ↓
4. Load HTML Template (from file storage or database)
   ↓
5. Render Template with Invoice data
   ├─ Replace {{invoice_number}} → "INV-001"
   ├─ Replace {{client_name}} → "John Doe"
   ├─ Loop through {{#items}} for line items
   └─ Calculate {{total_amount}}, {{tax}}, etc.
   ↓
6. Generate PDF using Chromedp
   ├─ Start headless Chrome
   ├─ Load rendered HTML
   ├─ Print to PDF
   └─ Return PDF bytes
   ↓
7. Upload PDF to File Storage
   ↓
8. Return storage URL
```

## Components

### 1. Domain Model (`internal/modules/invoice/domain/html_template.go`)

```go
type HTMLTemplate struct {
    domain.AggregateRoot
    Name         string
    Description  string
    HTMLContent  string                    // Raw HTML with placeholders
    CSSContent   string                    // Optional CSS  
    IsDefault    bool
    IsActive     bool
    Category     TemplateCategory          // standard, modern, minimal
    Variables    []TemplateVariable        // List of required variables
    Metadata     map[string]interface{}    // Custom metadata
}

type TemplateCategory string
const (
    TemplateCategoryStandard TemplateCategory = "standard"
    TemplateCategoryModern   TemplateCategory = "modern"
    TemplateCategoryMinimal  TemplateCategory = "minimal"
)

type TemplateVariable struct {
    Name        string
    Type        string  // string, number, array, object
    Required    bool
    Description string
}
```

### 2. Template Renderer (`internal/modules/invoice/application/services/template_renderer.go`)

```go
type TemplateRenderer struct {
    logger sharedDomain.Logger
}

func (r *TemplateRenderer) Render(
    template *domain.HTMLTemplate,
    data map[string]interface{},
) (string, error) {
    // Use html/template or custom parser
    // Replace {{variable}} with actual values
    // Handle loops {{#items}}...{{/items}}
    // Handle conditionals {{#if}}...{{/if}}
}
```

### 3. Chromedp PDF Generator (`internal/modules/invoice/infrastructure/chromedp_generator.go`)

```go
type ChromedpPDFGenerator struct {
    logger sharedDomain.Logger
}

func (g *ChromedpPDFGenerator) GeneratePDF(
    htmlContent string,
) ([]byte, error) {
    ctx, cancel := chromedp.NewContext(context.Background())
    defer cancel()
    
    var pdfBuffer []byte
    err := chromedp.Run(ctx,
        chromedp.Navigate("about:blank"),
        chromedp.ActionFunc(func(ctx context.Context) error {
            frameTree, err := page.GetFrameTree().Do(ctx)
            if err != nil {
                return err
            }
            return page.SetDocumentContent(frameTree.Frame.ID, htmlContent).Do(ctx)
        }),
        chromedp.ActionFunc(func(ctx context.Context) error {
            buf, _, err := page.PrintToPDF().
                WithPrintBackground(true).
                WithPreferCSSPageSize(true).
                Do(ctx)
            pdfBuffer = buf
            return err
        }),
    )
    
    return pdfBuffer, err
}
```

### 4. Template Repository (`internal/modules/invoice/infrastructure/repositories/html_template_repository.go`)

```go
type HTMLTemplateRepository interface {
    Create(ctx context.Context, template *domain.HTMLTemplate) error
    GetByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.HTMLTemplate, error)
    GetDefaultTemplate(ctx context.Context, tenantID sharedDomain.ID) (*domain.HTMLTemplate, error)
    List(ctx context.Context, tenantID sharedDomain.ID) ([]*domain.HTMLTemplate, error)
    Update(ctx context.Context, template *domain.HTMLTemplate) error
    Delete(ctx context.Context, id, tenantID sharedDomain.ID) error
    SetAsDefault(ctx context.Context, id, tenantID sharedDomain.ID) error
}
```

### 5. Template Management API

```
POST   /api/v1/templates/html          - Upload new HTML template
GET    /api/v1/templates/html           - List all templates
GET    /api/v1/templates/html/:id       - Get specific template
PUT    /api/v1/templates/html/:id       - Update template
DELETE /api/v1/templates/html/:id       - Delete template
POST   /api/v1/templates/html/:id/default - Set as default
GET    /api/v1/templates/html/variables - Get available variables
```

## Template Variables

### Invoice Variables
```
{{invoice_number}}        - INV-001
{{invoice_date}}          - 2025-11-05
{{due_date}}              - 2025-12-05
{{currency}}              - XOF
{{subtotal}}              - 250,000
{{tax}}                   - 45,000
{{total}}                 - 295,000
{{notes}}                 - Payment terms
```

### Client Variables
```
{{client_name}}           - John Doe
{{client_email}}          - john@example.com
{{client_phone}}          - +225 XX XX XX XX
{{client_address}}        - Full address
```

### Company Variables
```
{{company_name}}          - Maagi Real Estate
{{company_address}}       - Abidjan, Côte d'Ivoire
{{company_email}}         - contact@maagi.com
{{company_phone}}         - +225 XX XX XX XX
{{company_logo_url}}      - https://...
```

### Line Items (Loop)
```html
{{#items}}
  <tr>
    <td>{{description}}</td>
    <td>{{quantity}}</td>
    <td>{{unit_price}}</td>
    <td>{{total}}</td>
  </tr>
{{/items}}
```

## Default HTML Templates

### Template 1: Standard Professional
- Clean layout
- Company logo at top
- Two-column layout (company info vs client info)
- Table for line items
- Clear totals section
- Footer with payment terms

### Template 2: Modern Minimal
- Bold typography
- Minimalist design
- Single column layout
- Accent color for headings
- Clean spacing

### Template 3: Classic Business
- Traditional invoice layout
- Bordered sections
- Formal styling
- Professional appearance

## Database Schema

```sql
CREATE TABLE invoice.html_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    html_content TEXT NOT NULL,
    css_content TEXT,
    is_default BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    category VARCHAR(50) NOT NULL,
    variables JSONB DEFAULT '[]',
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    CONSTRAINT fk_html_templates_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    CONSTRAINT fk_html_templates_created_by FOREIGN KEY (created_by) REFERENCES user_management.users(id) ON DELETE RESTRICT
);

CREATE INDEX idx_html_templates_tenant_id ON invoice.html_templates(tenant_id);
CREATE INDEX idx_html_templates_is_default ON invoice.html_templates(is_default) WHERE is_default = TRUE;
CREATE INDEX idx_html_templates_category ON invoice.html_templates(category);
```

## Implementation Steps

1. ✅ Install chromedp
2. ⏳ Create HTML template domain model
3. ⏳ Create template renderer service
4. ⏳ Create chromedp PDF generator
5. ⏳ Create template repository
6. ⏳ Create default HTML templates
7. ⏳ Create template management API
8. ⏳ Update PDF event handler
9. ⏳ Remove go-invoice-generator code
10. ⏳ Add database migration

## Benefits

✅ **Flexibility**: Users can create custom templates
✅ **No library dependency**: Pure HTML/CSS
✅ **Designer-friendly**: Templates can be created by designers
✅ **Branding**: Full control over invoice appearance
✅ **Dynamic**: All invoice data can be displayed
✅ **File Storage Integration**: Templates stored securely
✅ **Per-tenant customization**: Each tenant can have unique templates

## Migration from go-invoice-generator

1. Keep existing code working
2. Add HTML template system in parallel
3. Create default HTML templates that match current output
4. Switch PDF handler to use new system
5. Remove old go-invoice-generator code
6. Update documentation

## Testing Strategy

1. Unit tests for template renderer
2. Integration tests for PDF generation
3. End-to-end tests for full flow
4. Template validation tests
5. Performance tests for chromedp

## Security Considerations

1. **XSS Prevention**: Sanitize HTML content
2. **Template Validation**: Validate HTML before storage
3. **Tenant Isolation**: Ensure templates are tenant-specific
4. **File Size Limits**: Limit HTML template size
5. **Resource Limits**: Limit chromedp resource usage

## Performance Optimization

1. **Template Caching**: Cache rendered templates
2. **Chromedp Pool**: Reuse chromedp contexts
3. **Async Generation**: Generate PDFs asynchronously
4. **Lazy Loading**: Load templates on demand

---

This system provides maximum flexibility while maintaining simplicity and performance.
