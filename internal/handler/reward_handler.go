package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shreyanshjain7174/stocky/internal/model"
	"github.com/shreyanshjain7174/stocky/internal/service"
	"github.com/sirupsen/logrus"
)

// RewardHandler handles reward-related HTTP requests
type RewardHandler struct {
	rewardService *service.RewardService
}

// NewRewardHandler creates a new RewardHandler
func NewRewardHandler(rewardService *service.RewardService) *RewardHandler {
	return &RewardHandler{
		rewardService: rewardService,
	}
}

// CreateReward handles POST /api/v1/reward
// Records that a user has been rewarded X shares of a stock at current market price
func (h *RewardHandler) CreateReward(c *gin.Context) {
	var req model.RewardRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logrus.WithError(err).Warn("Invalid request body")
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request body",
			Details: err.Error(),
		})
		return
	}

	response, err := h.rewardService.CreateReward(&req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, response)
}

// handleError handles service errors and returns appropriate HTTP responses
func (h *RewardHandler) handleError(c *gin.Context, err error) {
	logrus.WithError(err).Error("Service error")

	switch {
	case errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error: "User not found",
		})
	case errors.Is(err, service.ErrStockNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error: "Stock symbol not found or inactive",
		})
	case errors.Is(err, service.ErrInvalidQuantity):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Quantity must be greater than zero",
		})
	case errors.Is(err, service.ErrInvalidReason):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid reward reason. Must be one of: ONBOARDING, REFERRAL, MILESTONE, TRADING, BONUS",
		})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "Internal server error",
		})
	}
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}
