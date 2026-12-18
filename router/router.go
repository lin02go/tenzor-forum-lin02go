package router

import (
	"template/middleware"

	"github.com/gin-gonic/gin"
)

func InitRouter(r *gin.Engine) {
	example := r.Group("/api", middleware.Error, middleware.GinLogger(), middleware.GinRecovery(true))
	example.GET("/", ctr.Hello.Hello)
	example.GET("/time", ctr.Hello.HelloTime)

	// 论坛用 Gin 默认访问日志，避免在调试日志中写入密码和 Cookie。
	api := r.Group("/api", middleware.ForumError, middleware.ForumAudit)
	user := api.Group("/user")
	user.POST("/register", ctr.User.Register)
	user.POST("/login", ctr.User.Login)

	member := user.Group("", middleware.CheckRole(1))
	member.GET("/status", ctr.User.Status)
	member.DELETE("/logout", ctr.User.Logout)
	member.PUT("/update", ctr.User.Update)
	member.GET("/posts", ctr.Post.Mine)

	api.GET("/boards", ctr.Board.List)
	api.POST("/boards", middleware.CheckRole(2), ctr.Board.Create)
	api.GET("/posts", ctr.Post.List)
	api.GET("/posts/:postID", ctr.Post.Detail)
	api.GET("/posts/:postID/comments", ctr.Comment.List)

	write := api.Group("", middleware.CheckRole(1))
	write.POST("/upload", ctr.Resource.Upload)
	write.POST("/posts", ctr.Post.Create)
	write.PUT("/posts/:postID", ctr.Post.Edit)
	write.PUT("/posts/:postID/status", ctr.Post.ChangeStatus)
	write.DELETE("/posts/:postID", ctr.Post.Delete)
	write.POST("/posts/:postID/comments", ctr.Comment.Create)
	write.DELETE("/comments/:commentID", ctr.Comment.Delete)
	r.Static("/static/uploads", "./static/uploads")
}
