package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidToken = errors.New("invalid token format")
	ErrInvalidSig   = errors.New("invalid token signature")
	ErrTokenExpired = errors.New("token has expired")
)

// JWTClaims holds the standard and custom claims encoded in the JWT payload.
type JWTClaims struct {
	UserID      int    `json:"user_id"`
	Email       string `json:"email"`
	IsShopOwner bool   `json:"is_shop_owner"`
	Exp         int64  `json:"exp"`
	Iat         int64  `json:"iat"`
}

// GenerateJWT creates a signed HS256 JWT using Go's standard library.
// A JWT is composed of: Base64URL(Header) + "." + Base64URL(Payload) + "." + Base64URL(Signature).
func GenerateJWT(userID int, email string, isShopOwner bool, secret string, duration time.Duration) (string, error) {
	now := time.Now()

	// 1. JWT Header (algorithm: HS256, type: JWT)
	header := map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	}
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	headerB64 := base64.RawURLEncoding.EncodeToString(headerJSON)

	// 2. JWT Payload (Claims)
	claims := JWTClaims{
		UserID:      userID,
		Email:       email,
		IsShopOwner: isShopOwner,
		Exp:         now.Add(duration).Unix(),
		Iat:         now.Unix(),
	}
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadJSON)

	// 3. HMAC-SHA256 Signature
	unsignedToken := headerB64 + "." + payloadB64
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsignedToken))
	signatureB64 := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	// 4. Combine into complete JWT
	return unsignedToken + "." + signatureB64, nil
}

// VerifyJWT parses and validates an HS256 JWT string against the secret.
// It verifies the signature using constant-time comparison (hmac.Equal) and checks expiration.
func VerifyJWT(tokenString, secret string) (*JWTClaims, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	headerB64, payloadB64, signatureB64 := parts[0], parts[1], parts[2]

	// 1. Verify HMAC-SHA256 signature
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(headerB64 + "." + payloadB64))
	expectedSignature := mac.Sum(nil)

	actualSignature, err := base64.RawURLEncoding.DecodeString(signatureB64)
	if err != nil {
		return nil, ErrInvalidSig
	}

	if !hmac.Equal(actualSignature, expectedSignature) {
		return nil, ErrInvalidSig
	}

	// 2. Decode claims payload
	payloadBytes, err := base64.RawURLEncoding.DecodeString(payloadB64)
	if err != nil {
		return nil, ErrInvalidToken
	}

	var claims JWTClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	// 3. Check token expiration
	if time.Now().Unix() > claims.Exp {
		return nil, ErrTokenExpired
	}

	return &claims, nil
}
