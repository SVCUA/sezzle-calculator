package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sezzle-calculator/internal/models"
	"sezzle-calculator/internal/services"
)

type CalculatorHandler struct {
	service *services.CalculatorService
}

func NewCalculatorHandler(
	service *services.CalculatorService,
) *CalculatorHandler {
	return &CalculatorHandler{
		service: service,
	}
}

func (h *CalculatorHandler) Calculate(c *gin.Context) {

	var req models.CalculateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(
			http.StatusBadRequest,
			models.ErrorResponse{
				Error: "invalid request",
			},
		)
		return
	}

	result, err := h.service.Calculate(
		req.Operation,
		req.A,
		req.B,
	)

	if err != nil {
		c.JSON(
			http.StatusBadRequest,
			models.ErrorResponse{
				Error: err.Error(),
			},
		)
		return
	}

	c.JSON(
		http.StatusOK,
		models.CalculateResponse{
			Result: result,
		},
	)
}









