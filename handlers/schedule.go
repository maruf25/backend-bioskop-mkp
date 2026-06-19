package handlers

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"bioskop-backend/models"
	"bioskop-backend/repositories"

	"github.com/gin-gonic/gin"
)

type ScheduleHandler struct {
	scheduleRepo  *repositories.ScheduleRepository
	seatPriceRepo *repositories.SeatPriceRepository
	movieRepo     *repositories.MovieRepository
	seatTypeRepo  *repositories.SeatTypeRepository
}

func NewScheduleHandler() *ScheduleHandler {
	return &ScheduleHandler{
		scheduleRepo:  repositories.NewScheduleRepository(),
		seatPriceRepo: repositories.NewSeatPriceRepository(),
		movieRepo:     repositories.NewMovieRepository(),
		seatTypeRepo:  repositories.NewSeatTypeRepository(),
	}
}

// ==================== REQUEST ====================

type PreviewScheduleRequest struct {
	MovieID       uint              `json:"movie_id" binding:"required"`
	ShowDateStart string            `json:"show_date_start" binding:"required"`
	ShowDateEnd   string            `json:"show_date_end" binding:"required"`
	Schedules     []StudioTimeInput `json:"schedules" binding:"required"`
}

type StudioTimeInput struct {
	StudioID uint     `json:"studio_id" binding:"required"`
	Times    []string `json:"times" binding:"required"`
}

type CreateScheduleRequest struct {
	Schedules []ScheduleInput `json:"schedules" binding:"required"`
}

type ScheduleInput struct {
	MovieID  uint             `json:"movie_id" binding:"required"`
	StudioID uint             `json:"studio_id" binding:"required"`
	ShowDate string           `json:"show_date" binding:"required"`
	ShowTime string           `json:"show_time" binding:"required"`
	Prices   []SeatPriceInput `json:"prices" binding:"required"`
}

type UpdateScheduleInput struct {
	MovieID  uint             `json:"movie_id" binding:"required"`
	StudioID uint             `json:"studio_id" binding:"required"`
	ShowDate string           `json:"show_date" binding:"required"`
	ShowTime string           `json:"show_time" binding:"required"`
	Prices   []SeatPriceInput `json:"prices"`
}

type SeatPriceInput struct {
	SeatTypeID uint    `json:"seat_type_id" binding:"required"`
	Price      float64 `json:"price" binding:"required"`
}

// ==================== RESPONSE ====================

type ScheduleResponse struct {
	ID       uint                `json:"id,omitempty"`
	MovieID  uint                `json:"movie_id"`
	StudioID uint                `json:"studio_id"`
	ShowDate string              `json:"show_date"`
	ShowTime string              `json:"show_time"`
	EndShow  string              `json:"end_show"`
	EndTime  string              `json:"end_time"`
	Prices   []SeatPriceResponse `json:"prices,omitempty"`
	Status   string              `json:"status"`
	Reason   string              `json:"reason,omitempty"`
}

type SeatPriceResponse struct {
	SeatTypeID uint    `json:"seat_type_id"`
	SeatType   string  `json:"seat_type,omitempty"`
	Price      float64 `json:"price"`
}

type PreviewScheduleResponse struct {
	MovieID   uint               `json:"movie_id"`
	Total     int                `json:"total"`
	Schedules []ScheduleResponse `json:"schedules"`
}

type CreateScheduleResponse struct {
	Success []ScheduleResponse `json:"success"`
	Failed  []ScheduleResponse `json:"failed"`
}

// ==================== HANDLERS ====================

func (h *ScheduleHandler) PreviewSchedule(c *gin.Context) {
	var req PreviewScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	movie, err := h.movieRepo.FindByID(req.MovieID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Film tidak ditemukan"})
		return
	}

	startDate, err := time.Parse("2006-01-02", req.ShowDateStart)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal mulai salah"})
		return
	}

	endDate, err := time.Parse("2006-01-02", req.ShowDateEnd)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal selesai salah"})
		return
	}

	seatTypes, _ := h.seatTypeRepo.FindAll()

	var allSchedules []ScheduleResponse

	currentDate := startDate
	for !currentDate.After(endDate) {
		dateStr := currentDate.Format("2006-01-02")

		for _, st := range req.Schedules {
			for _, timeStr := range st.Times {
				showDateTime, _ := parseShowDateTime(dateStr, timeStr)
				endShowDateTime := calculateEndShowTime(showDateTime, movie.DurationMinutes)
				endTimeStr := calculateEndTimeStr(timeStr, movie.DurationMinutes)

				var prices []SeatPriceResponse
				for _, seatType := range seatTypes {
					prices = append(prices, SeatPriceResponse{
						SeatTypeID: seatType.ID,
						SeatType:   seatType.Name,
						Price:      seatType.DefaultPrice,
					})
				}

				allSchedules = append(allSchedules, ScheduleResponse{
					MovieID:  req.MovieID,
					StudioID: st.StudioID,
					ShowDate: dateStr,
					ShowTime: timeStr,
					EndShow:  formatShowDateTime(endShowDateTime),
					EndTime:  endTimeStr,
					Prices:   prices,
					Status:   "valid",
				})
			}
		}

		currentDate = currentDate.AddDate(0, 0, 1)
	}

	checkConflicts(&allSchedules, movie.DurationMinutes)
	sortSchedules(&allSchedules)

	c.JSON(http.StatusOK, PreviewScheduleResponse{
		MovieID:   req.MovieID,
		Total:     len(allSchedules),
		Schedules: allSchedules,
	})
}

