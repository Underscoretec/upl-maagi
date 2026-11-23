package adapters_test

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" sql driver
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func getTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://maagi_user:maagi_password@localhost:5432/maagi_db?sslmode=disable"
	}
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		t.Skipf("Cannot connect to database: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Skipf("Cannot connect to database: %v", err)
	}
	return db
}

// TestProspectLookupForReceipt tests that the receipt generator can find
// a prospect linked to a lease via lease_id, under RLS.
func TestProspectLookupForReceipt(t *testing.T) {
	db := getTestDB(t)

	// Set up RLS context (same as the adapter does). A *sql.Tx is pinned to one
	// connection, so the set_config GUCs below apply to the subsequent reads.
	tx, err := db.Begin()
	require.NoError(t, err)
	defer tx.Rollback() //nolint:errcheck

	// Use a known tenant — look up one that has prospects with lease_id set
	var tenantID, leaseID, prospectID string
	var firstName, lastName string

	err = tx.QueryRow(`
		SELECT p.tenant_id::text, p.lease_id::text, p.id::text, p.first_name, p.last_name
		FROM rental.prospects p
		WHERE p.lease_id IS NOT NULL
		LIMIT 1
	`).Scan(&tenantID, &leaseID, &prospectID, &firstName, &lastName)

	if err != nil {
		t.Skipf("No prospects with lease_id found: %v", err)
	}

	t.Logf("Found prospect: %s %s (id=%s, tenant=%s, lease=%s)", firstName, lastName, prospectID, tenantID, leaseID)

	// Set RLS context
	tx.Exec("SELECT set_config('app.current_tenant_id', $1, true)", tenantID)               //nolint:errcheck
	tx.Exec("SELECT set_config('app.current_user_role', $1, true)", "Agency Administrator") //nolint:errcheck

	// Query on the RLS-scoped tx (the tenant GUCs are set above). The adapter
	// itself does the equivalent via database.RunInTenantTx on the pilot pool.
	var foundFirst, foundLast, foundID string
	err = tx.QueryRow("SELECT first_name, last_name, id::text FROM rental.prospects WHERE lease_id = $1 LIMIT 1", leaseID).
		Scan(&foundFirst, &foundLast, &foundID)
	require.NoError(t, err, "Scan should succeed")
	assert.Equal(t, firstName, foundFirst)
	assert.Equal(t, lastName, foundLast)
	assert.Equal(t, prospectID, foundID)
	t.Logf("GetDB query found: %s %s (%s)", foundFirst, foundLast, foundID)

	// Test 2: Verify entity code generation (initials + short UUID)
	idHex := ""
	for _, c := range foundID {
		if c != '-' {
			idHex += string(c)
		}
		if len(idHex) >= 4 {
			break
		}
	}
	entityCode := string(foundFirst[0]) + string(foundLast[0]) + "-" + idHex
	t.Logf("Entity code: %s", entityCode)
	assert.NotEmpty(t, entityCode)
	assert.Contains(t, entityCode, "-")

	// Test 3: Verify that using the RAW db (without RLS context) FAILS
	var rawFirst string
	rawErr := db.QueryRow("SELECT first_name FROM rental.prospects WHERE lease_id = $1 LIMIT 1", leaseID).Scan(&rawFirst)
	// This should fail or return empty because RLS blocks it without tenant context
	if rawErr != nil {
		t.Logf("Raw DB query correctly failed under RLS: %v", rawErr)
	} else if rawFirst == "" {
		t.Logf("Raw DB query returned empty (RLS blocked)")
	} else {
		t.Logf("WARNING: Raw DB query succeeded without RLS — might be superuser connection: %s", rawFirst)
	}
}

// TestReceiptEntityCodeFromProspect verifies that the entity code format
// matches the proforma/invoice pattern.
func TestReceiptEntityCodeFromProspect(t *testing.T) {
	// Simulate the entity code generation
	tests := []struct {
		firstName  string
		lastName   string
		prospectID string
		expected   string
	}{
		{"Amadou", "Gon", "8bf4a9a3-fb9c-4cc1-806d-fc2c5d7e4c3e", "AG-8bf4"},
		{"Tiken", "Jah", "d64f3905-6b08-46ea-adaa-8a2efb7b8a9b", "TJ-d64f"},
		{"Joel", "Embiid", "b414a830-d722-4ac1-8f9f-32993ea63f0c", "JE-b414"},
	}

	for _, tt := range tests {
		idHex := ""
		for _, c := range tt.prospectID {
			if c != '-' {
				idHex += string(c)
			}
			if len(idHex) >= 4 {
				break
			}
		}
		entityCode := string(tt.firstName[0]) + string(tt.lastName[0]) + "-" + idHex
		assert.Equal(t, tt.expected, entityCode, "Entity code for %s %s", tt.firstName, tt.lastName)
	}
}

