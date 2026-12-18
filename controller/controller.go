package controller

type Controller struct {
	Hello
	User
	Board
	Post
	Comment
	Resource
}

func New() *Controller {
	Controller := &Controller{}
	return Controller
}
