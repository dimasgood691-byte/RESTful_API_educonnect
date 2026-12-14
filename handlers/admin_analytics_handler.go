package handlers

import (
	"math"
	"net/http"
	"strconv"
	"time"

	"educonnect-api/models"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

const loginParticipationTimezone = "Asia/Jakarta"

type AdminAnalyticsHandler struct {
	DB *gorm.DB
}

type dailyLoginCount struct {
	Date        time.Time `gorm:"column:login_date"`
	ActiveUsers int64     `gorm:"column:active_users"`
}

type DailyLoginParticipation struct {
	Date        string  `json:"date"`
	Label       string  `json:"label"`
	ActiveUsers int64   `json:"active_users"`
	TotalUsers  int64   `json:"total_users"`
	Percentage  float64 `json:"percentage"`
}

func NewAdminAnalyticsHandler(db *gorm.DB) *AdminAnalyticsHandler {
	return &AdminAnalyticsHandler{DB: db}
}

func buildDailyLoginParticipation(
	startDate time.Time,
	days int,
	totalUsers int64,
	activeByDate map[string]int64,
) []DailyLoginParticipation {
	dayLabels := [...]string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"}
	participation := make([]DailyLoginParticipation, 0, days)

	for offset := 0; offset < days; offset++ {
		date := startDate.AddDate(0, 0, offset)
		activeUsers := activeByDate[date.Format("2006-01-02")]
		percentage := 0.0
		if totalUsers > 0 {
			percentage = math.Round(float64(activeUsers)/float64(totalUsers)*1000) / 10
		}

		participation = append(participation, DailyLoginParticipation{
			Date:        date.Format("2006-01-02"),
			Label:       dayLabels[date.Weekday()],
			ActiveUsers: activeUsers,
			TotalUsers:  totalUsers,
			Percentage:  percentage,
		})
	}

	return participation
}

func (h *AdminAnalyticsHandler) GetLoginParticipation(c echo.Context) error {
	days := 7
	if rawDays := c.QueryParam("days"); rawDays != "" {
		parsedDays, err := strconv.Atoi(rawDays)
		if err != nil || parsedDays < 1 || parsedDays > 31 {
			return c.JSON(http.StatusBadRequest, echo.Map{
				"error": "Parameter days harus berupa angka antara 1 dan 31",
			})
		}
		days = parsedDays
	}

	location, err := time.LoadLocation(loginParticipationTimezone)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Zona waktu statistik tidak tersedia",
		})
	}
	now := time.Now().In(location)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	startDate := today.AddDate(0, 0, -(days - 1))
	endDate := today.AddDate(0, 0, 1)

	roles := []models.Role{models.RoleStudent, models.RoleTeacher}
	statuses := []string{"active", "aktif"}
	var totalUsers int64
	if err := h.DB.Model(&models.User{}).
		Where("role IN ?", roles).
		Where("LOWER(status) IN ?", statuses).
		Count(&totalUsers).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Gagal menghitung jumlah akun aktif",
		})
	}

	var counts []dailyLoginCount
	err = h.DB.Raw(`
		SELECT DATE(login_events.created_at AT TIME ZONE 'Asia/Jakarta') AS login_date,
		       COUNT(DISTINCT login_events.user_id) AS active_users
		FROM login_events
		JOIN users ON users.id = login_events.user_id
		WHERE login_events.created_at >= ?
		  AND login_events.created_at < ?
		  AND users.role IN ?
		  AND LOWER(users.status) IN ?
		GROUP BY login_date
	`, startDate, endDate, roles, statuses).Scan(&counts).Error
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Gagal mengambil statistik login harian",
		})
	}

	activeByDate := make(map[string]int64, len(counts))
	for _, count := range counts {
		activeByDate[count.Date.Format("2006-01-02")] = count.ActiveUsers
	}

	return c.JSON(http.StatusOK, echo.Map{
		"data": echo.Map{
			"days":        buildDailyLoginParticipation(startDate, days, totalUsers, activeByDate),
			"total_users": totalUsers,
			"timezone":    loginParticipationTimezone,
		},
	})
}
