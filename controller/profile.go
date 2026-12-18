package controller

import (
	"net/http"
	"template/service"

	"github.com/gin-gonic/gin"
)

type Resource struct{}
type Board struct{}

func (User) Update(c *gin.Context) {
	var form service.ProfileEdit
	if !bindObject(c, &form, "nickname", "avatarId") {
		return
	}
	data, err := srv.User.Update(int64(viewer(c).ID), form)
	respond(c, data, err)
}

func (Resource) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, service.MaxImageSize+(128<<10))
	file, err := c.FormFile("file")
	if err != nil || file.Size > service.MaxImageSize || len(c.Request.MultipartForm.File["file"]) != 1 {
		badRequest(c, "请在 file 字段上传一张不超过5MB的图片")
		return
	}
	reader, err := file.Open()
	if err != nil {
		badRequest(c, "无法读取图片")
		return
	}
	defer reader.Close()
	data, err := srv.Resource.Upload(int64(viewer(c).ID), file.Filename, reader)
	respond(c, data, err)
}

func (Board) List(c *gin.Context) {
	data, err := srv.Board.List()
	respond(c, data, err)
}

func (Board) Create(c *gin.Context) {
	var form struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
	}
	if !bindObject(c, &form) {
		return
	}
	data, err := srv.Board.Create(form.Name, form.Description)
	respond(c, data, err)
}
