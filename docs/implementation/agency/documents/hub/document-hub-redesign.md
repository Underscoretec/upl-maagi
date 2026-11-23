# Document Hub Redesign

**Created**: 2026-04-05
**Status**: PROPOSED
**Priority**: HIGH

---

## 1. Current State

The Document Hub (`/documents/centre-de-documents`) displays all documents for the tenant in a flat list. Key limitations:

| Issue | Impact |
|-------|--------|
| No bulk actions | Deleting stale documents after re-imports requires one-by-one deletion |
| No document owner context | Cannot tell which property, renter, or lease a document belongs to |
| No filtering by entity | Cannot show "all invoices for property X" or "all receipts for renter Y" |
| Flat list only | Hundreds of documents with no grouping or hierarchy |

---

## 2. Proposed Changes

### 2.1 Bulk Selection & Actions

**Selection controls:**
- Checkbox on each document row
- "Select All" / "Deselect All" toggle in the header
- Selection count badge: "3 selected"
- Shift+click for range selection

**Bulk action bar** (appears when 1+ documents selected):
```
┌──────────────────────────────────────────────────────────────────┐
│ ☑ 3 documents selected        [Download All] [Delete Selected]  │
└──────────────────────────────────────────────────────────────────┘
```

- **Download All**: Zip and download selected files
- **Delete Selected**: Confirm dialog → "Delete 3 documents? This cannot be undone." → [Cancel] [Delete]

**Implementation:**
- Add `selectedIds: Set<string>` reactive state
- Add checkbox column to the table
- Floating action bar component at top or bottom
- Bulk delete API: `DELETE /api/v1/files/bulk` with `{ file_ids: [...] }`

### 2.2 Document Owner Context

Add columns to identify the document's entity:

| Column | Source | Example |
|--------|--------|---------|
| **Entity** | Derived from `entity_ref` on the document | "Lease LSE-20260404-d83468dc" |
| **Property** | Property name from lease/entity | "Appartement 4 pièces (Immeuble IMPALA)" |
| **Renter/Owner** | Person name from lease/entity | "Ndzie Claudia Maria Aboudi" |

**Table layout:**

```
┌─────┬──────────────────────┬──────────────────┬──────────────────────┬──────────┬────────┬──────────┬─────────┐
│  ☐  │ NAME                 │ ENTITY           │ PROPERTY / PERSON    │ CATEGORY │ SIZE   │ UPLOADED │ ACTIONS │
├─────┼──────────────────────┼──────────────────┼──────────────────────┼──────────┼────────┼──────────┼─────────┤
│  ☐  │ INV-0003-02026.pdf   │ Lease LSE-...dc  │ Immeuble IMPALA /    │ Financial│ 113 KB │ Apr 5    │ ⊙ ↓ 🗑  │
│     │                      │                  │ Ndzie Claudia Maria  │ Docs     │        │          │         │
├─────┼──────────────────────┼──────────────────┼──────────────────────┼──────────┼────────┼──────────┼─────────┤
│  ☐  │ REC-0014-02026.pdf   │ Lease LSE-...dc  │ Immeuble IMPALA /    │ Financial│ 96 KB  │ Apr 5    │ ⊙ ↓ 🗑  │
│     │                      │                  │ Ndzie Claudia Maria  │ Docs     │        │          │         │
└─────┴──────────────────────┴──────────────────┴──────────────────────┴──────────┴────────┴──────────┴─────────┘
```

**Data source:**
- Documents are stored with `entity_type` and `entity_id` metadata
- API needs to enrich document listings with entity context (property name, person name)
- Option A: Backend JOIN in the document list query
- Option B: Frontend enrichment via separate API calls (slower)
- **Recommended**: Option A — add optional `include=entity_context` query param to `GET /documents`

### 2.3 Filtering & Grouping

**Filter bar:**

```
[Type: All ▼] [Entity: All ▼] [Property: All ▼] [Date Range: ___] [Search: ________]
```

- **Type filter**: Invoice, Receipt, Statement, Contract, Other
- **Entity filter**: Lease, Property, Owner, Renter
- **Property filter**: Dropdown of properties (from `/properties?page_size=100`)
- **Date range**: From/To date pickers
- **Search**: Text search on document name

**Grouping toggle:**
- Flat list (default)
- Group by Entity (accordion: each lease/property is a collapsible section)
- Group by Type (Invoices, Receipts, etc.)

### 2.4 Mobile Responsive

On mobile, the table collapses to a card layout:

```
┌────────────────────────────────┐
│ ☐ INV-0003-02026.pdf          │
│   Lease LSE-...dc              │
│   Immeuble IMPALA              │
│   113 KB · Apr 5, 2026         │
│                     [⊙] [↓] [🗑] │
└────────────────────────────────┘
```

---

## 3. API Changes

### 3.1 Bulk Delete Endpoint

```
DELETE /api/v1/files/bulk
Body: { "file_ids": ["uuid1", "uuid2", ...] }
Response: { "success": true, "data": { "deleted": 3, "failed": 0 } }
```

### 3.2 Document List with Entity Context

```
GET /api/v1/documents?include=entity_context&page=1&page_size=20
```

