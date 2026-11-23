# Documents API – Template Fields Metadata Guide

This guide explains how the frontend can consume the template “fields” metadata returned by the Documents API to build dynamic forms for creating document data.

## Overview

The following template endpoints now include a `fields` array describing data requirements inferred from the Handlebars HTML template:

- `GET /api/v1/templates/:id`
- `GET /api/v1/templates/:id/versions/:versionId`
- `GET /api/v1/templates/default/:documentType`

Each element in `fields` corresponds to a top-level data key (under `data`) used by the template. Arrays and objects include nested property hints to guide UI generation.

## Field Schema

Each `FieldMetadata` object has:

- `name`: Top-level data key (e.g., `Client`, `Items`, `TotalAmount`).
- `type`: One of `string`, `number`, `array`, `object` (best-effort inference).
- `group`: Always `data` (indicating the business data group).
- `label`: Human-friendly label derived from `name` (e.g., `Total Amount`).
- `props` (object only): First-level property names referenced in the template (e.g., `Client` → `["Name","Email","Address"]`).
- `itemProps` (array only): Item property names referenced inside `#each data.<Array>` blocks (e.g., `Items` → `["Description","Quantity","UnitPrice","Total"]`).

Note: `props` lists only the first nested segment (e.g., `Client.Address.Street` yields `Client.props` including `Address`). This keeps the schema compact while signaling object grouping.

## Example Response

```json
{
  "template": {
    "id": "...",
    "name": "Invoice Template",
    "document_type": "invoice",
    "html_template": "...",
    "css_content": "..."
  },
  "fields": [
    {
      "name": "Client",
      "type": "object",
      "group": "data",
      "label": "Client",
      "props": ["Name", "Email", "Address"]
    },
    {
      "name": "Items",
      "type": "array",
      "group": "data",
      "label": "Items",
      "itemProps": ["Description", "Quantity", "UnitPrice", "Total"]
    },
    {
      "name": "TotalAmount",
      "type": "number",
      "group": "data",
      "label": "Total Amount"
    }
  ]
}
```

## UI Rendering Guidelines

- `type = object`:
  - Render a grouped section titled by `label`.
  - For each `props` entry, create an input bound to `data[objectName][prop]`.
  - If an object has no `props`, render a single JSON editor or defer to domain defaults.

- `type = array`:
  - Render a repeater section titled by `label`.
  - Each row includes inputs for `itemProps`, bound to `data[arrayName][i][prop]`.
  - Provide add/remove row controls; initialize with one empty row.

- `type = number` or `string`:
  - Render a single input bound to `data[name]`. Use `number` input where appropriate.

### Basic Field Type Mapping

- `number` is inferred by name heuristics (e.g., `TotalAmount`, `Quantity`).
- `array` is inferred when the template uses `#each data.<Array>`.
- `object` is inferred when the template references `data.<Object>.<prop>`.

## Suggested Frontend Types

```ts
export type FieldMetadata = {
  name: string;
  type: 'string' | 'number' | 'array' | 'object';
  group: 'data';
  label: string;
  props?: string[];      // for object
  itemProps?: string[];  // for array
};

export type TemplateWithFields = {
  template: {
    id: string;
    name: string;
    document_type: string;
    html_template: string;
    css_content?: string;
  };
  fields: FieldMetadata[];
};
```

## Rendering Hook Sketch

```ts
import { useMemo } from 'react';

export function useFormSchema(fields: FieldMetadata[]) {
  return useMemo(() => {
    const groups: { [key: string]: any } = {};
    for (const f of fields) {
      if (f.type === 'object') {
        groups[f.name] = {
          type: 'group',
          label: f.label,
          props: f.props ?? [],
        };
      } else if (f.type === 'array') {
        groups[f.name] = {
          type: 'repeater',
          label: f.label,
          itemProps: f.itemProps ?? [],
        };
      } else {
        groups[f.name] = {
          type: f.type,
          label: f.label,
        };
      }
    }
    return groups;
  }, [fields]);
}
```

## Data Shape Expectations

The frontend should POST data in the following structure to preview or generate documents:

```json
{
  "data": {
    "Client": { "Name": "...", "Email": "...", "Address": { /* ... */ } },
    "Items": [
      { "Description": "...", "Quantity": 2, "UnitPrice": 10, "Total": 20 }
    ],
    "TotalAmount": 20
  },
  "branding": { /* optional branding */ },
  "language": "en"
}
```

Endpoints that accept this shape:

- `POST /api/v1/templates/:id/preview`
  - Body: `{ data, language? }` – returns HTML preview.

## Notes & Limitations

- Metadata extraction is heuristic; it reflects what the template references. It does not enforce validation rules or full nested depth beyond first level.
- If your template uses helpers or computed fields, those may not appear in `props`/`itemProps` unless referenced via `data.*` or `this.*`.
- For deeper nesting needs, extend templates in small steps and rely on `props` presence to guide UI grouping.

## Contact

For questions about fields metadata, see `internal/modules/documents/interfaces/http/template_handler.go` and `internal/modules/documents/infrastructure/rendering/*`, or ping the backend team.
