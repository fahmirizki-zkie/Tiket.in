package repository

import "errors"

// Domain error layer repository: dipetakan ke HTTP status oleh layer service.
var (
	ErrUserNotFound         = errors.New("user tidak ditemukan")
	ErrCategoryNotFound     = errors.New("kategori tidak ditemukan")
	ErrCategoryInUse        = errors.New("kategori masih digunakan oleh event")
	ErrTicketNotFound       = errors.New("jenis tiket tidak ditemukan")
	ErrTicketQuotaBelowSold = errors.New("kuota tiket baru tidak boleh lebih kecil dari jumlah tiket yang sudah terjual")
	ErrTicketInUse          = errors.New("jenis tiket sudah memiliki penjualan atau pendaftaran")
)
