package main

import (
	"fmt"
	"os"
	"template/config"
	"template/router"
	"template/service"

	"github.com/gin-gonic/gin"
)

func main() {
	if config.Config.AppSecret == "gin-example:secret" || config.Config.AppSecret == "templete" {
		panic("请按 README 在 .env 中设置独立的 APP_SECRET，或使用 start-local.ps1")
	}
	gin.SetMode(config.Config.AppMode)
	if err := service.EnsureAdmin(os.Getenv("APP_ADMIN_STUDENT_NO"), os.Getenv("APP_ADMIN_PASSWORD")); err != nil {
		panic(err)
	}
	srv := router.NewServer()
	if !config.Config.AppProd {
		srv.Addr = "127.0.0.1:8088"
	}

	if err := srv.ListenAndServe(); err != nil {
		fmt.Printf("fail to init server: %s\n", err.Error())
		panic(err)
	}
}
