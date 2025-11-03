//revive:disable:var-naming
package helper

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"gin-starter/config"
)

// TokenClaims define available data in JWT Token
type TokenClaims struct {
	Type string `json:"typ,omitempty"`
	jwt.RegisteredClaims
}

// getEd25519Public loads Ed25519 public key from base64 (env or config)
func getEd25519Public(b64 string) (ed25519.PublicKey, error) {
	if b64 == "" {
		return nil, fmt.Errorf("JWT public key not configured")
	}
	bytes, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 public key: %w", err)
	}
	return ed25519.PublicKey(bytes), nil
}

// getEd25519Private loads Ed25519 private key from base64 (env or config)
func getEd25519Private(b64 string) (ed25519.PrivateKey, error) {
	if b64 == "" {
		return nil, fmt.Errorf("JWT private key not configured")
	}
	bytes, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 private key: %w", err)
	}
	return ed25519.PrivateKey(bytes), nil
}

// JWTDecode decodes JWT to token claims using Ed25519 public key
func JWTDecode(cfg config.Config, t string) (*TokenClaims, error) {
	publicKey, err := getEd25519Public(cfg.JWTConfig.Public)
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(t, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodEd25519); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*TokenClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("invalid token")
}

// JWTEncodeAccess creates a short-lived access token (15 minutes).
func JWTEncodeAccess(cfg config.Config, id string, iss string) (string, error) {
	privateKey, err := getEd25519Private(cfg.JWTConfig.Private)
	if err != nil {
		return "", err
	}

	claims := TokenClaims{
		Type: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			ID:        uuid.NewString(),
			Subject:   id,
			Issuer:    iss,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	return token.SignedString(privateKey)
}

// JWTEncodeRefresh creates a long-lived refresh token (7 days).
func JWTEncodeRefresh(cfg config.Config, id string, iss string) (string, error) {
	privateKey, err := getEd25519Private(cfg.JWTConfig.Private)
	if err != nil {
		return "", err
	}

	claims := TokenClaims{
		Type: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			ID:        uuid.NewString(),
			Subject:   id,
			Issuer:    iss,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	return token.SignedString(privateKey)
}