// CreateSchedules — validate semua dulu, lalu bulk insert
func (h *ScheduleHandler) CreateSchedules(c *gin.Context) {
	var req CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parallel slices — index sama
	var validSchedules []models.Schedule
	var validInputs []ScheduleInput
	var validMovies []models.Movie
	var failed []ScheduleResponse

	// ===== PHASE 1: Validate semua =====
	for _, input := range req.Schedules {
		movie, err := h.movieRepo.FindByID(input.MovieID)
		if err != nil {
			failed = append(failed, ScheduleResponse{
				MovieID:  input.MovieID,
				StudioID: input.StudioID,
				ShowDate: input.ShowDate,
				ShowTime: input.ShowTime,
				Status:   "error",
				Reason:   "Film tidak ditemukan",
			})
			continue
		}

		showDateTime, err := parseShowDateTime(input.ShowDate, input.ShowTime)
		if err != nil {
			failed = append(failed, ScheduleResponse{
				MovieID:  input.MovieID,
				StudioID: input.StudioID,
				ShowDate: input.ShowDate,
				ShowTime: input.ShowTime,
				Status:   "error",
				Reason:   "Format tanggal/jam salah",
			})
			continue
		}
		endShowDateTime := calculateEndShowTime(showDateTime, movie.DurationMinutes)

		count, _ := h.scheduleRepo.FindConflicting(
			input.StudioID, showDateTime, endShowDateTime, 0,
		)
		if count > 0 {
			failed = append(failed, ScheduleResponse{
				MovieID:  input.MovieID,
				StudioID: input.StudioID,
				ShowDate: input.ShowDate,
				ShowTime: input.ShowTime,
				Status:   "conflict",
				Reason:   "Konflik dengan jadwal yang sudah ada",
			})
			continue
		}

		validSchedules = append(validSchedules, models.Schedule{
			MovieID:  input.MovieID,
			StudioID: input.StudioID,
			ShowTime: showDateTime,
			EndShow:  endShowDateTime,
			Status:   "active",
		})
		validInputs = append(validInputs, input)
		validMovies = append(validMovies, *movie)
	}

	// ===== PHASE 2: Bulk insert schedules =====
	if len(validSchedules) > 0 {
		h.scheduleRepo.CreateBatch(validSchedules)
	}

	// ===== PHASE 3: Bulk insert seat prices =====
	var allPrices []models.SchedulePrice
	for i := range validSchedules {
		for _, priceInput := range validInputs[i].Prices {
			allPrices = append(allPrices, models.SchedulePrice{
				ScheduleID: validSchedules[i].ID,
				SeatTypeID: priceInput.SeatTypeID,
				Price:      priceInput.Price,
			})
		}
	}
	if len(allPrices) > 0 {
		h.seatPriceRepo.CreateBatch(allPrices)
	}

	// ===== PHASE 4: Build success response =====
	var success []ScheduleResponse
	for i := range validSchedules {
		endShowDateTime := calculateEndShowTime(validSchedules[i].ShowTime, validMovies[i].DurationMinutes)
		endTimeStr := calculateEndTimeStr(validInputs[i].ShowTime, validMovies[i].DurationMinutes)

		var prices []SeatPriceResponse
		for _, priceInput := range validInputs[i].Prices {
			prices = append(prices, SeatPriceResponse{
				SeatTypeID: priceInput.SeatTypeID,
				Price:      priceInput.Price,
			})
		}

		success = append(success, ScheduleResponse{
			ID:       validSchedules[i].ID,
			MovieID:  validSchedules[i].MovieID,
			StudioID: validSchedules[i].StudioID,
			ShowDate: validInputs[i].ShowDate,
			ShowTime: validInputs[i].ShowTime,
			EndShow:  formatShowDateTime(endShowDateTime),
			EndTime:  endTimeStr,
			Prices:   prices,
			Status:   "valid",
		})
	}

	// ===== PHASE 5: Determine HTTP status =====
	statusCode := http.StatusOK

	if len(success) == 0 && len(failed) > 0 {
		// Cek apakah semua failed karena conflict
		allConflict := true
		for _, f := range failed {
			if f.Status != "conflict" {
				allConflict = false
				break
			}
		}

		if allConflict {
			statusCode = http.StatusConflict // 409
		} else {
			statusCode = http.StatusBadRequest // 400
		}
	} else if len(success) > 0 && len(failed) == 0 {
		statusCode = http.StatusCreated // 201
	} else {
		statusCode = http.StatusOK // 200 partial success
	}

	c.JSON(statusCode, CreateScheduleResponse{
		Success: success,
		Failed:  failed,
	})
}

