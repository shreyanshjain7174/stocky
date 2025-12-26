package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shreyanshjain7174/stocky/internal/service"
	"github.com/sirupsen/logrus"
)

// PortfolioHandler handles portfolio-related HTTP requests
type PortfolioHandler struct {
	portfolioService *service.PortfolioService
}

// NewPortfolioHandler creates a new PortfolioHandler
func NewPortfolioHandler(portfolioService *service.PortfolioService) *PortfolioHandler {
	return &PortfolioHandler{
		portfolioService: portfolioService,
	}
}

// GetTodayStocks handles GET /today-stocks/:userId
// @Summary Get today's stock rewards
// @Description Return all stock rewards for the user for today
// @Tags portfolio
// @Produce json
// @Param userId path string true "User ID"
// @Success 200 {object} model.TodayStocksResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /today-stocks/{userId} [get]
func (h *PortfolioHandler) GetTodayStocks(c *gin.Context) {
	userID := c.Param("userId")

	if userID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "User ID is required",
		})
		return
	}

	response, err := h.portfolioService.GetTodayStocks(userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetHistoricalINR handles GET /historical-inr/:userId
// @Summary Get historical INR values
// @Description Return the INR value of the user's stock rewards for all past days
// @Tags portfolio
// @Produce json
// @Param userId path string true "User ID"
// @Success 200 {object} model.HistoricalINRResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /historical-inr/{userId} [get]
func (h *PortfolioHandler) GetHistoricalINR(c *gin.Context) {
	userID := c.Param("userId")

	if userID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "User ID is required",
		})
		return
	}

	response, err := h.portfolioService.GetHistoricalINR(userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetPortfolio handles GET /portfolio/:userId
// @Summary Get portfolio holdings
// @Description Return holdings per stock symbol with current INR value
// @Tags portfolio
// @Produce json
// @Param userId path string true "User ID"
// @Success 200 {object} model.PortfolioResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /portfolio/{userId} [get]
func (h *PortfolioHandler) GetPortfolio(c *gin.Context) {
	userID := c.Param("userId")

	if userID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "User ID is required",
		})
		return
	}

	response, err := h.portfolioService.GetPortfolio(userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, response)
}

// handleError handles service errors and returns appropriate HTTP responses
func (h *PortfolioHandler) handleError(c *gin.Context, err error) {
	logrus.WithError(err).Error("Portfolio service error")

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
