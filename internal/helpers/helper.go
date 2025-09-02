package helpers

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateRandomString(n int) string {
	bytes := make([]byte, n)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
