package handlers

import (
	"educonnect-api/models"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type CalendarHandler struct {
	db *gorm.DB
}

func NewCalendarHandler(db *gorm.DB) *CalendarHandler {
	return &CalendarHandler{db: db}
}

type calendarRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Category    string     `json:"category"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	ClassName   string     `json:"class_name"`
}

func (h *CalendarHandler) GetAll(c echo.Context) error {
	var events []models.CalendarEvent
	q := h.db.Order("start_date ASC")

	if category := strings.TrimSpace(c.QueryParam("category")); category != "" && category != "all" {
		q = q.Where("category = ?", category)
	}

	if className := strings.TrimSpace(c.QueryParam("class_name")); className != "" {
		q = q.Where("class_name = ?", className)
	}

	if month := strings.TrimSpace(c.QueryParam("month")); month != "" {
		if parsed, err := time.Parse("2006-01", month); err == nil {
			start := time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, time.UTC)
			end := start.AddDate(0, 1, 0)
			q = q.Where("start_date >= ? AND start_date < ?", start, end)
		}
	}

	if err := q.Find(&events).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal mengambil data kalender"})
	}

	return c.JSON(http.StatusOK, echo.Map{"data": events})
}

func (h *CalendarHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "ID acara tidak valid"})
	}

	var event models.CalendarEvent
	if err := h.db.First(&event, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, echo.Map{"error": "Acara kalender tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal mengambil detail acara"})
	}

	return c.JSON(http.StatusOK, echo.Map{"data": event})
}

func (h *CalendarHandler) Create(c echo.Context) error {
	var req calendarRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Format request tidak valid"})
	}

	title := strings.TrimSpace(req.Title)
	if title == "" || req.StartDate.IsZero() {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Title dan start_date wajib diisi"})
	}

	userID, ok := c.Get("user_id").(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "User tidak terautentikasi"})
	}

	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "academic"
	}

	event := models.CalendarEvent{
		Title:       title,
		Description: strings.TrimSpace(req.Description),
		Category:    category,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		ClassName:   strings.TrimSpace(req.ClassName),
		CreatedBy:   userID,
	}

	if err := h.db.Create(&event).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal menyimpan acara kalender"})
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Acara kalender berhasil dibuat",
		"data":    event,
	})
}

func (h *CalendarHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "ID acara tidak valid"})
	}

	var event models.CalendarEvent
	if err := h.db.First(&event, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, echo.Map{"error": "Acara kalender tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal mengambil data acara"})
	}

	var req calendarRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Format request tidak valid"})
	}

	if title := strings.TrimSpace(req.Title); title != "" {
		event.Title = title
	}
	event.Description = strings.TrimSpace(req.Description)
	if cat := strings.TrimSpace(req.Category); cat != "" {
		event.Category = cat
	}
	if !req.StartDate.IsZero() {
		event.StartDate = req.StartDate
	}
	event.EndDate = req.EndDate
	event.ClassName = strings.TrimSpace(req.ClassName)

	if err := h.db.Save(&event).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal memperbarui acara kalender"})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "Acara kalender berhasil diperbarui",
		"data":    event,
	})
}

func (h *CalendarHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "ID acara tidak valid"})
	}

	res := h.db.Delete(&models.CalendarEvent{}, "id = ?", id)
	if res.Error != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Gagal menghapus acara kalender"})
	}
	if res.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Acara kalender tidak ditemukan"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Acara kalender berhasil dihapus"})
}
