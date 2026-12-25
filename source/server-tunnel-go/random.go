package main

import (
	"crypto/rand"
	"encoding/base64"
)

func random() string {
	b := make([]byte, 24)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
