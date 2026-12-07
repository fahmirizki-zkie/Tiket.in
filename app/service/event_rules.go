package service

import (
	"strings"
	"time"
)

// ValidateEventDateRange memvalidasi urutan jadwal event tanpa memblokir event yang sedang berlangsung
func ValidateEventDateRange(startAt, endAt time.Time) string {
	if startAt.IsZero() {
		return "waktu mulai event wajib diisi"
	}
	if endAt.IsZero() {
		return "waktu selesai event wajib diisi"
	}
	if !endAt.After(startAt) {
		return "waktu selesai harus setelah waktu mulai"
	}
	return ""
}

// ValidateEventDates memvalidasi kelayakan jadwal waktu pelaksanaan event baru
func ValidateEventDates(startAt, endAt time.Time) string {
	if msg := ValidateEventDateRange(startAt, endAt); msg != "" {
		return msg
	}
	// Toleransi 5 menit untuk variasi clock drift jaringan
	if startAt.Before(time.Now().Add(-5 * time.Minute)) {
		return "waktu mulai event tidak boleh di masa lalu"
	}
	return ""
}

// ValidateTicketPriceAndQuota memvalidasi kelayakan batasan kuota dan harga jenis tiket
func ValidateTicketPriceAndQuota(price float64, quota int) string {
	if price < 0 {
		return "harga tiket tidak boleh negatif"
	}
	if quota <= 0 {
		return "kuota tiket minimal 1 tiket"
	}
	if quota > 100000 {
		return "kuota tiket maksimal 100.000 tiket"
	}
	return ""
}

// CanModifyEvent memastikan event yang sudah selesai atau dibatalkan tidak dapat diubah
func CanModifyEvent(eventStatus string) string {
	status := strings.ToLower(strings.TrimSpace(eventStatus))
	switch status {
	case "finished":
		return "event yang sudah selesai tidak dapat diubah"
	case "cancelled":
		return "event yang telah dibatalkan tidak dapat diubah"
	default:
		return ""
	}
}

// ValidateEventOwnership memvalidasi apakah user memiliki kewenangan mengubah event (pemilik atau admin)
func ValidateEventOwnership(eventOrganizerID, currentUserID int64, currentUserRole string) string {
	if strings.ToLower(currentUserRole) == "admin" {
		return ""
	}
	if eventOrganizerID != currentUserID {
		return "anda tidak memiliki hak akses untuk mengubah event ini"
	}
	return ""
}

// ValidateUpdateTicketQuota memastikan kuota baru tidak lebih kecil dari tiket yang sudah terjual
func ValidateUpdateTicketQuota(currentSold, newQuota int) string {
	if newQuota < currentSold {
		return "kuota tiket baru tidak boleh lebih kecil dari jumlah tiket yang sudah terjual"
	}
	if newQuota <= 0 {
		return "kuota tiket minimal 1 tiket"
	}
	if newQuota > 100000 {
		return "kuota tiket maksimal 100.000 tiket"
	}
	return ""
}

// ValidateDeleteTicketType memastikan jenis tiket yang sudah memiliki penjualan tidak dapat dihapus
func ValidateDeleteTicketType(currentSold int) string {
	if currentSold > 0 {
		return "jenis tiket yang sudah terjual tidak dapat dihapus"
	}
	return ""
}

// ValidateEventCancellation memvalidasi apakah event memenuhi syarat untuk dibatalkan
func ValidateEventCancellation(currentStatus string) string {
	status := strings.ToLower(strings.TrimSpace(currentStatus))
	switch status {
	case "cancelled":
		return "event sudah dalam status dibatalkan"
	case "finished":
		return "event yang sudah selesai tidak dapat dibatalkan"
	default:
		return ""
	}
}

// ValidateEventUpdateStatus menolak pembatalan lewat endpoint Update agar metadata cancel selalu tercatat
func ValidateEventUpdateStatus(newStatus string) string {
	if strings.EqualFold(strings.TrimSpace(newStatus), "cancelled") {
		return "gunakan endpoint pembatalan event untuk membatalkan event"
	}
	return ""
}

// TrimOptionalField membersihkan spasi dan menolak field opsional yang sengaja diisi spasi saja
func TrimOptionalField(raw string) (string, string) {
	if raw == "" {
		return "", ""
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "tidak boleh hanya berisi spasi"
	}
	return trimmed, ""
}
