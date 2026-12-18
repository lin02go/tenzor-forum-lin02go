package controller

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
	"template/common"

	"github.com/gin-gonic/gin"
)

// 公开详情没有登录时返回零值，受保护的路由已由 CheckRole 校验。
func viewer(c *gin.Context) UserSession {
	current, _ := SessionGet(c, "user-session").(UserSession)
	return current
}

func respond(c *gin.Context, data any, err error) {
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, ResponseNew(c, data))
}

func badRequest(c *gin.Context, msg string) {
	c.Error(common.ErrNew(errors.New(msg), common.ParamErr))
}

func positiveID(c *gin.Context, value string) (int64, bool) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		badRequest(c, "ID 必须是正整数")
		return 0, false
	}
	return id, true
}

func pager(c *gin.Context) (common.PagerForm, bool) {
	var p common.PagerForm
	if err := c.ShouldBindQuery(&p); err != nil || p.Limit < 1 || p.Page-1 > math.MaxInt/p.Limit {
		badRequest(c, "page 从1开始，limit 为1到20")
		return p, false
	}
	return p, true
}

// 更新时区分省略字段、显式 null 和空数组。空对象 {} 表示没有改动。
func bindObject(c *gin.Context, form any, nonNull ...string) bool {
	b, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	var obj map[string]json.RawMessage
	if err != nil || json.Unmarshal(b, &obj) != nil || obj == nil || json.Unmarshal(b, form) != nil {
		badRequest(c, "请求体必须是字段类型正确的 JSON 对象")
		return false
	}
	for _, key := range nonNull {
		if string(obj[key]) == "null" {
			badRequest(c, key+" 不能为 null")
			return false
		}
	}
	return true
}
