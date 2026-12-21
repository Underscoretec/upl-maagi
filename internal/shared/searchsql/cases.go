package searchsql

// Cases is the shape of testdata/search_key_cases.json, the test cases shared by
// the database function, the Go tests and the frontend.
type Cases struct {
	Keys []struct {
		Input string `json:"input"`
		Key   string `json:"key"`
	} `json:"keys"`
	Matches []struct {
		Text  string `json:"text"`
		Query string `json:"query"`
		Match bool   `json:"match"`
	} `json:"matches"`
}
