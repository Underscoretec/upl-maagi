package api_test

// Owner Document Upload & Retrieval E2E Tests
//
// Tests the owner document endpoints using the centralized Files + Documents modules:
//   POST /api/v1/owners/:id/documents  (multipart upload → files_management.files)
//   GET  /api/v1/owners/:id/documents  (union query across files + documents modules)
//
// The production bug was: documents were written to a non-existent owner.documents table
// instead of the centralized files_management.files / documents.documents tables.
//
// Run:
//   ./internal/testing/e2e/api/run.sh -run TestOwnerDocument

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"testing"
)

// ── helpers ──────────────────────────────────────────────────────────────────

// postMultipart sends an authenticated multipart POST.
func (c *testClient) postMultipart(t *testing.T, path string, body *bytes.Buffer, contentType string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest("POST", c.baseURL+path, body)
	if err != nil {
		t.Fatalf("create multipart POST request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", contentType)
	resp, err := c.http.Do(req)
	if err != nil {
		t.Fatalf("POST %s failed: %v", path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

// getFirstOwnerID returns the first owner's ID from the tenant.
func getFirstOwnerID(t *testing.T, c *testClient) string {
	t.Helper()
	status, body := c.get(t, "/owners?page_size=1")
	if status != http.StatusOK {
		t.Fatalf("failed to list owners: %d: %s", status, truncate(body, 300))
	}
	env := mustDecodeEnvelope(t, body)
	var data struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	mustDecodeData(t, env, &data)
	if len(data.Items) == 0 {
		return ""
	}
	return data.Items[0].ID
}

// buildMultipartUpload creates a multipart form body for document upload.
func buildMultipartUpload(documentType, title, fileName string, fileContent []byte) (*bytes.Buffer, string) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add document_type field
	_ = writer.WriteField("document_type", documentType)
	if title != "" {
		_ = writer.WriteField("title", title)
	}

	// Add file
	part, _ := writer.CreateFormFile("file", fileName)
	_, _ = part.Write(fileContent)

	writer.Close()
	return body, writer.FormDataContentType()
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: List documents (should return generated docs from documents module)
// ══════════════════════════════════════════════════════════════════════════════

func TestOwnerDocument_ListDocuments_ReturnsGeneratedDocs(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("no owners in test tenant")
	}

	status, body := c.get(t, "/owners/"+ownerID+"/documents")
	if status != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", status, truncate(body, 500))
	}

	env := mustDecodeEnvelope(t, body)
	var data struct {
		Documents []struct {
			ID           string `json:"id"`
			DocumentType string `json:"document_type"`
			Title        string `json:"title"`
			Source       string `json:"source"`
		} `json:"documents"`
		Total int `json:"total"`
	}
	mustDecodeData(t, env, &data)

	t.Logf("owner %s has %d documents", ownerID, data.Total)
	for i, doc := range data.Documents {
		if i >= 5 {
			t.Logf("  ... and %d more", len(data.Documents)-5)
			break
		}
		t.Logf("  [%s] %s — %s (%s)", doc.Source, doc.DocumentType, doc.Title, doc.ID)
	}

	// The endpoint should return without error even if no documents exist
	if data.Documents == nil {
		t.Error("documents array should never be nil (should be empty array)")
	}
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: Upload document (multipart) → should store in files module
// ══════════════════════════════════════════════════════════════════════════════

func TestOwnerDocument_Upload_IdentityCard(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("no owners in test tenant")
	}

	body, contentType := buildMultipartUpload(
		"identity_card",
		"National ID Card",
		"id_card.pdf",
		[]byte("%PDF-1.4 fake identity card content"),
	)

	status, respBody := c.postMultipart(t, "/owners/"+ownerID+"/documents", body, contentType)
	if status != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", status, truncate(respBody, 500))
	}

	env := mustDecodeEnvelope(t, respBody)
	var data struct {
		ID           string `json:"id"`
		FileName     string `json:"file_name"`
		DocumentType string `json:"document_type"`
		Title        string `json:"title"`
		OwnerID      string `json:"owner_id"`
	}
	mustDecodeData(t, env, &data)

	if data.ID == "" {
		t.Error("expected non-empty document ID")
	}
	if data.FileName != "id_card.pdf" {
		t.Errorf("expected file_name=id_card.pdf, got %q", data.FileName)
	}
	if data.DocumentType != "identity_card" {
		t.Errorf("expected document_type=identity_card, got %q", data.DocumentType)
	}
	if data.OwnerID != ownerID {
		t.Errorf("expected owner_id=%s, got %q", ownerID, data.OwnerID)
	}

	t.Logf("uploaded document id=%s file=%s", data.ID, data.FileName)
}

func TestOwnerDocument_Upload_TitleDeed(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("no owners in test tenant")
	}

	body, contentType := buildMultipartUpload(
		"title_deed",
		"Property Title Deed",
		"title_deed_lot42.pdf",
		[]byte("%PDF-1.4 fake title deed"),
	)

	status, respBody := c.postMultipart(t, "/owners/"+ownerID+"/documents", body, contentType)
	if status != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", status, truncate(respBody, 500))
	}

	env := mustDecodeEnvelope(t, respBody)
	if dataField(t, env, "document_type") != "title_deed" {
		t.Errorf("expected document_type=title_deed")
	}
}

