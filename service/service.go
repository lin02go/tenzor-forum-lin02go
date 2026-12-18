package service

type Service struct {
	Hello
	User
	Board
	Post
	Comment
	Resource
}

func New() *Service {
	service := &Service{}
	return service
}
