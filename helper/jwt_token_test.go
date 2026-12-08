package helper

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func newTestJWTManager(t *testing.T, secret string) *JWTManager {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_SECRET", secret)
	t.Setenv("JWT_ACCESS_TTL_MINUTES", "")
	return NewJWTManager()
}

func TestJWT_GenerateDanVerify(t *testing.T) {
	m := newTestJWTManager(t, "secret-tes-jwt-satu-1234567890-abcdef")

	token, err := m.GenerateToken(7, "panitia")
	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}

	claims, err := m.VerifyToken(token)
	if err != nil {
		t.Fatalf("VerifyToken gagal: %v", err)
	}
	if claims.UserID != 7 {
		t.Errorf("UserID = %d, want 7", claims.UserID)
	}
	if claims.Role != "panitia" {
		t.Errorf("Role = %q, want %q", claims.Role, "panitia")
	}
}

func TestJWT_VerifyMenolakTokenBermasalah(t *testing.T) {
	m := newTestJWTManager(t, "secret-tes-jwt-satu-1234567890-abcdef")
	other := newTestJWTManager(t, "secret-tes-jwt-dua-0987654321-fedcba")

	foreign, err := other.GenerateToken(1, "admin")
	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}

	expiredClaims := JWTClaims{
		UserID: 1,
		Role:   "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString(m.secret)
	if err != nil {
		t.Fatalf("gagal membuat token kedaluwarsa: %v", err)
	}

	noneClaims := JWTClaims{
		UserID: 1,
		Role:   "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	noneToken, err := jwt.NewWithClaims(jwt.SigningMethodNone, noneClaims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("gagal membuat token alg none: %v", err)
	}

	tests := []struct {
		name  string
		token string
	}{
		{"kosong", ""},
		{"sampah", "bukan-token"},
		{"secret_berbeda", foreign},
		{"kedaluwarsa", expired},
		{"alg_none", noneToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := m.VerifyToken(tt.token); err == nil {
				t.Errorf("VerifyToken(%s) seharusnya error", tt.name)
			}
		})
	}
}
