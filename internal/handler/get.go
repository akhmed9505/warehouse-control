package handler

import (
	"net/http"

	_ "github.com/akhmed9505/warehouse-control/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

func (h *Handler) GetAllItems(c *ginext.Context) {
	items, err := h.service.GetAllItems(h.ctx)
	if err != nil {
		zlog.Logger.Error().Msg(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	zlog.Logger.Info().Msg("successfully handled request and returned all items")
	c.JSON(http.StatusOK, items)
}

func (h *Handler) GetUsersWithChanges(c *ginext.Context) {
	users, err := h.service.GetUsersWithChanges(h.ctx)
	if err != nil {
		zlog.Logger.Error().Msg(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	zlog.Logger.Info().Msg("successfully handled request and returned all items")
	c.JSON(http.StatusOK, users)
}

// GetLoginPage handler.
func (h *Handler) GetLoginPage(c *ginext.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

// GetMainPage handler.
func (h *Handler) GetMainPage(c *ginext.Context) {
	c.HTML(http.StatusOK, "main.html", nil)
}
