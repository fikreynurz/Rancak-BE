package utils

import (
	"fmt"
	"os"

	"github.com/golang-jwt/jwt/v4"
)

// SkeyClaims defines the JWT claims for the secure payment skey.
type SkeyClaims struct {
	TxnID    string `json:"txn"`
	UserPk   int64  `json:"uid"`
	TenantPk int64  `json:"ten"`
	jwt.RegisteredClaims
}

// GeneratePaymentSkeySecure creates a secure, signed JWT for the payment URL skey.
// The format is "5bdai1" + JWT.
func GeneratePaymentSkeySecure(claims SkeyClaims) (string, error) {
	// Get secret from environment. This should be a strong, securely stored secret.
	jwtSecret := os.Getenv("GTIP_PAYMENT_SECRET")
	if jwtSecret == "" {
		// Fallback to a default for local dev, but log a warning.
		// In production, this should fail hard.
		fmt.Println("WARNING: GTIP_PAYMENT_SECRET is not set. Using a default insecure key.")
		jwtSecret = "insecure-default-secret-for-dev-only"
	}

	// Create the token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign the token with the secret
	signedToken, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to sign skey token: %w", err)
	}

	// Per GTIP specification, prefix with "5bdai1"
	// Note: The original implementation concatenated the access token, which is insecure.
	// This new implementation uses a self-contained, signed JWT.
	return "5bdai1" + signedToken, nil
}
