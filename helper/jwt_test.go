package helper

import "testing"

func TestNewJWTManager_SecretPolicy(t *testing.T) {
	tests := []struct {
		name      string
		env       string
		secret    string
		wantPanic bool
	}{
		{"dev_secret_kosong_boleh", "development", "", false},
		{"env_kosong_dianggap_dev", "", "", false},
		{"prod_secret_kosong_panic", "production", "", true},
		{"prod_secret_default_panic", "production", devFallbackSecret, true},
		{"prod_secret_pendek_panic", "production", "pendek", true},
		{"prod_secret_kuat_ok", "production", "0123456789abcdef0123456789abcdef", false},
		{"dev_secret_pendek_boleh", "development", "pendek", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tt.env)
			t.Setenv("JWT_SECRET", tt.secret)

			defer func() {
				r := recover()
				if (r != nil) != tt.wantPanic {
					t.Errorf("panic = %v, wantPanic = %v", r != nil, tt.wantPanic)
				}
			}()
			NewJWTManager()
		})
	}
}
