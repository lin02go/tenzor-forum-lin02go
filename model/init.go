package model

import (
	"fmt"
	"log"
	dblog "template/logger"
	"time"

	"template/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func init() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&collation=utf8mb4_unicode_ci&&parseTime=True&loc=Local",
		config.Config.MysqlUser,
		config.Config.MysqlPass,
		config.Config.MysqlHost,
		config.Config.MysqlPort,
		config.Config.MysqlName)
	var dbLogger logger.Interface
	if dblog.DatabaseLogger == nil {
		dbLogger = logger.Default.LogMode(logger.Info)
	} else {
		logLevels := map[string]int{
			"error": 2,
			"warn":  3,
			"info":  4,
		}

		levels, ok := logLevels[config.Config.LogLevel]
		if !ok {
			levels = 4
		}
		dbLogger = logger.New(
			log.New(dblog.DataLogger{Logger: dblog.DatabaseLogger}, "\n", log.LstdFlags),
			logger.Config{
				SlowThreshold:             200 * time.Millisecond,
				LogLevel:                  logger.LogLevel(levels),
				IgnoreRecordNotFoundError: true,
				ParameterizedQueries:      true,
				Colorful:                  false,
			},
		)
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: dbLogger})
	if err != nil {
		panic(err)
	}

	DB = db

	if !config.Config.AppProd {
		initModel()
	}

}

func initModel() {
	if err := DB.AutoMigrate(&Resource{}, &User{}, &Board{}, &Post{}, &PostBoard{}, &Comment{}); err != nil {
		panic(err)
	}
	// 同一个学号可有多条已删除记录，但只能有一条有效记录。
	if !DB.Migrator().HasColumn(&User{}, "active_marker") {
		err := DB.Exec(`ALTER TABLE users
			ADD COLUMN active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL, 1, NULL)) VIRTUAL,
			ADD UNIQUE INDEX uq_student_active (student_no, active_marker),
			ADD UNIQUE INDEX uq_nickname_active (nickname, active_marker)`).Error
		if err != nil {
			panic(err)
		}
	}
	if !DB.Migrator().HasColumn(&Board{}, "active_marker") {
		if err := DB.Exec(`ALTER TABLE boards
			ADD COLUMN active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL,1,NULL)) VIRTUAL,
			ADD UNIQUE INDEX uq_board_active (name,active_marker)`).Error; err != nil {
			panic(err)
		}
	}
	if !DB.Migrator().HasColumn(&PostBoard{}, "active_marker") {
		if err := DB.Exec(`ALTER TABLE post_boards
			ADD COLUMN active_marker TINYINT GENERATED ALWAYS AS (IF(deleted_at IS NULL,1,NULL)) VIRTUAL,
			ADD UNIQUE INDEX uq_post_board_active (post_id,board_id,active_marker)`).Error; err != nil {
			panic(err)
		}
	}
	// 用户、头像与帖子存在循环引用，资源侧的两个外键在建表后补齐。
	if !DB.Migrator().HasConstraint(&Resource{}, "fk_resource_post") {
		if err := DB.Exec("ALTER TABLE resource ADD CONSTRAINT fk_resource_post FOREIGN KEY (post_id) REFERENCES posts(id)").Error; err != nil {
			panic(err)
		}
	}
	if !DB.Migrator().HasConstraint(&Resource{}, "fk_resource_uploader") {
		if err := DB.Exec("ALTER TABLE resource ADD CONSTRAINT fk_resource_uploader FOREIGN KEY (user_id) REFERENCES users(id)").Error; err != nil {
			panic(err)
		}
	}
}
