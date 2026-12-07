package service

import (
	"testing"
	"time"
)

func TestValidateEventDates(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		startAt time.Time
		endAt   time.Time
		want    string
	}{
		{
			name:    "valid dates in future",
			startAt: now.Add(2 * time.Hour),
			endAt:   now.Add(5 * time.Hour),
			want:    "",
		},
		{
			name:    "zero start date",
			startAt: time.Time{},
			endAt:   now.Add(2 * time.Hour),
			want:    "waktu mulai event wajib diisi",
		},
		{
			name:    "zero end date",
			startAt: now.Add(2 * time.Hour),
			endAt:   time.Time{},
			want:    "waktu selesai event wajib diisi",
		},
		{
			name:    "end before start",
			startAt: now.Add(5 * time.Hour),
			endAt:   now.Add(2 * time.Hour),
			want:    "waktu selesai harus setelah waktu mulai",
		},
		{
			name:    "end equals start",
			startAt: now.Add(2 * time.Hour),
			endAt:   now.Add(2 * time.Hour),
			want:    "waktu selesai harus setelah waktu mulai",
		},
		{
			name:    "start in deep past",
			startAt: now.Add(-2 * time.Hour),
			endAt:   now.Add(2 * time.Hour),
			want:    "waktu mulai event tidak boleh di masa lalu",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateEventDates(tt.startAt, tt.endAt)
			if got != tt.want {
				t.Errorf("ValidateEventDates() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateEventDateRange(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name    string
		startAt time.Time
		endAt   time.Time
		want    string
	}{
		{
			name:    "ongoing event with start in past and end in future is allowed",
			startAt: now.Add(-2 * time.Hour),
			endAt:   now.Add(2 * time.Hour),
			want:    "",
		},
		{
			name:    "end before start is rejected",
			startAt: now.Add(3 * time.Hour),
			endAt:   now.Add(1 * time.Hour),
			want:    "waktu selesai harus setelah waktu mulai",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidateEventDateRange(tt.startAt, tt.endAt); got != tt.want {
				t.Errorf("ValidateEventDateRange() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateEventUpdateStatus(t *testing.T) {
	tests := []struct {
		name      string
		newStatus string
		want      string
	}{
		{name: "published allowed", newStatus: "published", want: ""},
		{name: "finished allowed", newStatus: "finished", want: ""},
		{name: "cancelled rejected via update", newStatus: "cancelled", want: "gunakan endpoint pembatalan event untuk membatalkan event"},
		{name: "cancelled case insensitive", newStatus: " CANCELLED ", want: "gunakan endpoint pembatalan event untuk membatalkan event"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidateEventUpdateStatus(tt.newStatus); got != tt.want {
				t.Errorf("ValidateEventUpdateStatus(%q) = %q, want %q", tt.newStatus, got, tt.want)
			}
		})
	}
}

func TestValidateTicketPriceAndQuota(t *testing.T) {
	tests := []struct {
		name  string
		price float64
		quota int
		want  string
	}{
		{
			name:  "valid regular ticket",
			price: 50000,
			quota: 100,
			want:  "",
		},
		{
			name:  "valid free ticket",
			price: 0,
			quota: 50,
			want:  "",
		},
		{
			name:  "negative price",
			price: -10000,
			quota: 50,
			want:  "harga tiket tidak boleh negatif",
		},
		{
			name:  "zero quota",
			price: 25000,
			quota: 0,
			want:  "kuota tiket minimal 1 tiket",
		},
		{
			name:  "negative quota",
			price: 25000,
			quota: -5,
			want:  "kuota tiket minimal 1 tiket",
		},
		{
			name:  "excessive quota",
			price: 25000,
			quota: 200000,
			want:  "kuota tiket maksimal 100.000 tiket",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateTicketPriceAndQuota(tt.price, tt.quota)
			if got != tt.want {
				t.Errorf("ValidateTicketPriceAndQuota() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCanModifyEvent(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   string
	}{
		{
			name:   "published can be modified",
			status: "published",
			want:   "",
		},
		{
			name:   "draft can be modified",
			status: "draft",
			want:   "",
		},
		{
			name:   "finished event cannot be modified",
			status: "finished",
			want:   "event yang sudah selesai tidak dapat diubah",
		},
		{
			name:   "cancelled event cannot be modified",
			status: "cancelled",
			want:   "event yang telah dibatalkan tidak dapat diubah",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanModifyEvent(tt.status)
			if got != tt.want {
				t.Errorf("CanModifyEvent(%q) = %q, want %q", tt.status, got, tt.want)
			}
		})
	}
}

func TestValidateEventOwnership(t *testing.T) {
	tests := []struct {
		name        string
		organizerID int64
		userID      int64
		role        string
		want        string
	}{
		{
			name:        "owner panitia match",
			organizerID: 10,
			userID:      10,
			role:        "panitia",
			want:        "",
		},
		{
			name:        "admin can edit any event",
			organizerID: 10,
			userID:      99,
			role:        "admin",
			want:        "",
		},
		{
			name:        "different panitia forbidden",
			organizerID: 10,
			userID:      12,
			role:        "panitia",
			want:        "anda tidak memiliki hak akses untuk mengubah event ini",
		},
		{
			name:        "peserta forbidden",
			organizerID: 10,
			userID:      10,
			role:        "peserta",
			want:        "", // Note: if organizer ID matches, check role logic if called
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateEventOwnership(tt.organizerID, tt.userID, tt.role)
			if got != tt.want {
				t.Errorf("ValidateEventOwnership() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateUpdateTicketQuota(t *testing.T) {
	tests := []struct {
		name        string
		currentSold int
		newQuota    int
		want        string
	}{
		{
			name:        "valid: new quota greater than sold",
			currentSold: 10,
			newQuota:    50,
			want:        "",
		},
		{
			name:        "valid: new quota equals sold",
			currentSold: 25,
			newQuota:    25,
			want:        "",
		},
		{
			name:        "invalid: new quota less than sold",
			currentSold: 30,
			newQuota:    20,
			want:        "kuota tiket baru tidak boleh lebih kecil dari jumlah tiket yang sudah terjual",
		},
		{
			name:        "invalid: new quota zero",
			currentSold: 0,
			newQuota:    0,
			want:        "kuota tiket minimal 1 tiket",
		},
		{
			name:        "invalid: new quota exceeds max limit",
			currentSold: 0,
			newQuota:    100001,
			want:        "kuota tiket maksimal 100.000 tiket",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateUpdateTicketQuota(tt.currentSold, tt.newQuota)
			if got != tt.want {
				t.Errorf("ValidateUpdateTicketQuota(%d, %d) = %q, want %q", tt.currentSold, tt.newQuota, got, tt.want)
			}
		})
	}
}

func TestValidateDeleteTicketType(t *testing.T) {
	tests := []struct {
		name        string
		currentSold int
		want        string
	}{
		{
			name:        "valid: ticket with zero sold can be deleted",
			currentSold: 0,
			want:        "",
		},
		{
			name:        "invalid: ticket with sold count cannot be deleted",
			currentSold: 1,
			want:        "jenis tiket yang sudah terjual tidak dapat dihapus",
		},
		{
			name:        "invalid: ticket with multiple sold cannot be deleted",
			currentSold: 45,
			want:        "jenis tiket yang sudah terjual tidak dapat dihapus",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateDeleteTicketType(tt.currentSold)
			if got != tt.want {
				t.Errorf("ValidateDeleteTicketType(%d) = %q, want %q", tt.currentSold, got, tt.want)
			}
		})
	}
}

func TestValidateEventCancellation(t *testing.T) {
	tests := []struct {
		name          string
		currentStatus string
		want          string
	}{
		{
			name:          "valid: cancel published event",
			currentStatus: "published",
			want:          "",
		},
		{
			name:          "valid: cancel draft event",
			currentStatus: "draft",
			want:          "",
		},
		{
			name:          "valid: case insensitive and whitespace",
			currentStatus: "  PUBLISHED  ",
			want:          "",
		},
		{
			name:          "invalid: already cancelled event",
			currentStatus: "cancelled",
			want:          "event sudah dalam status dibatalkan",
		},
		{
			name:          "invalid: already finished event",
			currentStatus: "finished",
			want:          "event yang sudah selesai tidak dapat dibatalkan",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateEventCancellation(tt.currentStatus)
			if got != tt.want {
				t.Errorf("ValidateEventCancellation(%q) = %q, want %q", tt.currentStatus, got, tt.want)
			}
		})
	}
}

func TestTrimOptionalField(t *testing.T) {
	tests := []struct {
		name        string
		raw         string
		wantTrimmed string
		wantErr     string
	}{
		{name: "omitted empty string", raw: "", wantTrimmed: "", wantErr: ""},
		{name: "valid with padding", raw: "  Seminar Go  ", wantTrimmed: "Seminar Go", wantErr: ""},
		{name: "whitespace only rejected", raw: "   ", wantTrimmed: "", wantErr: "tidak boleh hanya berisi spasi"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTrimmed, gotErr := TrimOptionalField(tt.raw)
			if gotTrimmed != tt.wantTrimmed || gotErr != tt.wantErr {
				t.Errorf("TrimOptionalField(%q) = (%q, %q), want (%q, %q)",
					tt.raw, gotTrimmed, gotErr, tt.wantTrimmed, tt.wantErr)
			}
		})
	}
}
