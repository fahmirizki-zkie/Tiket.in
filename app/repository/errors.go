package repository

import "errors"

// Domain error layer repository: dipetakan ke HTTP status oleh layer service.
var (
	ErrUserNotFound     = errors.New("user tidak ditemukan")
	ErrCategoryNotFound = errors.New("kategori tidak ditemukan")
	ErrCategoryInUse    = errors.New("kategori masih digunakan oleh event")
)