func TestOwnerDocument_Upload_TaxCertificate(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("no owners in test tenant")
	}

	body, contentType := buildMultipartUpload(
		"tax_certificate",
		"2025 Tax Certificate",
		"tax_cert_2025.pdf",
		[]byte("%PDF-1.4 fake tax certificate"),
	)

	status, respBody := c.postMultipart(t, "/owners/"+ownerID+"/documents", body, contentType)
	if status != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", status, truncate(respBody, 500))
	}
}

func TestOwnerDocument_Upload_BankStatement(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("no owners in test tenant")
	}

	body, contentType := buildMultipartUpload(
		"bank_statement",
		"Bank Statement Q1 2026",
		"bank_statement_q1.pdf",
		[]byte("%PDF-1.4 fake bank statement"),
	)

	status, _ := c.postMultipart(t, "/owners/"+ownerID+"/documents", body, contentType)
	if status != http.StatusCreated {
		t.Fatalf("expected 201, got %d", status)
	}
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: Upload then verify it appears in list
// ══════════════════════════════════════════════════════════════════════════════

func TestOwnerDocument_UploadThenList(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("no owners in test tenant")
	}

	// Get initial count
	status, body := c.get(t, "/owners/"+ownerID+"/documents")
	if status != http.StatusOK {
		t.Fatalf("initial list failed: %d", status)
	}
	var initialData struct {
		Total int `json:"total"`
	}
	mustDecodeData(t, mustDecodeEnvelope(t, body), &initialData)
	initialCount := initialData.Total

	// Upload a new document
	uniqueName := fmt.Sprintf("test_upload_%s.pdf", e2eRef("upload-list"))
	uploadBody, contentType := buildMultipartUpload(
		"other",
		"E2E Test Document",
		uniqueName,
		[]byte("%PDF-1.4 e2e test content"),
	)
	status, _ = c.postMultipart(t, "/owners/"+ownerID+"/documents", uploadBody, contentType)
	if status != http.StatusCreated {
		t.Fatalf("upload failed: %d", status)
	}

	// List again — count should increase
	status, body = c.get(t, "/owners/"+ownerID+"/documents")
	if status != http.StatusOK {
		t.Fatalf("second list failed: %d", status)
	}
	var afterData struct {
		Documents []struct {
			Title  string `json:"title"`
			Source string `json:"source"`
		} `json:"documents"`
		Total int `json:"total"`
	}
	mustDecodeData(t, mustDecodeEnvelope(t, body), &afterData)

	if afterData.Total <= initialCount {
		t.Errorf("expected total to increase after upload: before=%d, after=%d", initialCount, afterData.Total)
	}

	// Check the uploaded doc appears with source="upload"
	found := false
	for _, doc := range afterData.Documents {
		if doc.Title == "E2E Test Document" && doc.Source == "upload" {
			found = true
			break
		}
	}
	if !found {
		t.Error("uploaded document not found in list with source='upload'")
	}

	t.Logf("before=%d, after=%d", initialCount, afterData.Total)
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: Filter by document_type
// ══════════════════════════════════════════════════════════════════════════════

