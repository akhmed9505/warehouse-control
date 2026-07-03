package handler

import (
	"net/http"

	"github.com/akhmed9505/warehouse-control/internal/auth"
	"github.com/akhmed9505/warehouse-control/internal/config"
	"github.com/akhmed9505/warehouse-control/internal/dto"
	_ "github.com/akhmed9505/warehouse-control/internal/model"
	"github.com/akhmed9505/warehouse-control/internal/validator"

	"github.com/gin-gonic/gin"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

func (h *Handler) CreateUser(c *ginext.Context) {
	var createUser dto.CreateUser

	if err := c.BindJSON(&createUser); err != nil {
		zlog.Logger.Error().Msg(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validator.Validate.Struct(createUser); err != nil {
		errMsg := validator.CreateValidationErrorResponse(err)
		zlog.Logger.Error().Msg(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}

	user, err := h.service.CreateUser(h.ctx, createUser)
	if err != nil {
		zlog.Logger.Error().Msg(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	secret := []byte(config.Cfg.HttpServer.Secret)
	token, err := auth.CreateJWT(secret, user.Role)
	if err != nil {
		zlog.Logger.Error().Msg("could not create jwt token: " + err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": "could not create jwt token"})
		return
	}
	user.Token = token

	zlog.Logger.Info().Msg("successfully handled request and created new user")
	c.JSON(http.StatusOK, user)
}

func (h *Handler) CreateItem(c *ginext.Context) {
	var createItem dto.CreateItem

	if err := c.BindJSON(&createItem); err != nil {
		zlog.Logger.Error().Msg(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validator.Validate.Struct(createItem); err != nil {
		errMsg := validator.CreateValidationErrorResponse(err)
		zlog.Logger.Error().Msg(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}

	item, err := h.service.CreateItem(h.ctx, createItem)
	if err != nil {
		zlog.Logger.Error().Msg(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	zlog.Logger.Info().Msg("successfully handled request and created new item")
	c.JSON(http.StatusOK, item)
}
