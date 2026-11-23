package gateways

// pispi_contract.go — every fact about the PI-SPI API Business that the real
// adapter relies on, in one place. They come from the BCEAO developer portal
// guides and third-party integration guides (PI-SPI proposal §2), NOT from a
// confirmed API reference: no participant has given us one and the sandbox is
// not open yet. When the sandbox confirms or contradicts an item, change it here
// and in the matching fake-server test (pispi_gateway_test.go), then update the
// proposal's open questions (§13).

const (
	// pispiRequestsPath is the request-to-pay resource: POST to create,
	// GET <path>/<txId> to read back.
	pispiRequestsPath = "/demandes-paiements"
	// pispiWebhooksPath lists (GET) and registers (POST) webhooks.
	pispiWebhooksPath = "/webhooks"

	// pispiAPIKeyHeader carries the participant-issued API key on every call.
	pispiAPIKeyHeader = "x-api-key"

	// pispiCategoryRent is the request category sent with a request to pay. The
	// guides document "500" (in-person); the right category for rent collection
	// is an open question (§13.2).
	pispiCategoryRent = "500"

	// pispiDuplicateReason is the reason code PI-SPI returns when a txId was
	// already received; HTTP 409 is treated the same way.
	pispiDuplicateReason = "DU03"

	// pispiMotifMaxLen caps the reason shown to the payer (not documented; a
	// conservative limit until confirmed).
	pispiMotifMaxLen = 140
)

// pispiScopes are the OAuth2 scopes the adapter asks for. Asking for a scope the
// client was not granted fails the whole token request, so this is exactly what
// request to pay and the connection test need.
var pispiScopes = []string{
	"piz/demande_paiement.write",
	"piz/demande_paiement.read",
}

// pispiRequestBody is the POST /demandes-paiements payload.
type pispiRequestBody struct {
	TxID         string `json:"txId"`
	Categorie    string `json:"categorie"`
	PayeurAlias  string `json:"payeurAlias"`
	PayeAlias    string `json:"payeAlias"`
	Montant      int64  `json:"montant"`
	Motif        string `json:"motif"`
	Confirmation bool   `json:"confirmation"`
}

// pispiRequestRead is the part of a request-to-pay resource the adapter reads.
type pispiRequestRead struct {
	TxID         string `json:"txId"`
	EndToEndID   string `json:"end2endId"`
	Statut       string `json:"statut"`
	StatutRaison string `json:"statutRaison"`
}

// pispiProblem is an RFC 7807 error body. Reason codes such as DU03 may arrive
// in "code" or "statutRaison"; both are read.
type pispiProblem struct {
	Type         string `json:"type"`
	Title        string `json:"title"`
	Status       int    `json:"status"`
	Detail       string `json:"detail"`
	Code         string `json:"code"`
	StatutRaison string `json:"statutRaison"`
}
