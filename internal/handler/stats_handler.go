package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shreyanshjain7174/stocky/internal/service"
	"github.com/sirupsen/logrus"
)

// StatsHandler handles stats-related HTTP requests
type StatsHandler struct {
	portfolioService *service.PortfolioService
}

// NewStatsHandler creates a new StatsHandler
func NewStatsHandler(portfolioService *service.PortfolioService) *StatsHandler {
	return &StatsHandler{
		portfolioService: portfolioService,
	}
}

// GetStats handles GET /stats/:userId
// @Summary Get portfolio statistics
// @Description Return total shares rewarded today and current portfolio value
// @Tags stats
// @Produce json
// @Param userId path string true "User ID"
// @Success 200 {object} model.StatsResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /stats/{userId} [get]
func (h *StatsHandler) GetStats(c *gin.Context) {
	userID := c.Param("userId")

	if userID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "User ID is required",
		})
		return
	}

	response, err := h.portfolioService.GetStats(userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

// handleError handles service errors and returns appropriate HTTP responses
func (h *StatsHandler) handleError(c *gin.Context, err error) {
	logrus.WithError(err).Error("Stats service error")

	switch {
	case errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error: "User not found",
		})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "Internal server error",
		})
	}
}