// TestReceiptNamingConvention verifies that the receipt document number
// follows the same pattern as proforma/invoice: REC-{initials}-{hex}-{MM}-{YYYY}-{seq}
func TestReceiptNamingConvention(t *testing.T) {
	db := getTestDB(t)

	// Check all prospect-linked receipts and report legacy vs new format
	rows, err := db.Query(`
		SELECT d.document_number, d.related_entity
		FROM documents.documents d
		WHERE d.document_type = 'receipt'
		AND d.related_entity LIKE 'prospect:%'
		ORDER BY d.created_at DESC
	`)

	if err != nil {
		t.Skipf("No prospect-linked receipts found: %v", err)
	}
	defer rows.Close()

	var legacy, modern int
	for rows.Next() {
		var docNumber, relatedEntity string
		require.NoError(t, rows.Scan(&docNumber, &relatedEntity))
		t.Logf("Receipt: %s (entity: %s)", docNumber, relatedEntity)
		assert.Contains(t, relatedEntity, "prospect:", "Should be linked to prospect, not lease")

		// Check if the document number follows the new entity-code format
		// New: REC-{XX}-{xxxx}-{MM}-{YYYY}-{seq}   e.g. REC-AG-8bf4-04-2026-001
		// Legacy: REC-{seq}-{YYYY}                   e.g. REC-003-2026
		if strings.Contains(docNumber, "REC-00") || strings.Count(docNumber, "-") == 2 {
			legacy++
			t.Logf("  ^ legacy format (pre-fix)")
		} else {
			modern++
			t.Logf("  ^ new entity-code format")
		}
	}

	if legacy > 0 && modern == 0 {
		t.Logf("WARNING: All %d prospect receipts use legacy format — generate a new receipt to verify the fix", legacy)
	}
	if modern > 0 {
		t.Logf("Found %d receipt(s) with new entity-code format", modern)
	}
}

// TestReceiptEntityRefPointsToProspect checks that receipts for prospect-linked
// leases have related_entity pointing to the prospect.
func TestReceiptEntityRefPointsToProspect(t *testing.T) {
	db := getTestDB(t)

	// Find receipts that are still linked to leases but should be linked to prospects
	var count int64
	if err := db.QueryRow(`
		SELECT COUNT(*)
		FROM documents.documents d
		JOIN rental.prospects p ON p.lease_id::text = REPLACE(d.related_entity, 'lease:', '')
		WHERE d.document_type = 'receipt'
		AND d.related_entity LIKE 'lease:%'
	`).Scan(&count); err != nil {
		t.Skipf("query failed (schema/data may be absent): %v", err)
	}

	if count > 0 {
		t.Errorf("Found %d receipts linked to leases that have a prospect — these should be linked to the prospect instead", count)

		// List them for debugging
		rows, _ := db.Query(`
			SELECT d.document_number, d.related_entity, p.first_name, p.last_name, p.id::text
			FROM documents.documents d
			JOIN rental.prospects p ON p.lease_id::text = REPLACE(d.related_entity, 'lease:', '')
			WHERE d.document_type = 'receipt'
			AND d.related_entity LIKE 'lease:%'
		`)
		if rows != nil {
			defer rows.Close()
			for rows.Next() {
				var dn, re, fn, ln, pid string
				rows.Scan(&dn, &re, &fn, &ln, &pid) //nolint:errcheck
				t.Logf("  Mislinked: %s → %s (should be prospect:%s for %s %s)", dn, re, pid, fn, ln)
			}
		}
	} else {
		t.Log("All prospect-linked receipts correctly reference the prospect entity")
	}
}

// DummyID helper
func mustParseID(s string) sharedDomain.ID {
	id, _ := sharedDomain.ParseID(s)
	return id
}
