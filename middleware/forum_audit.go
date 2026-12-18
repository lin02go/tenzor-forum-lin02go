package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"template/controller"
	"template/logger"
)

func ForumAudit(c *gin.Context) {
	if c.Request.Method == http.MethodGet {
		c.Next()
		return
	}
	before, _ := controller.SessionGet(c, "user-session").(controller.UserSession)
	c.Next()
	after, _ := controller.SessionGet(c, "user-session").(controller.UserSession)
	if after.ID != 0 {
		before = after
	}
	var code uint64
	if e := c.Errors.Last(); e != nil {
		code = uint64(e.Type)
	}
	target := ""
	for _, key := range []string{"postID", "commentID"} {
		if id, err := strconv.ParseInt(c.Param(key), 10, 64); err == nil && id > 0 {
			target = strconv.FormatInt(id, 10)
		}
	}
	logger.ForumEvent(before.ID, c.Request.Method, c.FullPath(), target, code)
}
