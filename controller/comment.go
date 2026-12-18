package controller

import "github.com/gin-gonic/gin"

type Comment struct{}

func (Comment) List(c *gin.Context) {
	id, ok := positiveID(c, c.Param("postID"))
	if !ok {
		return
	}
	p, ok := pager(c)
	if !ok {
		return
	}
	data, err := srv.Comment.List(id, p)
	respond(c, data, err)
}

func (Comment) Create(c *gin.Context) {
	id, ok := positiveID(c, c.Param("postID"))
	if !ok {
		return
	}
	var form struct {
		Content string `json:"content"`
	}
	if !bindObject(c, &form) {
		return
	}
	data, err := srv.Comment.Create(int64(viewer(c).ID), id, form.Content)
	respond(c, data, err)
}

func (Comment) Delete(c *gin.Context) {
	id, ok := positiveID(c, c.Param("commentID"))
	if !ok {
		return
	}
	respond(c, nil, srv.Comment.Delete(int64(viewer(c).ID), id))
}
