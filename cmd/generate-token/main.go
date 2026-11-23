package main

import (
	"fmt"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims represents the JWT claims structure expected by your application
type Claims struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func main() {
	// JWT Secret from your .env file
	jwtSecret := "your-super-secret-jwt-key-change-in-production"

	// Test user data
	userID := "550e8400-e29b-41d4-a716-446655440300"
	tenantID := "550e8400-e29b-41d4-a716-446655440001"
	email := "test@example.com"
	role := "agency_admin"

	// Create claims
	claims := Claims{
		UserID:   userID,
		TenantID: tenantID,
		Email:    email,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // 24 hours
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "maagi-test",
			Subject:   userID,
		},
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign token with secret
	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		log.Fatal("Error creating token:", err)
	}

	fmt.Println("=== MAAGI Test JWT Token ===")
	fmt.Println("Token:")
	fmt.Println(tokenString)
	fmt.Println("")
	fmt.Println("=== Token Claims ===")
	fmt.Printf("User ID: %s\n", userID)
	fmt.Printf("Tenant ID: %s\n", tenantID)
	fmt.Printf("Email: %s\n", email)
	fmt.Printf("Role: %s\n", role)
	fmt.Printf("Expires: %s\n", time.Now().Add(24*time.Hour).Format("2006-01-02 15:04:05"))
	fmt.Println("")
	fmt.Println("=== Usage Example ===")
	fmt.Printf(`curl -X POST "http://localhost:8080/api/v1/search/properties" \
  -H "Authorization: Bearer %s" \
  -H "Content-Type: application/json" \
  -d '{
    "city": "Dakar",
    "property_types": ["apartment"],
    "min_bedrooms": 2,
    "limit": 10
  }'
`, tokenString)
	fmt.Println("")
	fmt.Println("=== Search Owners Example ===")
	fmt.Printf(`curl -X POST "http://localhost:8080/api/v1/search/owners" \
  -H "Authorization: Bearer %s" \
  -H "Content-Type: application/json" \
  -d '{
    "min_properties_owned": 5,
    "has_active_listings": true,
    "limit": 10
  }'
`, tokenString)
	fmt.Println("")
	fmt.Println("=== Search Renters Example ===")
	fmt.Printf(`curl -X POST "http://localhost:8080/api/v1/search/renters" \
  -H "Authorization: Bearer %s" \
  -H "Content-Type: application/json" \
  -d '{
    "min_credit_score": 650,
    "has_active_lease": false,
    "limit": 10
  }'
`, tokenString)
}
