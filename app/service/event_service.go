package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"tiket-in-backend/app/model"
	"tiket-in-backend/app/repository"
	"tiket-in-backend/helper"
)

type EventService struct {
	eventRepo      *repository.EventRepository
	ticketTypeRepo *repository.TicketTypeRepository
	catRepo        *repository.CategoryRepository
	logger         *slog.Logger
}

func NewEventService(
	eventRepo *repository.EventRepository,
	ticketTypeRepo *repository.TicketTypeRepository,
	catRepo *repository.CategoryRepository,
	logger *slog.Logger,
) *EventService {
	return &EventService{
		eventRepo:      eventRepo,
		ticketTypeRepo: ticketTypeRepo,
		catRepo:        catRepo,
		logger:         logger,
	}
}

// List mengambil katalog publik event dengan pencarian, kategori, status, dan pagination
// @Summary      Daftar katalog event
// @Description  Mengambil daftar event publik dengan pencarian, filter kategori/status, dan pagination
// @Tags         Events
// @Produce      json
// @Param        page         query     int     false  "Nomor halaman"       default(1)
// @Param        limit        query     int     false  "Jumlah data per halaman" default(10)
// @Param        search       query     string  false  "Kata kunci judul atau deskripsi"
// @Param        category_id  query     int     false  "Filter ID kategori"
// @Param        status       query     string  false  "Filter status event"  Enums(draft, published, finished, cancelled)
// @Success      200          {object}  model.WebResponse{data=[]model.Event,meta=model.Meta}
// @Failure      500          {object}  model.ErrorResponse
// @Router       /events [get]
func (s *EventService) List(c *fiber.Ctx) error {
	lp := helper.ParseListQuery(c)
	q := model.EventListQuery{
		Page:       lp.Page,
		Limit:      lp.Limit,
		Search:     lp.Search,
		CategoryID: int64(c.QueryInt("category_id", 0)),
		Status:     strings.TrimSpace(c.Query("status")),
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	events, total, err := s.eventRepo.FindAll(ctx, q)
	if err != nil {
		s.logger.Error("event list: gagal query events", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	if events == nil {
		events = []model.Event{}
	}

	totalPages := 0
	if q.Limit > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(q.Limit)))
	}

	meta := &model.Meta{
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      int(total),
		TotalPages: totalPages,
	}

	return helper.SuccessList(c, "daftar event berhasil diambil", events, meta)
}

