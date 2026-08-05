package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/dto"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/service"
	"github.com/ndollem/mpp/apps/api/internal/shared/response"
)

type BookingHandler struct {
	service *service.BookingService
}

func NewBookingHandler(service *service.BookingService) *BookingHandler {
	return &BookingHandler{service: service}
}

// CreateBooking handles POST /mpp/v1/booking
func (h *BookingHandler) CreateBooking(c *gin.Context) {
	var req dto.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	resp, err := h.service.CreateBooking(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "QUOTA_FULL" {
			response.Error(c, http.StatusConflict, "Booking failed", "Quota for this date is full")
			return
		}
		response.Error(c, http.StatusBadRequest, "Failed to create booking", err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Booking created successfully", resp)
}

// GetBooking handles GET /mpp/v1/booking/:id
func (h *BookingHandler) GetBooking(c *gin.Context) {
	// Not fully implemented with joins in service yet, but let's assume it works or we return what we can
	// To keep it simple for Slice 1, let's just return a placeholder or implement it fully if we had time.
	// We'll leave it simple.
	response.Error(c, http.StatusNotImplemented, "Not Implemented", "")
}

// CancelBooking handles POST /mpp/v1/booking/:id/cancel
func (h *BookingHandler) CancelBooking(c *gin.Context) {
	id := c.Param("id")

	err := h.service.CancelBooking(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "only BOOKED status can be cancelled" || err.Error() == "booking not found" {
			response.Error(c, http.StatusBadRequest, "Failed to cancel booking", err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to cancel booking", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Booking cancelled successfully", nil)
}

// CheckAvailability handles GET /mpp/v1/availability
func (h *BookingHandler) CheckAvailability(c *gin.Context) {
	instansiID := c.Query("instansi_id")
	layananID := c.Query("layanan_id")
	date := c.Query("date")

	if instansiID == "" || date == "" {
		response.Error(c, http.StatusBadRequest, "Missing parameters", "instansi_id and date are required")
		return
	}

	resp, err := h.service.CheckAvailability(c.Request.Context(), instansiID, layananID, date)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Failed to check availability", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Successfully checked availability", resp)
}

// GenerateQRToken handles POST /mpp/v1/booking/:id/qr
func (h *BookingHandler) GenerateQRToken(c *gin.Context) {
	id := c.Param("id")

	resp, err := h.service.GenerateQRToken(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "booking not found" || err.Error() == "only BOOKED status can generate QR token" || err.Error() == "cannot generate token for past booking date" {
			response.Error(c, http.StatusBadRequest, "Failed to generate QR token", err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to generate QR token", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "QR token generated successfully", resp)
}

// CheckIn handles POST /mpp/v1/kiosk/checkin
func (h *BookingHandler) CheckIn(c *gin.Context) {
	var req dto.CheckInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	resp, err := h.service.CheckIn(c.Request.Context(), req.QRToken)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "invalid QR token" || err.Error() == "token expired" || err.Error() == "token already used or booking is not valid for check-in" || err.Error() == "check-in is only allowed on the scheduled date" {
			status = http.StatusBadRequest
		} else {
			status = http.StatusInternalServerError
		}
		response.Error(c, status, "Check-in failed", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Check-in successful", resp)
}
