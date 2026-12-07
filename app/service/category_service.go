package service

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"

	"tiket-in-backend/app/model"
	"tiket-in-backend/app/repository"
	"tiket-in-backend/helper"
)

type CategoryService struct {
	catRepo *repository.CategoryRepository
	logger  *slog.Logger
}

func NewCategoryService(
	catRepo *repository.CategoryRepository,
	logger *slog.Logger,
) *CategoryService {
	return &CategoryService{
		catRepo: catRepo,
		logger:  logger,
	}
}

// @Summary      Tambah kategori (admin)
// @Tags         Categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      model.CategoryRequest  true  "Nama kategori"
// @Success      201      {object}  model.WebResponse{data=model.Category}
// @Failure      400      {object}  model.ErrorResponse  "Body JSON tidak valid"
// @Failure      401      {object}  model.ErrorResponse  "Token tidak valid"
// @Failure      403      {object}  model.ErrorResponse  "Bukan admin"
// @Failure      409      {object}  model.ErrorResponse  "Nama kategori sudah digunakan"
// @Failure      415      {object}  model.ErrorResponse  "Content-Type harus application/json"
// @Failure      422      {object}  model.ErrorResponse  "Validasi gagal"
// @Router       /categories [post]
func (s *CategoryService) Create(c *fiber.Ctx) error {
	var req model.CategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)

	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}
	if msg := ValidateCategoryName(req.Name); msg != "" {
		return helper.Validation(map[string]string{"name": msg})
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	exists, err := s.catRepo.ExistsByName(ctx, req.Name, 0)
	if errors.Is(err, repository.ErrCategoryNameDuplicate) {
		return helper.Conflict("nama kategori sudah digunakan")
	}
	if err != nil {
		s.logger.Error("category create: gagal cek nama", slog.String("error", err.Error()))
		return helper.Internal(err)
	}
	if exists {
		return helper.Conflict("nama kategori sudah digunakan")
	}

	cat := &model.Category{Name: req.Name}
	if err := s.catRepo.Create(ctx, cat); err != nil {
		s.logger.Error("category create: gagal simpan", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	return helper.Created(c, "kategori berhasil dibuat", cat, fmt.Sprintf("/api/v1/categories/%d", cat.ID))
}

// @Summary      Daftar kategori event
// @Description  Publik. Mendukung pencarian, pengurutan, dan pagination.
// @Tags         Categories
// @Produce      json
// @Param        page    query     int     false  "Nomor halaman"           default(1)
// @Param        limit   query     int     false  "Jumlah data per halaman" default(10)
// @Param        search  query     string  false  "Kata kunci nama kategori"
// @Param        sort    query     string  false  "Kolom pengurutan"        Enums(id, name)
// @Param        order   query     string  false  "Arah pengurutan"         Enums(asc, desc)
// @Success      200     {object}  model.WebResponse{data=[]model.Category,meta=model.Meta}
// @Failure      500     {object}  model.ErrorResponse
// @Router       /categories [get]
func (s *CategoryService) List(c *fiber.Ctx) error {
	q := helper.ParseListQuery(c)

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	categories, total, err := s.catRepo.FindAll(ctx, q)
	if err != nil {
		s.logger.Error("category list: gagal ambil data", slog.String("error", err.Error()))
		return helper.Internal(err)
	}

	if categories == nil {
		categories = []model.Category{}
	}

	totalPages := total / q.Limit
	if total%q.Limit != 0 {
		totalPages++
	}

	return helper.SuccessList(c, "daftar kategori berhasil diambil", categories, &model.Meta{
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: totalPages,
	})
}

// @Summary      Ubah kategori (admin)
// @Tags         Categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      int                    true  "ID kategori"
// @Param        request  body      model.CategoryRequest  true  "Nama kategori baru"
// @Success      200      {object}  model.WebResponse{data=model.Category}
// @Failure      400      {object}  model.ErrorResponse  "ID atau body tidak valid"
// @Failure      401      {object}  model.ErrorResponse  "Token tidak valid"
// @Failure      403      {object}  model.ErrorResponse  "Bukan admin"
// @Failure      404      {object}  model.ErrorResponse  "Kategori tidak ditemukan"
// @Failure      409      {object}  model.ErrorResponse  "Nama kategori sudah digunakan"
// @Failure      415      {object}  model.ErrorResponse  "Content-Type harus application/json"
// @Failure      422      {object}  model.ErrorResponse  "Validasi gagal"
// @Router       /categories/{id} [put]
func (s *CategoryService) Update(c *fiber.Ctx) error {
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.BadRequest("ID kategori tidak valid")
	}

	var req model.CategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body JSON tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)

	if fields := helper.ValidateStruct(req); fields != nil {
		return helper.Validation(fields)
	}
	if msg := ValidateCategoryName(req.Name); msg != "" {
		return helper.Validation(map[string]string{"name": msg})
	}
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	exists, err := s.catRepo.ExistsByName(ctx, req.Name, id)
	if err != nil {
		s.logger.Error("category update: gagal cek nama", slog.String("error", err.Error()))
		return helper.Internal(err)
	}
	if exists {
		return helper.Conflict("nama kategori sudah digunakan")
	}

	cat, err := s.catRepo.Update(ctx, id, req.Name)
	if errors.Is(err, repository.ErrCategoryNameDuplicate) {
		return helper.Conflict("nama kategori sudah digunakan")
	}
	if err != nil {
		s.logger.Error("category update: gagal update", slog.String("error", err.Error()))
		return helper.Internal(err)
	}
	if cat == nil {
		return helper.NotFound("kategori tidak ditemukan")
	}

	return helper.Success(c, fiber.StatusOK, "kategori berhasil diperbarui", cat)
}

// @Summary      Hapus kategori (admin)
// @Description  Kategori yang masih dipakai oleh event tidak dapat dihapus.
// @Tags         Categories
// @Security     BearerAuth
// @Param        id   path  int  true  "ID kategori"
// @Success      204  "Kategori berhasil dihapus"
// @Failure      400  {object}  model.ErrorResponse  "ID tidak valid"
// @Failure      401  {object}  model.ErrorResponse  "Token tidak valid"
// @Failure      403  {object}  model.ErrorResponse  "Bukan admin"
// @Failure      404  {object}  model.ErrorResponse  "Kategori tidak ditemukan"
// @Failure      409  {object}  model.ErrorResponse  "Kategori masih digunakan oleh event"
// @Router       /categories/{id} [delete]
func (s *CategoryService) Delete(c *fiber.Ctx) error {
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.BadRequest("ID kategori tidak valid")
	}

	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	if err := s.catRepo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return helper.NotFound("kategori tidak ditemukan")
		}
		if errors.Is(err, repository.ErrCategoryInUse) {
			return helper.Conflict("kategori masih digunakan oleh event")
		}
		s.logger.Error("category delete: gagal hapus", slog.String("error", err.Error()))
		return helper.Internal(err)
	}
	return helper.NoContent(c)
}
