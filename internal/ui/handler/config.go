package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Config struct {
	Map MapConfig `json:"map"`
}

type MapConfig struct {
	Bounds []float64 `json:"bounds"`
}

type ConfigHandler struct {
	config Config
}

func NewConfig(config Config) *ConfigHandler {
	return &ConfigHandler{config: config}
}

func (h *ConfigHandler) Get(context *gin.Context) {
	context.JSON(http.StatusOK, h.config)
}
