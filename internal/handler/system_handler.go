package handler

import (
	"github.com/gin-gonic/gin"
)

// SystemHandler 系统处理器
type SystemHandler struct {
	BaseHandler
}

// NewSystemHandler 创建新的系统处理器
func NewSystemHandler() *SystemHandler {
	return &SystemHandler{}
}

// Index 首页接口
func (h *SystemHandler) Index(c *gin.Context) {
	c.File("./web/index.html")
}
