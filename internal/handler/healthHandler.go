package handler

import (
	"net/http"

	"github.com/Wrehat/ewallet-ums/internal/domain"
	"github.com/Wrehat/ewallet-ums/pkg/response"
	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	uc domain.HealthCheckUsecase
}

func NewHealthHandler(uc domain.HealthCheckUsecase) *HealthHandler {
	return &HealthHandler{
		uc: uc,
	}
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {

	ctx := c.Request.Context()
	if err := h.uc.Check(ctx); err != nil {
		response.JSON(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}

	response.JSON(c, http.StatusOK, "healthy", nil)
}
