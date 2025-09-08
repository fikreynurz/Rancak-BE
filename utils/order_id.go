package utils

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

// GenerateOrderID membuat ID pesanan yang unik berdasarkan format yang ditentukan.
// Format: ORD-YYYYMMDD-XXX
// Contoh: ORD-20250908-001
func GenerateOrderID(lastSerialToday int) string {
	now := time.Now()

	// Format tanggal lengkap YYYYMMDD
	datePart := now.Format("20060102") // YYYYMMDD

	// Serial 3 digit dengan padding nol
	newSerial := lastSerialToday + 1
	serialPart := fmt.Sprintf("%03d", newSerial)

	// Gabungkan dengan format ORD-YYYYMMDD-XXX
	orderID := fmt.Sprintf("ORD-%s-%s", datePart, serialPart)

	return orderID
}

// GeneratePaymentSkey generates a skey for payment URL in GTIP format
// Format: "5bdai1" + base64(transactionId|accessToken)
func GeneratePaymentSkey(transactionId, accessToken string) string {
	raw := transactionId + "|" + accessToken
	b64 := base64.StdEncoding.EncodeToString([]byte(raw))
	return "5bdai1" + b64
}

// IsValidOrderIDFormat memeriksa apakah format orderID sesuai
func IsValidOrderIDFormat(orderID string) bool {
	// Format: ORD-YYYYMMDD-XXX (16 karakter total)
	if len(orderID) != 16 {
		return false
	}

	// Harus dimulai dengan "ORD-"
	if !strings.HasPrefix(orderID, "ORD-") {
		return false
	}

	// Karakter ke-13 harus '-'
	if orderID[12] != '-' {
		return false
	}

	// Bagian tanggal harus 8 digit (YYYYMMDD)
	datePart := orderID[4:12]
	if len(datePart) != 8 {
		return false
	}

	// Bagian serial harus 3 digit
	serialPart := orderID[13:]
	return len(serialPart) == 3
}
