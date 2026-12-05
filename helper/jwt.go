package helper

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// devFallbackSecret HANYA untuk development lokal. Ditolak saat APP_ENV=production.
const devFallbackSecret = "default-secret-change-me"

type JWTManager struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

type JWTClaims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func NewJWTManager() *JWTManager {
	secret := os.Getenv("JWT_SECRET")
	env := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	isProd := env == "production" || env == "prod"

	if secret == "" {
		if isProd {
			panic("JWT_SECRET wajib diisi saat APP_ENV=production")
		}
		slog.Warn("JWT_SECRET kosong: memakai secret default khusus development. JANGAN dipakai di production!")
		secret = devFallbackSecret
	}
	if isProd && (secret == devFallbackSecret || len(secret) < 32) {
		panic("JWT_SECRET terlalu lemah untuk production: minimal 32 karakter dan bukan secret default")
	}
	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "tiket-in-backend"
	}
	ttlMinutes := 60
	if rawTTL := os.Getenv("JWT_ACCESS_TTL_MINUTES"); rawTTL != "" {
		if val, err := strconv.Atoi(rawTTL); err == nil && val > 0 {
			ttlMinutes = val
		}
	}

	return &JWTManager{
		secret: []byte(secret),
		issuer: issuer,
		ttl:    time.Duration(ttlMinutes) * time.Minute,
	}
}

func (m *JWTManager) GenerateToken(userID int64, role string) (string, error) {
	now := time.Now()
	claims := JWTClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

func (m *JWTManager) VerifyToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("metode signing tidak didukung: %v", t.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("token tidak valid")
	}
	return claims, nil
}
