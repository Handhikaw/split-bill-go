package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/harkandavez/split-bill-go/internal/middleware"
	"github.com/harkandavez/split-bill-go/internal/model"
	"github.com/harkandavez/split-bill-go/internal/model/dto"
	"github.com/harkandavez/split-bill-go/internal/service"
)

type SettingsHandler struct {
	settingsService service.SettingsService
}

func NewSettingsHandler(settingsService service.SettingsService) *SettingsHandler {
	return &SettingsHandler{settingsService: settingsService}
}

func (h *SettingsHandler) Get(c *gin.Context) {
	userID, ok := middleware.AuthUserID(c)
	if !ok || userID == nil {
		_ = c.Error(model.NewUnauthorized("login diperlukan"))
		return
	}

	res, err := h.settingsService.Get(*userID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, model.Success(res))
}

func (h *SettingsHandler) Update(c *gin.Context) {
	userID, ok := middleware.AuthUserID(c)
	if !ok || userID == nil {
		_ = c.Error(model.NewUnauthorized("login diperlukan"))
		return
	}

	var req dto.UpdateUserSettingsRq
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(model.NewBadRequest("invalid request body: " + err.Error()))
		return
	}

	res, err := h.settingsService.Update(*userID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, model.Success(res))
}
