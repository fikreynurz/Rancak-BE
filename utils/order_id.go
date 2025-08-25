package utils

import (
	"encoding/base64"
	"fmt"
	"math/rand"
	"time"
)

// GenerateOrderID membuat ID pesanan yang unik berdasarkan format yang ditentukan.
// Format: {tahun-2000}{bulan}{hari}{5 random}{0}{serial per tanggal}
// Contoh: 250821XVS1W01
func GenerateOrderID(lastSerialToday int) string {
	now := time.Now()

	// {tahun-2000}{bulan}{hari}
	year := now.Year() - 2000
	month := int(now.Month())
	day := now.Day()
	datePart := fmt.Sprintf("%02d%02d%02d", year, month, day)

	// {5 random} - menggunakan huruf besar dan angka
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"
	randomPart := make([]byte, 5)
	for i := range randomPart {
		randomPart[i] = charset[rand.Intn(len(charset))]
	}

	// {serial per tanggal} - Diformat menjadi 2 digit
	newSerial := lastSerialToday + 1
	serialPart := fmt.Sprintf("%02d", newSerial)

	// Gabungkan semua bagian
	// Format: {datePart}{randomPart}{0}{serialPart}
	orderID := fmt.Sprintf("%s%s0%s", datePart, string(randomPart), serialPart)

	return orderID
}

// GeneratePaymentSkey generates a skey for payment URL in GTIP format
// Format: "5bdai1" + base64(transactionId|userPk) to keep it shorter
func GeneratePaymentSkey(transactionId, userPk string) string {
	// Use only transaction ID and user PK to keep it shorter
	raw := transactionId + "|" + userPk
	b64 := base64.StdEncoding.EncodeToString([]byte(raw))
	return "5bdai1" + b64
}

// IsValidOrderIDFormat memeriksa apakah format orderID sesuai
func IsValidOrderIDFormat(orderID string) bool {
	// Format: YYMMDDXXXXX0XX (13 karakter)
	// 6 digit tanggal + 5 random + 1 zero + 2 serial
	if len(orderID) != 13 {
		return false
	}

	// Karakter ke-12 harus '0'
	if orderID[11] != '0' {
		return false
	}

	return true
}
