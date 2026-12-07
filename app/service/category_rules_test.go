package service

import (
	"strings"
	"testing"
)

func TestValidateCategoryName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"valid", "Seminar", ""},
		{"valid_dengan_spasi", "Lomba Coding", ""},
		{"empty", "", "nama kategori wajib diisi"},
		{"spasi_saja", "   ", "nama kategori wajib diisi"},
		{"satu_huruf", "A", "nama kategori minimal 2 karakter"},
		{"dua_huruf", "Ab", ""},
		{"tepat_100", strings.Repeat("a", 100), ""},
		{"lebih_100", strings.Repeat("a", 101), "nama kategori maksimal 100 karakter"},
		{"unicode_dihitung_per_karakter", strings.Repeat("é", 100), ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateCategoryName(tt.input)
			if got != tt.want {
				t.Errorf("ValidateCategoryName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
