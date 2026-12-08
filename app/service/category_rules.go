package service

import "strings"

// ValidateCategoryName memvalidasi nama kategori event (min 2, maks 100 karakter).
func ValidateCategoryName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "nama kategori wajib diisi"
	}
	n := len([]rune(name))
	if n < 2 {
		return "nama kategori minimal 2 karakter"
	}
	if n > 100 {
		return "nama kategori maksimal 100 karakter"
	}
	return ""
}