// UpdateSchedule — only allow if no bookings yet
func (h *ScheduleHandler) UpdateSchedule(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID schedule tidak valid"})
		return
	}

	// Cek apakah sudah ada transaksi
	hasBookings, _ := h.scheduleRepo.HasBookings(uint(id))
	if hasBookings {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Tidak bisa edit schedule, sudah ada transaksi booking",
		})
		return
	}

	var input UpdateScheduleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Cek movie ada
	movie, err := h.movieRepo.FindByID(input.MovieID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Film tidak ditemukan"})
		return
	}

	// Parse date+time
	showDateTime, err := parseShowDateTime(input.ShowDate, input.ShowTime)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format tanggal/jam salah"})
		return
	}

	endShowDateTime := calculateEndShowTime(showDateTime, movie.DurationMinutes)

	// Cek conflict (exclude ID sendiri)
	count, _ := h.scheduleRepo.FindConflicting(
		input.StudioID, showDateTime, endShowDateTime, uint(id),
	)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Konflik dengan jadwal yang sudah ada",
		})
		return
	}

	// Update schedule
	schedule := models.Schedule{
		ID:       uint(id),
		MovieID:  input.MovieID,
		StudioID: input.StudioID,
		ShowTime: showDateTime,
		EndShow:  endShowDateTime,
		Status:   "active",
	}
	if err := h.scheduleRepo.Update(&schedule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update schedule"})
		return
	}

	// Update prices jika ada
	if len(input.Prices) > 0 {
		h.seatPriceRepo.DeleteByScheduleID(uint(id))
		var prices []models.SchedulePrice
		for _, priceInput := range input.Prices {
			prices = append(prices, models.SchedulePrice{
				ScheduleID: uint(id),
				SeatTypeID: priceInput.SeatTypeID,
				Price:      priceInput.Price,
			})
		}
		h.seatPriceRepo.CreateBatch(prices)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Schedule updated",
	})
}

// DeleteSchedule — only allow if no bookings yet
func (h *ScheduleHandler) DeleteSchedule(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID schedule tidak valid"})
		return
	}

	// Cek apakah sudah ada transaksi
	hasBookings, _ := h.scheduleRepo.HasBookings(uint(id))
	if hasBookings {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Tidak bisa delete schedule, sudah ada transaksi booking",
		})
		return
	}

	if err := h.scheduleRepo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal delete schedule"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Schedule deleted",
	})
}

// ==================== HELPERS ====================

func calculateEndTimeStr(startTime string, duration int) string {
	parts := strings.Split(startTime, ":")
	if len(parts) != 2 {
		return startTime
	}
	hour, _ := strconv.Atoi(parts[0])
	min, _ := strconv.Atoi(parts[1])
	totalMin := hour*60 + min + duration
	newHour := totalMin / 60
	newMin := totalMin % 60
	if newHour >= 24 {
		newHour -= 24
	}
	return fmt.Sprintf("%02d:%02d", newHour, newMin)
}

func parseShowDateTime(showDate, showTime string) (time.Time, error) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*60*60)
	}

	return time.ParseInLocation("2006-01-02 15:04", showDate+" "+showTime, loc)
}

func checkConflicts(schedules *[]ScheduleResponse, duration int) {
	cleanupTime := 30

	for i := range *schedules {
		for j := range *schedules {
			if i >= j {
				continue
			}

			s1 := &(*schedules)[i]
			s2 := &(*schedules)[j]

			if s1.StudioID != s2.StudioID || s1.ShowDate != s2.ShowDate {
				continue
			}

			if hasOverlap(s1.ShowTime, s2.ShowTime, duration, cleanupTime) {
				if s1.Status != "conflict" {
					s1.Status = "conflict"
					s1.Reason = fmt.Sprintf("Konflik dengan jam %s", s2.ShowTime)
				}
				if s2.Status != "conflict" {
					s2.Status = "conflict"
					s2.Reason = fmt.Sprintf("Konflik dengan jam %s", s1.ShowTime)
				}
			}
		}
	}
}

func hasOverlap(time1, time2 string, duration, cleanup int) bool {
	t1, _ := time.Parse("15:04", time1)
	t2, _ := time.Parse("15:04", time2)

	end1 := t1.Add(time.Duration(duration+cleanup) * time.Minute)
	end2 := t2.Add(time.Duration(duration+cleanup) * time.Minute)

	return t1.Before(end2) && t2.Before(end1)
}

func sortSchedules(schedules *[]ScheduleResponse) {
	sort.Slice(*schedules, func(i, j int) bool {
		if (*schedules)[i].ShowDate != (*schedules)[j].ShowDate {
			return (*schedules)[i].ShowDate < (*schedules)[j].ShowDate
		}
		if (*schedules)[i].StudioID != (*schedules)[j].StudioID {
			return (*schedules)[i].StudioID < (*schedules)[j].StudioID
		}
		return (*schedules)[i].ShowTime < (*schedules)[j].ShowTime
	})
}

func calculateEndShowTime(showTime time.Time, duration int) time.Time {
	return showTime.Add(time.Duration(duration) * time.Minute)
}

func formatShowDateTime(t time.Time) string {
	return t.Format("02 Jan 2006 15:04")
}
