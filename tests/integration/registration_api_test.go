package integration

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/gofiber/fiber/v2"

	"tiket-in-backend/app/repository"
	"tiket-in-backend/app/service"
	"tiket-in-backend/helper"
)

func testErrorHandler(c *fiber.Ctx, err error) error {
	var appErr *helper.AppError
	if errors.As(err, &appErr) {
		return c.Status(appErr.Status).JSON(fiber.Map{
			"success": false,
			"code":    appErr.Code,
			"message": appErr.Message,
		})
	}
	var fe *fiber.Error
	if errors.As(err, &fe) {
		return c.Status(fe.Code).SendString(fe.Message)
	}
	return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
}

// fakeAuth menggantikan middleware JWT: id user diambil dari header X-Test-User-ID.
func fakeAuth(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Get("X-Test-User-ID"), 10, 64)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "header X-Test-User-ID tidak valid")
	}
	c.Locals("userID", id)
	c.Locals("userRole", "peserta")
	return c.Next()
}

func newTestApp() *fiber.App {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	registrationRepo := repository.NewRegistrationRepository(testPool)
	ticketTypeRepo := repository.NewTicketTypeRepository(testPool)
	eventRepo := repository.NewEventRepository(testPool)
	txManager := repository.NewTxManager(testPool)

	svc := service.NewRegistrationService(registrationRepo, ticketTypeRepo, eventRepo, txManager, logger)

	app := fiber.New(fiber.Config{ErrorHandler: testErrorHandler})
	app.Post("/registrations", fakeAuth, svc.Create)
	return app
}

// seedScenario mengosongkan tabel lalu membuat 1 event published dengan 1 jenis tiket
// berkuota `quota`, serta `participants` akun peserta. Kembalikan id tiket dan id peserta.
func seedScenario(t *testing.T, quota, participants int) (int64, []int64) {
	t.Helper()
	ctx := context.Background()

	if _, err := testPool.Exec(ctx, `TRUNCATE TABLE users, categories RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("gagal mengosongkan tabel: %v", err)
	}

	var organizerID, categoryID, eventID, ticketTypeID int64

	if err := testPool.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, role)
		VALUES ('Panitia Uji', 'panitia@test.local', 'x', 'panitia')
		RETURNING id`).Scan(&organizerID); err != nil {
		t.Fatalf("seed panitia: %v", err)
	}

	if err := testPool.QueryRow(ctx, `
		INSERT INTO categories (name) VALUES ('Seminar') RETURNING id`).Scan(&categoryID); err != nil {
		t.Fatalf("seed kategori: %v", err)
	}

	if err := testPool.QueryRow(ctx, `
		INSERT INTO events (organizer_id, category_id, title, description, location, start_at, end_at, status)
		VALUES ($1, $2, 'Event Uji', '', 'Gedung A',
		        now() + interval '7 days', now() + interval '8 days', 'published')
		RETURNING id`, organizerID, categoryID).Scan(&eventID); err != nil {
		t.Fatalf("seed event: %v", err)
	}

	if err := testPool.QueryRow(ctx, `
		INSERT INTO ticket_types (event_id, name, price, quota, sold)
		VALUES ($1, 'Regular', 0, $2, 0)
		RETURNING id`, eventID, quota).Scan(&ticketTypeID); err != nil {
		t.Fatalf("seed jenis tiket: %v", err)
	}

	userIDs := make([]int64, 0, participants)
	for i := 0; i < participants; i++ {
		var id int64
		email := "peserta" + strconv.Itoa(i) + "@test.local"
		if err := testPool.QueryRow(ctx, `
			INSERT INTO users (name, email, password_hash, role)
			VALUES ($1, $2, 'x', 'peserta')
			RETURNING id`, "Peserta "+strconv.Itoa(i), email).Scan(&id); err != nil {
			t.Fatalf("seed peserta %d: %v", i, err)
		}
		userIDs = append(userIDs, id)
	}

	return ticketTypeID, userIDs
}

