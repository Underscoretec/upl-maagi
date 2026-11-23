# Import Samples

Sample fixtures for the Bulk Import Center, useful for manual QA and demos.

## `test-import.zip`

A minimal ZIP archive that exercises the **Documents (ZIP)** import flow on
`/bulk-import`. Drop it on the violet "Documents (ZIP)" card.

### Contents

```
test-import.zip
├── manifest.csv
└── documents/
    ├── invoice_001.pdf
    ├── contract_002.pdf
    └── photo_003.jpg
```

### Manifest entries

| File | Entity type | Entity ID |
|---|---|---|
| `documents/invoice_001.pdf` | property | `a30baa3a-4664-416f-b3d0-cba13d28d90a` (First PROPERTY) |
| `documents/contract_002.pdf` | lease | `550e8400-e29b-41d4-a716-446655440500` (LEASE-2024-001) |
| `documents/photo_003.jpg` | owner | `11111111-2222-3333-4444-555555555555` (Amadou Test Owner) |

These UUIDs are from the local dev seed (`maagi-postgres-dev`). If you wipe
the DB and re-seed with different IDs, regenerate the manifest with the
real UUIDs and rebuild the ZIP — see `documents-zip-source/` for the loose
files.

### Rebuilding the ZIP

After editing `manifest.csv` or swapping in real PDFs:

```bash
cd examples/import-samples/documents-zip-source
zip -r ../test-import.zip manifest.csv documents/
```
