package main

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"template/config"
	"template/model"
	"template/service"
)

// 独立连接同时起跑。不能使用 TestForumFlow 的单事务回滚方式。
func together(a, b func() error) (error, error) {
	start := make(chan struct{})
	first, second := make(chan error, 1), make(chan error, 1)
	go func() { <-start; first <- a() }()
	go func() { <-start; second <- b() }()
	close(start)
	return <-first, <-second
}

func codeOf(err error) int {
	if err == nil {
		return 0
	}
	var apiErr *gin.Error
	if errors.As(err, &apiErr) {
		return int(apiErr.Type)
	}
	return -1
}

func TestConcurrentWrites(t *testing.T) {
	if config.Config.MysqlName != "tenzor_forum_check" {
		t.Skip("只在独立检查库执行，请用 start-local.ps1 -Check")
	}
	tag := fmt.Sprintf("%09d", time.Now().Nanosecond())
	srv := service.New()
	register := func() error { _, err := srv.User.Register("80"+tag, "demo-user"); return err }
	a, b := together(register, register)
	if !(a == nil && codeOf(b) == 3 || b == nil && codeOf(a) == 3) {
		t.Fatalf("registration: %v / %v", a, b)
	}
	user, err := srv.User.Login("80"+tag, "demo-user")
	if err != nil {
		t.Fatal(err)
	}
	peer, err := srv.User.Register("81"+tag, "demo-peer")
	if err != nil {
		t.Fatal(err)
	}
	board, err := srv.Board.Create("并发"+tag, nil)
	if err != nil {
		t.Fatal(err)
	}
	title, content := "并发检查", "验证竞争写入"
	ids := []int64{board.ID}
	form := service.PostForm{Title: &title, Content: &content, BoardIDs: &ids}
	for i := 0; i < 8; i++ {
		post, err := srv.Post.Save(user.ID, 0, form)
		if err != nil {
			t.Fatal(err)
		}
		publish := func() error { _, err := srv.Post.ChangeStatus(user.ID, post.ID, 2); return err }
		a, b = together(publish, publish)
		if !(a == nil && codeOf(b) == 5 || b == nil && codeOf(a) == 5) {
			t.Fatalf("publish: %v / %v", a, b)
		}
		comment := func() error { _, err := srv.Comment.Create(peer.ID, post.ID, "评论"); return err }
		remove := func() error { return srv.Post.Delete(user.ID, 1, post.ID) }
		if i%2 == 0 {
			a, b = together(comment, remove)
			if b != nil || (a != nil && codeOf(a) != 2) {
				t.Fatalf("comment/delete: %v / %v", a, b)
			}
		} else {
			closePost := func() error { _, err := srv.Post.ChangeStatus(user.ID, post.ID, 3); return err }
			a, b = together(comment, closePost)
			if b != nil || (a != nil && codeOf(a) != 5) || codeOf(comment()) != 5 {
				t.Fatalf("comment/close: %v / %v", a, b)
			}
			if err := remove(); err != nil {
				t.Fatal(err)
			}
		}
		var count int64
		if err := model.DB.Model(&model.Comment{}).Where("post_id=?", post.ID).Count(&count).Error; err != nil || count != 0 {
			t.Fatal("orphan comment", err)
		}
	}
	// 这里只测试资源占用，不依赖文件系统。
	img := model.Resource{UserID: user.ID, Name: "test.png", URL: "/static/uploads/test.png"}
	if err := model.DB.Create(&img).Error; err != nil {
		t.Fatal(err)
	}
	form.ImageIDs = &[]int64{img.ID}
	a, b = together(func() error { _, err := srv.User.Update(user.ID, service.ProfileEdit{AvatarID: &img.ID}); return err },
		func() error { _, err := srv.Post.Save(user.ID, 0, form); return err })
	if !(a == nil && codeOf(b) == 3 || b == nil && codeOf(a) == 3) {
		t.Fatalf("avatar/post: %v / %v", a, b)
	}
	u, err := srv.User.Status(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.DB.First(&img, img.ID).Error; err != nil {
		t.Fatal(err)
	}
	if (u.AvatarID == nil) == (img.PostID == nil) {
		t.Fatal("expected exactly one resource reference")
	}
}