// Get mengambil detail satu event beserta daftar tiket dan informasi penyelenggara
// @Summary      Detail event
// @Description  Mengambil informasi lengkap satu event beserta daftar jenis tiket dan sisa kuota
// @Tags         Events
// @Produce      json
// @Param        id   path      int  true  "ID Event"
// @Success      200  {object}  model.WebResponse{data=model.EventDetailResponse}
// @Failure      400  {object}  model.ErrorResponse
// @Failure      404  {object}  model.ErrorResponse
// @Failure      500  {object}  model.ErrorResponse
// @Router       /events/{id} [get]
func (s *EventService) Get(c *fiber.Ctx) error {
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.BadRequest("id event tidak valid")
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	event, err := s.eventRepo.FindByID(ctx, int64(id))
	if err != nil {
		s.logger.Error("event get: gagal query event", slog.String("error", err.Error()))
		return helper.Internal(err)
	}
	if event == nil {
		return helper.NotFound("event tidak ditemukan")
	}

	tickets, err := s.ticketTypeRepo.FindByEventID(ctx, event.ID)
	if err != nil {
		s.logger.Error("event get: gagal query ticket types", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	detail := model.EventDetailResponse{
		Event:       *event,
		TicketTypes: tickets,
	}

	return helper.Success(c, fiber.StatusOK, "detail event berhasil diambil", detail)
}

// Create membuat event baru oleh panitia atau admin
// @Summary      Buat event baru
// @Description  Membuat acara baru oleh panitia atau admin
// @Tags         Events
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      model.CreateEventRequest  true  "Data event baru"
// @Success      201   {object}  model.WebResponse{data=model.Event}
// @Failure      400   {object}  model.ErrorResponse
// @Failure      401   {object}  model.ErrorResponse
// @Failure      403   {object}  model.ErrorResponse
// @Failure      422   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
// @Router       /events [post]
func (s *EventService) Create(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int64)
	if !ok || userID <= 0 {
		return helper.Unauthorized("sesi pengguna tidak valid")
	}

	var req model.CreateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	req.Location = strings.TrimSpace(req.Location)

	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	if msg := ValidateEventDates(req.StartAt, req.EndAt); msg != "" {
		return helper.BadRequest(msg)
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	if err := s.ensureCategoryExists(ctx, req.CategoryID, "event create", "kategori yang dipilih tidak valid atau tidak ditemukan"); err != nil {
		return err
	}

	event := model.Event{
		OrganizerID: userID,
		CategoryID:  req.CategoryID,
		Title:       req.Title,
		Description: req.Description,
		Location:    req.Location,
		StartAt:     req.StartAt,
		EndAt:       req.EndAt,
		Status:      "published",
	}

	if err := s.eventRepo.Create(ctx, &event); err != nil {
		s.logger.Error("event create: gagal simpan", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	return helper.Created(c, "event berhasil dibuat", event, fmt.Sprintf("/api/v1/events/%d", event.ID))
}

// ensureCategoryExists memvalidasi keberadaan kategori sekaligus memisahkan error DB dari 400.
func (s *EventService) ensureCategoryExists(ctx context.Context, categoryID int64, op, notFoundMsg string) error {
	if s.catRepo == nil {
		return nil
	}
	cat, err := s.catRepo.FindByID(ctx, int(categoryID))
	if err != nil {
		s.logger.Error(op+": gagal cek kategori", slog.String("error", err.Error()))
		return helper.Internal(err)
	}
	if cat == nil {
		return helper.BadRequest(notFoundMsg)
	}
	return nil
}

// loadAuthorizedEvent memvalidasi :id event, kepemilikan user/admin, dan status modifikasi event.
func (s *EventService) loadAuthorizedEvent(ctx context.Context, c *fiber.Ctx, op string, checkModifiable bool) (*model.Event, error) {
	id, ok := helper.ParamID(c)
	if !ok {
		return nil, helper.BadRequest("id event tidak valid")
	}

	userID, _ := c.Locals("userID").(int64)
	userRole, _ := c.Locals("userRole").(string)

	event, err := s.eventRepo.FindByID(ctx, int64(id))
	if err != nil {
		s.logger.Error(op+": gagal query event", slog.String("error", err.Error()))
		return nil, helper.Internal(err)
	}
	if event == nil {
		return nil, helper.NotFound("event tidak ditemukan")
	}

	if msg := ValidateEventOwnership(event.OrganizerID, userID, userRole); msg != "" {
		return nil, helper.Forbidden(msg)
	}

	if checkModifiable {
		if msg := CanModifyEvent(event.Status); msg != "" {
			return nil, helper.BadRequest(msg)
		}
	}

	return event, nil
}

// loadAuthorizedTicket memvalidasi event berwenang beserta jenis tiket :ticket_id di dalamnya.
func (s *EventService) loadAuthorizedTicket(ctx context.Context, c *fiber.Ctx, op string) (*model.Event, *model.TicketType, error) {
	ticketID, ok := helper.ParamNamedID(c, "ticket_id")
	if !ok {
		if _, evOK := helper.ParamID(c); !evOK {
			return nil, nil, helper.BadRequest("id event tidak valid")
		}
		return nil, nil, helper.BadRequest("id tiket tidak valid")
	}

	event, err := s.loadAuthorizedEvent(ctx, c, op, true)
	if err != nil {
		return nil, nil, err
	}

	ticket, err := s.ticketTypeRepo.FindByID(ctx, int64(ticketID))
	if err != nil {
		s.logger.Error(op+": gagal query ticket", slog.String("error", err.Error()))
		return nil, nil, helper.Internal(err)
	}
	if ticket == nil || ticket.EventID != event.ID {
		return nil, nil, helper.NotFound("jenis tiket tidak ditemukan pada event ini")
	}

	return event, ticket, nil
}

// Update memperbarui data event oleh panitia penyelenggara atau admin
// @Summary      Update data event
// @Description  Memperbarui informasi event oleh panitia pemilik atau admin (status cancelled wajib lewat /cancel)
// @Tags         Events
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                       true  "ID Event"
// @Param        body  body      model.UpdateEventRequest  true  "Data pembaruan event"
// @Success      200   {object}  model.WebResponse{data=model.Event}
// @Failure      400   {object}  model.ErrorResponse
// @Failure      401   {object}  model.ErrorResponse
// @Failure      403   {object}  model.ErrorResponse
// @Failure      404   {object}  model.ErrorResponse
// @Failure      422   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
// @Router       /events/{id} [put]
func (s *EventService) Update(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	existing, err := s.loadAuthorizedEvent(ctx, c, "event update", true)
	if err != nil {
		return err
	}

	var req model.UpdateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}

	blankFields := map[string]string{}
	if trimmed, msg := TrimOptionalField(req.Title); msg != "" {
		blankFields["Title"] = msg
	} else {
		req.Title = trimmed
	}
	if trimmed, msg := TrimOptionalField(req.Location); msg != "" {
		blankFields["Location"] = msg
	} else {
		req.Location = trimmed
	}
	if len(blankFields) > 0 {
		return helper.Validation(blankFields)
	}
	req.Status = strings.TrimSpace(req.Status)

	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	if req.Title != "" {
		existing.Title = req.Title
	}
	if req.Description != nil {
		existing.Description = strings.TrimSpace(*req.Description)
	}
	if req.Location != "" {
		existing.Location = req.Location
	}
	if req.CategoryID > 0 {
		if err := s.ensureCategoryExists(ctx, req.CategoryID, "event update", "kategori tidak ditemukan"); err != nil {
			return err
		}
		existing.CategoryID = req.CategoryID
	}
	if req.StartAt != nil {
		existing.StartAt = *req.StartAt
	}
	if req.EndAt != nil {
		existing.EndAt = *req.EndAt
	}
	if req.Status != "" {
		if msg := ValidateEventUpdateStatus(req.Status); msg != "" {
			return helper.BadRequest(msg)
		}
		existing.Status = req.Status
	}

	if req.StartAt != nil {
		if msg := ValidateEventDates(existing.StartAt, existing.EndAt); msg != "" {
			return helper.BadRequest(msg)
		}
	} else if msg := ValidateEventDateRange(existing.StartAt, existing.EndAt); msg != "" {
		return helper.BadRequest(msg)
	}

	if err := s.eventRepo.Update(ctx, existing); err != nil {
		s.logger.Error("event update: gagal simpan", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	return helper.Success(c, fiber.StatusOK, "event berhasil diperbarui", existing)
}

// CreateTicket menambahkan jenis tiket pada event oleh panitia penyelenggara
// @Summary      Tambah jenis tiket event
// @Description  Menambahkan varian jenis tiket (Early Bird, VIP, dll.) ke suatu event
// @Tags         Ticket Types
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                            true  "ID Event"
// @Param        body  body      model.CreateTicketTypeRequest  true  "Data jenis tiket baru"
// @Success      201   {object}  model.WebResponse{data=model.TicketType}
// @Failure      400   {object}  model.ErrorResponse
// @Failure      401   {object}  model.ErrorResponse
// @Failure      403   {object}  model.ErrorResponse
// @Failure      404   {object}  model.ErrorResponse
// @Failure      409   {object}  model.ErrorResponse
// @Failure      422   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
// @Router       /events/{id}/tickets [post]
func (s *EventService) CreateTicket(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	event, err := s.loadAuthorizedEvent(ctx, c, "create ticket", true)
	if err != nil {
		return err
	}

	var req model.CreateTicketTypeRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)
	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	if msg := ValidateTicketPriceAndQuota(req.Price, req.Quota); msg != "" {
		return helper.BadRequest(msg)
	}

	existingTicket, err := s.ticketTypeRepo.FindByNameAndEventID(ctx, event.ID, req.Name)
	if err != nil {
		s.logger.Error("create ticket: gagal cek nama", slog.String("error", err.Error()))
		return helper.Internal(err)
	}
	if existingTicket != nil {
		return helper.Conflict("jenis tiket dengan nama tersebut sudah ada pada event ini")
	}

	ticket := model.TicketType{
		EventID: event.ID,
		Name:    req.Name,
		Price:   req.Price,
		Quota:   req.Quota,
		Sold:    0,
	}

	if err := s.ticketTypeRepo.Create(ctx, &ticket); err != nil {
		if errors.Is(err, repository.ErrTicketNameDuplicate) {
			return helper.Conflict(repository.ErrTicketNameDuplicate.Error())
		}
		s.logger.Error("create ticket: gagal simpan", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	ticket.AvailableSeats = ticket.Quota - ticket.Sold

	return helper.Created(c, "jenis tiket berhasil ditambahkan", ticket, fmt.Sprintf("/api/v1/events/%d/tickets", event.ID))
}

// ListTickets mengambil daftar jenis tiket yang tersedia di suatu event
// @Summary      Daftar jenis tiket event
// @Description  Mengambil seluruh jenis tiket beserta kuota, terjual, dan sisa kursi (available_seats)
// @Tags         Ticket Types
// @Produce      json
// @Param        id   path      int  true  "ID Event"
// @Success      200  {object}  model.WebResponse{data=[]model.TicketType}
// @Failure      400  {object}  model.ErrorResponse
// @Failure      404  {object}  model.ErrorResponse
// @Failure      500  {object}  model.ErrorResponse
// @Router       /events/{id}/tickets [get]
func (s *EventService) ListTickets(c *fiber.Ctx) error {
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.BadRequest("id event tidak valid")
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	event, err := s.eventRepo.FindByID(ctx, int64(id))
	if err != nil {
		s.logger.Error("list tickets: gagal query event", slog.String("error", err.Error()))
		return helper.Internal(err)
	}
	if event == nil {
		return helper.NotFound("event tidak ditemukan")
	}

	tickets, err := s.ticketTypeRepo.FindByEventID(ctx, int64(id))
	if err != nil {
		s.logger.Error("list tickets: gagal query ticket types", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	if tickets == nil {
		tickets = []model.TicketType{}
	}

	return helper.Success(c, fiber.StatusOK, "daftar jenis tiket berhasil diambil", tickets)
}

// UpdateTicket memperbarui jenis tiket pada event oleh panitia penyelenggara atau admin
// @Summary      Update jenis tiket event
// @Description  Memperbarui nama, harga, atau kuota jenis tiket (kuota baru tidak boleh kurang dari sold)
// @Tags         Ticket Types
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id         path      int                            true  "ID Event"
// @Param        ticket_id  path      int                            true  "ID Jenis Tiket"
// @Param        body       body      model.UpdateTicketTypeRequest  true  "Data pembaruan tiket"
// @Success      200        {object}  model.WebResponse{data=model.TicketType}
// @Failure      400        {object}  model.ErrorResponse
// @Failure      401        {object}  model.ErrorResponse
// @Failure      403        {object}  model.ErrorResponse
// @Failure      404        {object}  model.ErrorResponse
// @Failure      409        {object}  model.ErrorResponse
// @Failure      422        {object}  model.ErrorResponse
// @Failure      500        {object}  model.ErrorResponse
// @Router       /events/{id}/tickets/{ticket_id} [put]
func (s *EventService) UpdateTicket(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	event, ticket, err := s.loadAuthorizedTicket(ctx, c, "update ticket")
	if err != nil {
		return err
	}

	var req model.UpdateTicketTypeRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}

	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		req.Name = &trimmed
	}

	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}

	if req.Name != nil {
		name := *req.Name
		if !strings.EqualFold(name, ticket.Name) {
			existingTicket, err := s.ticketTypeRepo.FindByNameAndEventID(ctx, event.ID, name)
			if err != nil {
				s.logger.Error("update ticket: gagal cek nama", slog.String("error", err.Error()))
				return helper.Internal(err)
			}
			if existingTicket != nil {
				return helper.Conflict("jenis tiket dengan nama tersebut sudah ada pada event ini")
			}
			ticket.Name = name
		}
	}

	if req.Price != nil {
		ticket.Price = *req.Price
	}

	if req.Quota != nil {
		newQuota := *req.Quota
		if msg := ValidateUpdateTicketQuota(ticket.Sold, newQuota); msg != "" {
			return helper.BadRequest(msg)
		}
		ticket.Quota = newQuota
	}

	if err := s.ticketTypeRepo.Update(ctx, ticket); err != nil {
		if errors.Is(err, repository.ErrTicketNameDuplicate) {
			return helper.Conflict(repository.ErrTicketNameDuplicate.Error())
		}
		if errors.Is(err, repository.ErrTicketQuotaBelowSold) {
			return helper.BadRequest(repository.ErrTicketQuotaBelowSold.Error())
		}
		if errors.Is(err, repository.ErrTicketNotFound) {
			return helper.NotFound(repository.ErrTicketNotFound.Error())
		}
		s.logger.Error("update ticket: gagal update", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	ticket.AvailableSeats = ticket.Quota - ticket.Sold
	return helper.Success(c, fiber.StatusOK, "jenis tiket berhasil diperbarui", ticket)
}

// DeleteTicket menghapus jenis tiket pada event (hanya jika belum ada yang terjual)
// @Summary      Hapus jenis tiket event
// @Description  Menghapus jenis tiket dari suatu event selama jumlah terjual (sold) masih 0
// @Tags         Ticket Types
// @Produce      json
// @Security     BearerAuth
// @Param        id         path  int  true  "ID Event"
// @Param        ticket_id  path  int  true  "ID Jenis Tiket"
// @Success      204        "No Content"
// @Failure      400        {object}  model.ErrorResponse
// @Failure      401        {object}  model.ErrorResponse
// @Failure      403        {object}  model.ErrorResponse
// @Failure      404        {object}  model.ErrorResponse
// @Failure      500        {object}  model.ErrorResponse
// @Router       /events/{id}/tickets/{ticket_id} [delete]
func (s *EventService) DeleteTicket(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	_, ticket, err := s.loadAuthorizedTicket(ctx, c, "delete ticket")
	if err != nil {
		return err
	}

	if msg := ValidateDeleteTicketType(ticket.Sold); msg != "" {
		return helper.BadRequest(msg)
	}

	if err := s.ticketTypeRepo.Delete(ctx, ticket.ID); err != nil {
		if errors.Is(err, repository.ErrTicketInUse) {
			return helper.Conflict(repository.ErrTicketInUse.Error())
		}
		if errors.Is(err, repository.ErrTicketNotFound) {
			return helper.NotFound(repository.ErrTicketNotFound.Error())
		}
		s.logger.Error("delete ticket: gagal hapus", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	return helper.NoContent(c)
}

// Cancel membatalkan event oleh panitia penyelenggara atau admin
// @Summary      Batalkan event
// @Description  Membatalkan event oleh panitia penyelenggara atau admin dengan alasan opsional
// @Tags         Events
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                       true   "ID Event"
// @Param        body  body      model.CancelEventRequest  false  "Alasan pembatalan opsional"
// @Success      200   {object}  model.WebResponse{data=model.Event}
// @Failure      400   {object}  model.ErrorResponse
// @Failure      401   {object}  model.ErrorResponse
// @Failure      403   {object}  model.ErrorResponse
// @Failure      404   {object}  model.ErrorResponse
// @Failure      422   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
// @Router       /events/{id}/cancel [put]
func (s *EventService) Cancel(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	existing, err := s.loadAuthorizedEvent(ctx, c, "event cancel", false)
	if err != nil {
		return err
	}

	if msg := ValidateEventCancellation(existing.Status); msg != "" {
		return helper.BadRequest(msg)
	}

	var req model.CancelEventRequest
	if len(bytes.TrimSpace(c.Body())) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return helper.BadRequest("body JSON tidak valid")
		}
		if fields := helper.ValidateStruct(req); fields != nil {
			return helper.Validation(fields)
		}
	}

	if err := s.eventRepo.Cancel(ctx, existing.ID, req.Reason); err != nil {
		s.logger.Error("event cancel: gagal update status", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	existing.Status = "cancelled"
	now := time.Now()
	existing.CancelledAt = &now
	if trimmed := strings.TrimSpace(req.Reason); trimmed != "" {
		existing.CancellationReason = &trimmed
	}

	return helper.Success(c, fiber.StatusOK, "event berhasil dibatalkan", existing)
}
