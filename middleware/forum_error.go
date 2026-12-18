package middleware

import (
	"net/http"
	"template/common"
	"template/controller"

	"github.com/gin-gonic/gin"
)

// ForumError 仅处理论坛路由。模板原有 Error 会在消息前后添加错误类型和换行。
func ForumError(c *gin.Context) {
	c.Next()
	e := c.Errors.Last()
	if e == nil || c.Writer.Written() {
		return
	}
	message := e.Error()
	switch e.Type {
	case common.AuthErr:
		message = "请先登录"
	case common.SysErr, gin.ErrorTypePrivate:
		message = "系统错误"
	}
	c.JSON(http.StatusOK, controller.Response{
		Success: false, Message: message, Code: uint64(e.Type),
	})
}
