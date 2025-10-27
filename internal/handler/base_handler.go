package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// BaseHandler 基础处理器
type BaseHandler struct{}

// Success 返回成功响应
func (h *BaseHandler) Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"data":      data,
		"timestamp": time.Now().Unix(),
	})
}

// Error 返回错误响应
func (h *BaseHandler) Error(c *gin.Context, code int, message string, details interface{}) {
	c.JSON(code, gin.H{
		"success":   false,
		"error":     message,
		"details":   details,
		"timestamp": time.Now().Unix(),
	})
}

// BindAndValidate 绑定并验证请求参数
func (h *BaseHandler) BindAndValidate(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBind(obj); err != nil {
		return err
	}
	return nil
}
