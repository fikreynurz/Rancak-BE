package utils

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// GenerateItemCode generates a unique item code with various formats
// Format options:
// - "auto": ITM-YYYYMMDD-XXX (default/legacy)
// - "prefix": uses custom prefix + timestamp + random (legacy)
// - "simple": 8-character alphanumeric code
// For new format ITEM-$abbrCompany-XXXX, use GenerateItemCodeFromName or GenerateItemCodeWithCompany
func GenerateItemCode(format string, prefix ...string) string {
	switch strings.ToLower(format) {
	case "simple":
		return generateSimpleItemCode()
	case "prefix":
		if len(prefix) > 0 {
			return generatePrefixItemCode(prefix[0])
		}
		return generatePrefixItemCode("ITM")
	case "auto", "":
		return generateAutoItemCode()
	default:
		return generateAutoItemCode()
	}
}

// generateAutoItemCode creates item code with format: ITM-YYYYMMDD-XXX
func generateAutoItemCode() string {
	now := time.Now()
	datePart := now.Format("20060102") // YYYYMMDD

	// Generate random 3-digit number
	randomNum, _ := rand.Int(rand.Reader, big.NewInt(999))
	serialPart := fmt.Sprintf("%03d", randomNum.Int64()+1)

	return fmt.Sprintf("ITM-%s-%s", datePart, serialPart)
}

// generatePrefixItemCode creates item code with custom prefix
func generatePrefixItemCode(prefix string) string {
	now := time.Now()
	datePart := now.Format("060102") // YYMMDD (shorter format)

	// Generate random 4-character alphanumeric
	randomPart := generateRandomAlphanumeric(4)

	return fmt.Sprintf("%s-%s-%s", strings.ToUpper(prefix), datePart, randomPart)
}

// generateSimpleItemCode creates a simple 8-character alphanumeric code
func generateSimpleItemCode() string {
	return generateRandomAlphanumeric(8)
}

// generateRandomAlphanumeric creates random alphanumeric string
func generateRandomAlphanumeric(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)

	for i := range result {
		num, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		result[i] = charset[num.Int64()]
	}

	return string(result)
}

// GenerateItemCodeFromName generates item code with format ITEM-$abbrCompany-XXXX
// The companyAbbr parameter is required and must be obtained from the ERPNext Company data
// via the API endpoint: GET {{ERPNextUrl}}/api/resource/Company/:companyName
func GenerateItemCodeFromName(itemName string, companyAbbr string) string {
	if companyAbbr == "" {
		panic("Company abbreviation is required for item code generation")
	}

	// Generate 4-digit random number
	randomNum, _ := rand.Int(rand.Reader, big.NewInt(9999))
	serialPart := fmt.Sprintf("%04d", randomNum.Int64()+1)

	// Log for debugging
	fmt.Printf("DEBUG: GenerateItemCodeFromName called with itemName=%s, companyAbbr=%s\n", itemName, companyAbbr)

	result := fmt.Sprintf("ITEM-%s-%s", strings.ToUpper(companyAbbr), serialPart)
	fmt.Printf("DEBUG: Generated item code: %s\n", result)
	return result
}

// GenerateItemCodeWithCompany generates item code with company abbreviation using format ITEM-$abbrCompany-XXXX
// The companyAbbr parameter is required and must be obtained from the ERPNext Company data
// via the API endpoint: GET {{ERPNextUrl}}/api/resource/Company/:companyName
func GenerateItemCodeWithCompany(companyAbbr string) string {
	if companyAbbr == "" {
		panic("Company abbreviation is required for item code generation")
	}

	fmt.Printf("DEBUG: GenerateItemCodeWithCompany called with companyAbbr=%s\n", companyAbbr)
	result := GenerateItemCodeFromName("", companyAbbr)
	fmt.Printf("DEBUG: Generated item code: %s\n", result)
	return result
} // GenerateItemCodeFromNameLegacy generates item code based on item name (legacy format)
func GenerateItemCodeFromNameLegacy(itemName string) string {
	if itemName == "" {
		return GenerateItemCode("auto")
	}

	// Take first 3 characters of each word, max 3 words
	words := strings.Fields(strings.ToUpper(itemName))
	var prefix strings.Builder

	maxWords := 3
	if len(words) < maxWords {
		maxWords = len(words)
	}

	for i := 0; i < maxWords; i++ {
		word := words[i]
		if len(word) >= 3 {
			prefix.WriteString(word[:3])
		} else {
			prefix.WriteString(word)
		}
	}

	// If prefix is too short, pad with item name initials
	prefixStr := prefix.String()
	if len(prefixStr) < 3 {
		for _, word := range words {
			if len(word) > 0 {
				prefixStr += string(word[0])
			}
			if len(prefixStr) >= 3 {
				break
			}
		}
	}

	// Limit prefix to 6 characters max
	if len(prefixStr) > 6 {
		prefixStr = prefixStr[:6]
	}

	// Add timestamp and random number
	now := time.Now()
	timePart := now.Format("0102") // MMDD
	randomNum, _ := rand.Int(rand.Reader, big.NewInt(99))

	return fmt.Sprintf("%s-%s-%02d", prefixStr, timePart, randomNum.Int64()+1)
}

// ValidateItemCodeFormat validates if item code follows expected format
func ValidateItemCodeFormat(itemCode string) bool {
	if itemCode == "" {
		return false
	}

	// Allow various formats:
	// - ITEM-COMPANYABBR-XXXX (new format)
	// - ITM-YYYYMMDD-XXX (legacy format)
	// - PREFIX-YYMMDD-XXXX (legacy format)
	// - 8 character alphanumeric (simple format)

	// Simple alphanumeric (8 chars)
	if len(itemCode) == 8 {
		for _, char := range itemCode {
			if !isAlphanumeric(char) {
				return false
			}
		}
		return true
	}

	// Hyphen-separated format
	parts := strings.Split(itemCode, "-")
	if len(parts) != 3 {
		return false
	}

	// Check for new ITEM-COMPANYABBR-XXXX format
	if parts[0] == "ITEM" {
		// Company abbreviation (should be 2-5 chars)
		if len(parts[1]) < 2 || len(parts[1]) > 5 {
			return false
		}
		// Serial number (should be 4 digits)
		if len(parts[2]) != 4 {
			return false
		}
		// Validate all parts are alphanumeric
		for _, part := range parts {
			if part == "" {
				return false
			}
			for _, char := range part {
				if !isAlphanumeric(char) {
					return false
				}
			}
		}
		return true
	}

	// Legacy formats validation
	// Each part should be alphanumeric
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, char := range part {
			if !isAlphanumeric(char) {
				return false
			}
		}
	}

	return true
}

// isAlphanumeric checks if character is alphanumeric
func isAlphanumeric(char rune) bool {
	return (char >= 'A' && char <= 'Z') ||
		(char >= 'a' && char <= 'z') ||
		(char >= '0' && char <= '9')
}
