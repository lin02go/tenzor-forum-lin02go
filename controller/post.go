package controller

import (
	"template/service"

	"github.com/gin-gonic/gin"
)

type Post struct{}

func (Post) List(c *gin.Context) {
	p, ok := pager(c)
	if !ok {
		return
	}
	var boardID *int64
	if value, exists := c.GetQuery("boardId"); exists {
		id, ok := positiveID(c, value)
		if !ok {
			return
		}
		boardID = &id
	}
	data, err := srv.Post.List(p, boardID, 0)
	respond(c, data, err)
}

func (Post) Mine(c *gin.Context) {
	p, ok := pager(c)
	if !ok {
		return
	}
	data, err := srv.Post.List(p, nil, int64(viewer(c).ID))
	respond(c, data, err)
}

func (Post) Detail(c *gin.Context) {
	id, ok := positiveID(c, c.Param("postID"))
	if !ok {
		return
	}
	data, err := srv.Post.Detail(id, int64(viewer(c).ID))
	respond(c, data, err)
}

func (Post) Create(c *gin.Context) { savePost(c, 0) }

func (Post) Edit(c *gin.Context) {
	id, ok := positiveID(c, c.Param("postID"))
	if !ok {
		return
	}
	savePost(c, id)
}

func savePost(c *gin.Context, id int64) {
	var form service.PostForm
	if !bindObject(c, &form, "title", "content", "boardIds", "imageIds") {
		return
	}
	data, err := srv.Post.Save(int64(viewer(c).ID), id, form)
	respond(c, data, err)
}

func (Post) ChangeStatus(c *gin.Context) {
	id, ok := positiveID(c, c.Param("postID"))
	if !ok {
		return
	}
	var form struct {
		Status int `json:"status"`
	}
	if !bindObject(c, &form) {
		return
	}
	data, err := srv.Post.ChangeStatus(int64(viewer(c).ID), id, form.Status)
	respond(c, data, err)
}

func (Post) Delete(c *gin.Context) {
	id, ok := positiveID(c, c.Param("postID"))
	if !ok {
		return
	}
	u := viewer(c)
	respond(c, nil, srv.Post.Delete(int64(u.ID), u.Level, id))
}
