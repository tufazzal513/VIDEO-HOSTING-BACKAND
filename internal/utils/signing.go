package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

const StreamSecret = "VeryComplexSecretKey@2026!" // Change this to something complex in production

// GenerateSignedToken creates a short-lived token using HMAC-SHA256
func GenerateSignedToken(secret string, fileID string, ip string, userAgent string, expiresIn time.Duration) (string, int64) {
	exp := time.Now().Add(expiresIn).Unix()
	data := fmt.Sprintf("%s|%s|%s|%d", fileID, ip, userAgent, exp)
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	signature := hex.EncodeToString(h.Sum(nil))
	return signature, exp
}

// VerifySignedToken validates the incoming token
func VerifySignedToken(secret string, fileID string, ip string, userAgent string, exp int64, providedSignature string) bool {
	if time.Now().Unix() > exp {
		return false // Token expired
	}
	data := fmt.Sprintf("%s|%s|%s|%d", fileID, ip, userAgent, exp)
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	expectedSignature := hex.EncodeToString(h.Sum(nil))
	return hmac.Equal([]byte(expectedSignature), []byte(providedSignature))
}