Response enriches each document with:
```json
{
  "items": [
    {
      "id": "...",
      "name": "INV-0003-02026.pdf",
      "entity_type": "lease",
      "entity_id": "...",
      "entity_context": {
        "lease_number": "LSE-20260404-d83468dc",
        "property_name": "Appartement 4 pièces (Immeuble IMPALA)",
        "person_name": "Ndzie Claudia Maria Aboudi",
        "person_type": "renter"
      }
    }
  ]
}
```

---

## 4. Component Structure

```
DocumentHubView.vue
├── DocumentHubToolbar.vue          (filters, search, bulk actions)
│   ├── BulkActionBar.vue           (appears when items selected)
│   └── FilterDropdowns.vue         (type, entity, property, date)
├── DocumentHubTable.vue            (desktop table with checkboxes)
│   └── DocumentHubRow.vue          (single row with entity context)
└── DocumentHubCards.vue            (mobile card layout)
```

---

## 5. Implementation Plan

| Phase | Scope | Effort |
|-------|-------|--------|
| **1** | Bulk selection + delete in existing hub | 4h |
| **2** | Entity context columns (backend enrichment) | 6h |
| **3** | Filter bar (type, entity, property, date) | 4h |
| **4** | Grouping toggle | 3h |
| **5** | Bulk delete API endpoint | 2h |
| **Total** | | **19h** |

---

## 6. Wireframes

### Desktop — Bulk Selection Active

```
╔══════════════════════════════════════════════════════════════════════════╗
║  Document Hub                                          [+ Upload]       ║
╠══════════════════════════════════════════════════════════════════════════╣
║  [Type ▼] [Entity ▼] [Property ▼] [Date ▼]  🔍 Search...              ║
╠══════════════════════════════════════════════════════════════════════════╣
║  ☑ 5 documents selected              [📥 Download All] [🗑 Delete (5)] ║
╠═════╤════════════════════╤═══════════════════╤═══════════╤══════╤═══════╣
║ ☑☐  │ NAME               │ ENTITY / CONTEXT  │ CATEGORY  │ SIZE │ DATE  ║
╠═════╪════════════════════╪═══════════════════╪═══════════╪══════╪═══════╣
║ ☑   │ INV-0003-02026.pdf │ LSE-...dc         │ Financial │113KB │Apr 5  ║
║     │                    │ Immeuble IMPALA   │           │      │       ║
║     │                    │ Ndzie Claudia M.  │           │      │       ║
╟─────┼────────────────────┼───────────────────┼───────────┼──────┼───────╢
║ ☑   │ REC-0014-02026.pdf │ LSE-...dc         │ Financial │ 96KB │Apr 5  ║
║     │                    │ Immeuble IMPALA   │           │      │       ║
║     │                    │ Ndzie Claudia M.  │           │      │       ║
╟─────┼────────────────────┼───────────────────┼───────────┼──────┼───────╢
║ ☐   │ REC-0013-02026.pdf │ LSE-...dc         │ Financial │ 95KB │Apr 5  ║
║     │                    │ Immeuble IMPALA   │           │      │       ║
║     │                    │ Ndzie Claudia M.  │           │      │       ║
╚═════╧════════════════════╧═══════════════════╧═══════════╧══════╧═══════╝
```

### Bulk Delete Confirmation

```
╔═══════════════════════════════════════════════╗
║                                               ║
║   Delete 5 documents?                         ║
║                                               ║
║   This action cannot be undone. The           ║
║   following documents will be permanently     ║
║   removed:                                    ║
║                                               ║
║   • INV-0003-02026.pdf                        ║
║   • REC-0014-02026.pdf                        ║
║   • REC-0013-02026.pdf                        ║
║   • REC-0012-02026.pdf                        ║
║   • REC-0011-02026.pdf                        ║
║                                               ║
║              [Annuler]  [Supprimer (5)]       ║
║                                               ║
╚═══════════════════════════════════════════════╝
```

---

## 7. Accessibility

- Checkbox column is keyboard navigable (Tab + Space)
- Bulk action bar announced by screen reader when selection changes
- Delete confirmation is a proper `role="alertdialog"` with focus trap
- Filter changes announced as live regions

---

## 8. i18n Keys

```json
{
  "documents": {
    "hub": {
      "title": "Centre de documents",
      "bulkActions": {
        "selected": "{count} document(s) sélectionné(s)",
        "downloadAll": "Tout télécharger",
        "deleteSelected": "Supprimer ({count})",
        "confirmBulkDelete": "Supprimer {count} documents ?",
        "confirmBulkDeleteMessage": "Cette action est irréversible. Les documents suivants seront définitivement supprimés :",
        "bulkDeleteSuccess": "{count} document(s) supprimé(s)",
        "bulkDeleteError": "Erreur lors de la suppression"
      },
      "filters": {
        "type": "Type",
        "entity": "Entité",
        "property": "Bien",
        "dateRange": "Période",
        "search": "Rechercher..."
      },
      "columns": {
        "select": "",
        "name": "Nom",
        "entity": "Entité",
        "context": "Bien / Personne",
        "category": "Catégorie",
        "size": "Taille",
        "uploaded": "Date d'envoi",
        "actions": "Actions"
      },
      "groupBy": {
        "none": "Liste",
        "entity": "Par entité",
        "type": "Par type"
      }
    }
  }
}
```
