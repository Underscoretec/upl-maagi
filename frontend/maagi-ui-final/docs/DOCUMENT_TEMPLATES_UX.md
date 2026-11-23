# Document templates — frontend UX flow

How users **set up templates** (onboarding), **configure branding**, and **generate documents**. Template specs and `.hbs` files live in the repo under `docs/proposals/agency/templates/`.

---

## Primary flow: Template onboarding (step-by-step)

**Administration** → **Document templates** opens the **template onboarding wizard**. At the end, the user has a template set as default and can generate documents.

| Step | What the user sees | Action |
|------|--------------------|--------|
| **1. Document type** | Grid of cards: Invoice, Receipt, Statement, Lease, Notice, Letter | Pick one → Next |
| **2. How to set up** | Three options: **Use default template** (recommended), **Upload my template** (.hbs), **Create from scratch** (visual editor) | Pick one → Next |
| **3. Action** | **Use default:** list of built-in templates → “Use this template” (clone + set default). **Upload:** file picker + name → “Upload & set as default”. **Create from scratch:** redirect to template editor with type pre-filled | Complete the action |
| **4. Done** | Success screen: “Your template is ready” + **Generate a document** + **Add another template** + link to **Manage existing templates** | User can generate or add more |

- **Routes:** `/administration/templates` = onboarding wizard. `/administration/templates/manage` = manage list (defaults, upload .hbs, create, set default).
- **Components:** `TemplateOnboardingPage.vue` (wizard), `DocumentTemplatesAdminPage.vue` (manage).

---

## Other flows

| Step | Screen / entry point | Action |
|------|----------------------|--------|
| **Branding** | **Settings** → **Branding** | Set logo, company name, address, colors, footer, stamp. `PUT /api/v1/documents/brand-settings`. |
| **Generate** | **Documents** → **Generate Document** → pick type (e.g. Invoice) | Select renter/lease, dates; generate. `POST /api/v1/documents/generate` returns `download_url`. |

---

## Key routes and components

- **Template onboarding (main entry):** `TemplateOnboardingPage.vue` — `/administration/templates` — step-by-step wizard.
- **Manage templates:** `DocumentTemplatesAdminPage.vue` — `/administration/templates/manage` — list, “Set up a template” (→ onboarding), “Upload custom (.hbs)”, “Create template”, set default, edit, duplicate.
- **Branding:** `BrandSettingsPage.vue` — `/settings/branding` — `documentBrandApi`, `companyBrandingApi`.
- **Create template (editor):** `CreateTemplatePage.vue` — `/documents/templates/create` — visual/HTML editor; can be opened from onboarding (“Create from scratch”) or from manage.
- **Generate:** `GenerateDocumentPage.vue` → type-specific pages (e.g. `GenerateInvoicePage.vue`) — `documentApi.generateDocument()`.
- **Documents list:** `DocumentsManagementPage.vue` — `/documents` — list, regenerate, send.

---

## Creating an invoice template (UX)

1. **Onboarding (recommended)**  
   **Administration** → **Document templates** → Step 1: choose **Invoice** → Step 2: **Use default template** → Step 3: **Use this template** on the built-in option. No file upload. Done.

2. **Upload .hbs**  
   Same onboarding → Step 2: **Upload my template** → Step 3: select file, name, **Upload & set as default**. Or from **Manage templates**: **Upload custom (.hbs)**.

3. **Create from scratch**  
   Onboarding → Step 2: **Create from scratch** (redirects to editor with type=invoice). Or **Manage templates** → **Create template**.

After setup, **Documents** → **Generate Document** → **Invoice** uses the default invoice template. Data comes from renter/lease; branding is merged by the backend.

---

## References

- Template docs and data contracts: **`docs/proposals/agency/templates/`**
  - [README.md](../../../docs/proposals/agency/templates/README.md) — index, frontend flow, how to create an invoice template
  - [document-generation-api-guide.md](../../../docs/proposals/agency/templates/document-generation-api-guide.md) — API, data contracts, Handlebars helpers
- Frontend: `src/services/documentApi.ts` (`setupTemplate`, `cloneTemplate`, `generateDocument`), `src/services/documentBrandApi.ts`, `src/services/brandService.ts`
