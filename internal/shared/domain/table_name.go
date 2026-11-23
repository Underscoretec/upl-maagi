package domain

import "os"

// GetTableName returns a table name, handling schema qualification based on environment
// This function helps avoid GORM parameter binding issues during migrations
func GetTableName(schemaQualified, unqualified string) string {
	// During GORM migrations, use unqualified names to avoid parameter binding issues
	if os.Getenv("GORM_UNQUALIFIED_TABLES") == "true" {
		return unqualified
	}
	// Normal operation uses schema-qualified names
	return schemaQualified
}