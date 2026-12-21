package dto

import (
	"encoding/json"

	sharedDomain "maagi/internal/shared/domain"
)

// convertJSONToMap converts sharedDomain.JSONRaw to map[string]interface{}
func convertJSONToMap(jsonData sharedDomain.JSONRaw) map[string]interface{} {
	if len(jsonData) == 0 {
		return make(map[string]interface{})
	}
	var result map[string]interface{}
	if err := json.Unmarshal(jsonData, &result); err != nil {
		return make(map[string]interface{})
	}
	return result
}
