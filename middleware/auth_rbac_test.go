package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"tiket-in-backend/helper"
)

func newRBACTestApp(t *testing.T) (*fiber.App, *helper.JWTManager) {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_SECRET", "secret-untuk-tes-middleware-1234567890")
	jwtMgr := helper.NewJWTManager()

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			var appErr *helper.AppError
			if errors.As(err, &appErr) {
				return c.Status(appErr.Status).JSON(fiber.Map{"code": appErr.Code})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		},
	})

	ok := func(c *fiber.Ctx) error { return c.SendString("ok") }
	app.Get("/admin", AuthRequired(jwtMgr), RequireRole("admin"), ok)
	app.Get("/staff", AuthRequired(jwtMgr), RequireRole("panitia", "admin"), ok)
	app.Get("/me", AuthRequired(jwtMgr), ok)

	return app, jwtMgr
}

func statusFor(t *testing.T, app *fiber.App, path, authHeader string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test gagal: %v", err)
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func TestAuthRequired_TokenTidakValid(t *testing.T) {
	app, jwtMgr := newRBACTestApp(t)

	valid, err := jwtMgr.GenerateToken(1, "peserta")
	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}

	tests := []struct {
		name   string
		header string
		want   int
	}{
		{"tanpa_header", "", http.StatusUnauthorized},
		{"bukan_bearer", "Token " + valid, http.StatusUnauthorized},
		{"token_sampah", "Bearer abc.def.ghi", http.StatusUnauthorized},
		{"token_dirusak", "Bearer " + valid + "x", http.StatusUnauthorized},
		{"token_valid", "Bearer " + valid, http.StatusOK},
		{"bearer_huruf_kecil", "bearer " + valid, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statusFor(t, app, "/me", tt.header); got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRequireRole_RBAC(t *testing.T) {
	app, jwtMgr := newRBACTestApp(t)

	tokenFor := func(role string) string {
		tok, err := jwtMgr.GenerateToken(1, role)
		if err != nil {
			t.Fatalf("GenerateToken gagal: %v", err)
		}
		return "Bearer " + tok
	}

	tests := []struct {
		name string
		path string
		role string
		want int
	}{
		{"admin_ke_admin", "/admin", "admin", http.StatusOK},
		{"panitia_ke_admin", "/admin", "panitia", http.StatusForbidden},
		{"peserta_ke_admin", "/admin", "peserta", http.StatusForbidden},
		{"admin_ke_staff", "/staff", "admin", http.StatusOK},
		{"panitia_ke_staff", "/staff", "panitia", http.StatusOK},
		{"peserta_ke_staff", "/staff", "peserta", http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statusFor(t, app, tt.path, tokenFor(tt.role)); got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRequireRole_TanpaAuthRequiredDitolak(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			var appErr *helper.AppError
			if errors.As(err, &appErr) {
				return c.SendStatus(appErr.Status)
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		},
	})
	app.Get("/x", RequireRole("admin"), func(c *fiber.Ctx) error { return c.SendString("ok") })

	if got := statusFor(t, app, "/x", ""); got != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", got, http.StatusUnauthorized)
	}
}
