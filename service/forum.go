package service

import (
	"errors"
	"strings"
	"unicode/utf8"

	"template/common"
	"template/model"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Page[T any] struct {
	Total int64 `json:"total"`
	List  []T   `json:"list"`
}

type Author struct {
	ID       int64   `json:"id"`
	Nickname string  `json:"nickname"`
	Avatar   *string `json:"avatar"`
}

func authorOf(u model.User) Author {
	return Author{ID: u.ID, Nickname: u.Nickname, Avatar: userInfo(u).Avatar}
}

// 摘要只需公开的作者信息，避免批量读取用户的密码哈希等内部字段。
func withAuthor(query *gorm.DB) *gorm.DB {
	return query.Preload("Author", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "nickname", "avatar_id")
	}).Preload("Author.Avatar")
}

func invalid(message string) error    { return common.ErrNew(errors.New(message), common.ParamErr) }
func missing(message string) error    { return common.ErrNew(errors.New(message), 2) }
func forbidden() error                { return common.ErrNew(errors.New("权限不足"), common.LevelErr) }
func disallowed(message string) error { return common.ErrNew(errors.New(message), common.OpErr) }

func duplicate(err error) bool {
	var dbErr *mysql.MySQLError
	return errors.As(err, &dbErr) && dbErr.Number == 1062
}

func textField(value string, max int, name string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || utf8.RuneCountInString(value) > max {
		return "", invalid(name + "为空或超出长度限制")
	}
	return value, nil
}

func validIDs(ids []int64) bool {
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id < 1 || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

// 统一从锁定上传者开始，避免同一资源同时被设为头像和帖子图片。
func lockUser(tx *gorm.DB, id int64) (model.User, error) {
	var u model.User
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return u, common.ErrNew(errors.New("请先登录"), common.AuthErr)
	}
	return u, err
}
