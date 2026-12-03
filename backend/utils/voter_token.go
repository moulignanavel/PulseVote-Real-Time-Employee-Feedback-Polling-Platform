package utils

import (
	"crypto/hmac"
	"strings"
)

// CreateSignedVoterToken generates a random 128-bit voter token and signs it with HMAC-SHA256
// for storage in an HttpOnly cookie.
func CreateSignedVoterToken(secret string) (rawToken string, signedCookie string, err error) {
	rawToken, err = randomURLToken(16)
	if err != nil {
		return "", "", err
	}
	sig := signHMAC(rawToken, secret)
	return rawToken, rawToken + "." + sig, nil
}

// VerifySignedVoterToken validates a signed voter cookie and returns its raw token if authentic.
func VerifySignedVoterToken(secret, signedCookie string) (string, bool) {
	if strings.TrimSpace(signedCookie) == "" {
		return "", false
	}
	parts := strings.Split(signedCookie, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", false
	}
	expectedSig := signHMAC(parts[0], secret)
	if !hmac.Equal([]byte(parts[1]), []byte(expectedSig)) {
		return "", false
	}
	return parts[0], true
}
