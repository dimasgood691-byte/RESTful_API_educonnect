package handlers

import (
	"educonnect-api/models"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type ScheduleHandler struct {
	db *gorm.DB
}

func NewScheduleHandler(db *gorm.DB) *ScheduleHandler {
	return &ScheduleHandler{db: db}
}

type ScheduleInput struct {
	Day     string `json:"day"`
	Time    string `json:"time"`
	Subject string `json:"subject"`
	Teacher string `json:"teacher"`
	Room    string `json:"room"`
	Class   string `json:"class"`
}

func (h *ScheduleHandler) GetAll(c echo.Context) error {
	var schedules []models.Schedule
	query := h.db.Order("created_at ASC")

	classParam := strings.TrimSpace(c.QueryParam("class"))
	dayParam := strings.TrimSpace(c.QueryParam("day"))

	if classParam != "" {
		query = query.Where("class ILIKE ?", "%"+classParam+"%")
	}
	if dayParam != "" {
		query = query.Where("day ILIKE ?", dayParam)
	}

	if err := query.Find(&schedules).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil jadwal pelajaran"})
	}

	if (classParam != "" || dayParam != "") && len(schedules) == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Jadwal tidak ditemukan"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": schedules,
	})
}

func (h *ScheduleHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID jadwal tidak valid"})
	}

	var schedule models.Schedule
	if err := h.db.First(&schedule, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Jadwal tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil detail jadwal"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": schedule,
	})
}

func (h *ScheduleHandler) Create(c echo.Context) error {
	var input ScheduleInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	input.Day = strings.TrimSpace(input.Day)
	input.Time = strings.TrimSpace(input.Time)
	input.Subject = strings.TrimSpace(input.Subject)
	input.Teacher = strings.TrimSpace(input.Teacher)
	input.Room = strings.TrimSpace(input.Room)
	input.Class = strings.TrimSpace(input.Class)

	if input.Day == "" || input.Time == "" || input.Subject == "" || input.Teacher == "" || input.Room == "" || input.Class == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Field day, time, subject, teacher, room, dan class wajib diisi",
		})
	}

	schedule := models.Schedule{
		Day:     input.Day,
		Time:    input.Time,
		Subject: input.Subject,
		Teacher: input.Teacher,
		Room:    input.Room,
		Class:   input.Class,
	}

	if err := h.db.Create(&schedule).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan jadwal"})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Jadwal berhasil ditambahkan",
		"data":    schedule,
	})
}

func (h *ScheduleHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID jadwal tidak valid"})
	}

	var schedule models.Schedule
	if err := h.db.First(&schedule, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Jadwal tidak ditemukan"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal mencari jadwal"})
	}

	var input ScheduleInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
	}

	if v := strings.TrimSpace(input.Day); v != "" {
		schedule.Day = v
	}
	if v := strings.TrimSpace(input.Time); v != "" {
		schedule.Time = v
	}
	if v := strings.TrimSpace(input.Subject); v != "" {
		schedule.Subject = v
	}
	if v := strings.TrimSpace(input.Teacher); v != "" {
		schedule.Teacher = v
	}
	if v := strings.TrimSpace(input.Room); v != "" {
		schedule.Room = v
	}
	if v := strings.TrimSpace(input.Class); v != "" {
		schedule.Class = v
	}

	if err := h.db.Save(&schedule).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui jadwal"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Jadwal berhasil diperbarui",
		"data":    schedule,
	})
}

func (h *ScheduleHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID jadwal tidak valid"})
	}

	res := h.db.Delete(&models.Schedule{}, "id = ?", id)
	if res.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gagal menghapus jadwal"})
	}
	if res.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Jadwal tidak ditemukan"})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Jadwal berhasil dihapus"})
}
