package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/dto"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/service"
	"github.com/ndollem/mpp/apps/api/internal/shared/response"
)

type LoketHandler struct {
	service *service.LoketService
}

func NewLoketHandler(service *service.LoketService) *LoketHandler {
	return &LoketHandler{service: service}
}

// CallNext handles POST /mpp/v1/loket/call
func (h *LoketHandler) CallNext(c *gin.Context) {
	var req dto.CallNextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	resp, err := h.service.CallNext(c.Request.Context(), req.LoketID)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "no one is waiting" || err.Error() == "loket not found or inactive" {
			status = http.StatusBadRequest
		} else {
			status = http.StatusInternalServerError
		}
		response.Error(c, status, "Failed to call next antrian", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Successfully called next antrian", resp)
}

// Finish handles POST /mpp/v1/loket/finish
func (h *LoketHandler) Finish(c *gin.Context) {
	var req dto.FinishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request payload", err.Error())
		return
	}

	err := h.service.Finish(c.Request.Context(), req)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "serving session not found" || err.Error() == "session is already finished" || err.Error() == "invalid outcome" {
			status = http.StatusBadRequest
		} else {
			status = http.StatusInternalServerError
		}
		response.Error(c, status, "Failed to finish serving session", err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Serving session finished successfully", nil)
}

// GetActiveCalls handles GET /mpp/v1/loket/active-calls
func (h *LoketHandler) GetActiveCalls(c *gin.Context) {
	resp, err := h.service.GetActiveCalls(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to retrieve active calls", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Successfully retrieved active calls", resp)
}