func postRegistration(app *fiber.App, userID, ticketTypeID int64) (int, error) {
	body := `{"ticket_type_id": ` + strconv.FormatInt(ticketTypeID, 10) + `}`
	req := httptest.NewRequest("POST", "/registrations", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-User-ID", strconv.FormatInt(userID, 10))

	resp, err := app.Test(req, 15000)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

func countRows(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := testPool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("query gagal: %v", err)
	}
	return n
}

// 20 peserta berbeda berebut 5 kursi: harus tepat 5 berhasil, 15 ditolak, sold = 5.
func TestConcurrentRegistration_QuotaNeverExceeded(t *testing.T) {
	if testPool == nil {
		t.Skip("TEST_DATABASE_URL tidak di-set")
	}

	const quota, participants = 5, 20
	ticketTypeID, userIDs := seedScenario(t, quota, participants)
	app := newTestApp()

	var created, conflict, other int32
	var wg sync.WaitGroup

	start := make(chan struct{})
	for _, uid := range userIDs {
		wg.Add(1)
		go func(uid int64) {
			defer wg.Done()
			<-start // semua goroutine dilepas bersamaan
			status, err := postRegistration(app, uid, ticketTypeID)
			switch {
			case err != nil:
				atomic.AddInt32(&other, 1)
				t.Errorf("request gagal: %v", err)
			case status == fiber.StatusCreated:
				atomic.AddInt32(&created, 1)
			case status == fiber.StatusConflict:
				atomic.AddInt32(&conflict, 1)
			default:
				atomic.AddInt32(&other, 1)
				t.Errorf("status tak terduga: %d", status)
			}
		}(uid)
	}
	close(start)
	wg.Wait()

	if created != quota {
		t.Errorf("created = %d, want %d", created, quota)
	}
	if conflict != participants-quota {
		t.Errorf("conflict = %d, want %d", conflict, participants-quota)
	}
	if other != 0 {
		t.Errorf("ada %d response di luar 201/409", other)
	}

	sold := countRows(t, `SELECT sold FROM ticket_types WHERE id = $1`, ticketTypeID)
	if sold != quota {
		t.Errorf("sold = %d, want %d", sold, quota)
	}
	regs := countRows(t, `SELECT COUNT(*) FROM registrations WHERE ticket_type_id = $1`, ticketTypeID)
	if regs != quota {
		t.Errorf("jumlah registrasi = %d, want %d", regs, quota)
	}
}

// Satu peserta menekan tombol daftar 10 kali bersamaan: hanya 1 yang boleh berhasil.
func TestConcurrentRegistration_SameUserOnlyOnce(t *testing.T) {
	if testPool == nil {
		t.Skip("TEST_DATABASE_URL tidak di-set")
	}

	const attempts = 10
	ticketTypeID, userIDs := seedScenario(t, 5, 1)
	app := newTestApp()

	var created, conflict int32
	var wg sync.WaitGroup

	start := make(chan struct{})
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			status, err := postRegistration(app, userIDs[0], ticketTypeID)
			switch {
			case err != nil:
				t.Errorf("request gagal: %v", err)
			case status == fiber.StatusCreated:
				atomic.AddInt32(&created, 1)
			case status == fiber.StatusConflict:
				atomic.AddInt32(&conflict, 1)
			default:
				t.Errorf("status tak terduga: %d", status)
			}
		}()
	}
	close(start)
	wg.Wait()

	if created != 1 {
		t.Errorf("created = %d, want 1", created)
	}
	if conflict != attempts-1 {
		t.Errorf("conflict = %d, want %d", conflict, attempts-1)
	}

	sold := countRows(t, `SELECT sold FROM ticket_types WHERE id = $1`, ticketTypeID)
	if sold != 1 {
		t.Errorf("sold = %d, want 1", sold)
	}
}