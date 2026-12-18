package controller

import (
	"errors"
	"net/http"
	"unicode/utf8"

	"template/common"
	"template/service"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type User struct{}

type credentials struct {
	StudentNo string `json:"studentNo" binding:"studentno"`
	Password  string `json:"password"`
}

func (User) Register(c *gin.Context) {
	var form credentials
	if !bindObject(c, &form) {
		return
	}
	if binding.Validator.ValidateStruct(&form) != nil {
		c.Error(common.ErrNew(errors.New("学号必须为11位数字"), common.ParamErr))
		return
	}
	if n := utf8.RuneCountInString(form.Password); n < 6 || n > 32 {
		c.Error(common.ErrNew(errors.New("密码长度应为6到32个字符"), common.ParamErr))
		return
	}
	info, err := srv.User.Register(form.StudentNo, form.Password)
	if err != nil {
		c.Error(err)
		return
	}
	signIn(c, info)
}

func (User) Login(c *gin.Context) {
	var form credentials
	if !bindObject(c, &form) {
		return
	}
	if form.StudentNo == "" || form.Password == "" {
		c.Error(common.ErrNew(errors.New("请提供学号和密码"), common.ParamErr))
		return
	}
	if binding.Validator.ValidateStruct(&form) != nil {
		c.Error(common.ErrNew(errors.New("学号或密码错误"), 2))
		return
	}
	info, err := srv.User.Login(form.StudentNo, form.Password)
	if err != nil {
		c.Error(err)
		return
	}
	signIn(c, info)
}

// 注册与登录共用。CheckRole 约定的键和类型分别是 "user-session" 和 UserSession。
func signIn(c *gin.Context, info service.UserInfo) {
	SessionSet(c, "user-session", UserSession{
		ID: int(info.ID), Username: info.StudentNo, Level: info.Level,
	})
	c.JSON(http.StatusOK, ResponseNew(c, info))
}

func (User) Status(c *gin.Context) {
	// 已通过路由上的 CheckRole(1)，ID 来自 Session，用户资料仍然要查库。
	current := SessionGet(c, "user-session").(UserSession)
	info, err := srv.User.Status(int64(current.ID))
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, ResponseNew(c, info))
}

func (User) Logout(c *gin.Context) {
	SessionClear(c)
	c.JSON(http.StatusOK, ResponseNew(c, nil))
}