func TestOwnerDocument_FilterByType(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("no owners in test tenant")
	}

	// Upload a passport document first
	body, contentType := buildMultipartUpload("passport", "Passport", "passport.pdf", []byte("%PDF"))
	status, _ := c.postMultipart(t, "/owners/"+ownerID+"/documents", body, contentType)
	if status != http.StatusCreated {
		t.Fatalf("upload failed: %d", status)
	}

	// List filtered by passport type
	status, respBody := c.get(t, "/owners/"+ownerID+"/documents?document_type=passport")
	if status != http.StatusOK {
		t.Fatalf("filtered list failed: %d", status)
	}

	var data struct {
		Documents []struct {
			DocumentType string `json:"document_type"`
		} `json:"documents"`
	}
	mustDecodeData(t, mustDecodeEnvelope(t, respBody), &data)

	for _, doc := range data.Documents {
		if doc.DocumentType != "passport" {
			t.Errorf("filter returned wrong type: %q (expected passport)", doc.DocumentType)
		}
	}

	t.Logf("filtered results: %d documents of type 'passport'", len(data.Documents))
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: Validation — upload without required fields
// ══════════════════════════════════════════════════════════════════════════════

func TestOwnerDocument_Upload_MissingDocumentType(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("no owners in test tenant")
	}

	// Build multipart without document_type
	buf := &bytes.Buffer{}
	writer := multipart.NewWriter(buf)
	part, _ := writer.CreateFormFile("file", "test.pdf")
	_, _ = part.Write([]byte("%PDF"))
	writer.Close()

	status, body := c.postMultipart(t, "/owners/"+ownerID+"/documents", buf, writer.FormDataContentType())
	if status != http.StatusBadRequest {
		t.Errorf("expected 400 for missing document_type, got %d: %s", status, truncate(body, 300))
	}
}

func TestOwnerDocument_Upload_MissingFile(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("no owners in test tenant")
	}

	// Build multipart with document_type but no file
	buf := &bytes.Buffer{}
	writer := multipart.NewWriter(buf)
	_ = writer.WriteField("document_type", "identity_card")
	writer.Close()

	status, body := c.postMultipart(t, "/owners/"+ownerID+"/documents", buf, writer.FormDataContentType())
	if status != http.StatusBadRequest {
		t.Errorf("expected 400 for missing file, got %d: %s", status, truncate(body, 300))
	}
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: All valid document types
// ══════════════════════════════════════════════════════════════════════════════

func TestOwnerDocument_AllDocumentTypes(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("no owners in test tenant")
	}

	types := []string{
		"identity_card", "passport", "title_deed", "land_certificate",
		"tax_document", "contract", "invoice", "receipt",
		"bank_statement", "proof_of_address", "other",
	}

	for _, docType := range types {
		t.Run(docType, func(t *testing.T) {
			body, contentType := buildMultipartUpload(
				docType,
				fmt.Sprintf("Test %s", docType),
				fmt.Sprintf("test_%s.pdf", docType),
				[]byte("%PDF-1.4 test"),
			)

			status, respBody := c.postMultipart(t, "/owners/"+ownerID+"/documents", body, contentType)
			if status != http.StatusCreated {
				t.Fatalf("upload %s failed: %d: %s", docType, status, truncate(respBody, 300))
			}

			env := mustDecodeEnvelope(t, respBody)
			got := dataField(t, env, "document_type")
			if got != docType {
				t.Errorf("expected document_type=%s, got %q", docType, got)
			}
		})
	}
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: Invalid owner ID
// ══════════════════════════════════════════════════════════════════════════════

func TestOwnerDocument_InvalidOwnerID(t *testing.T) {
	c := sharedClient

	status, _ := c.get(t, "/owners/not-a-uuid/documents")
	if status != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid owner ID, got %d", status)
	}
}

// ══════════════════════════════════════════════════════════════════════════════
// Helpers
// ══════════════════════════════════════════════════════════════════════════════

func init() {
	// Ensure json is imported (used by mustDecodeEnvelope via envelope parsing)
	_ = json.Marshal
}
