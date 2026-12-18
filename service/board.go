package service

import (
	"strings"
	"template/model"
	"unicode/utf8"
)

type Board struct{}

type BoardBrief struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type BoardInfo struct {
	BoardBrief  `gorm:"embedded"`
	Description *string `json:"description"`
	PostCount   int64   `json:"postCount"`
}

func (Board) List() ([]BoardInfo, error) {
	boards := make([]BoardInfo, 0)
	// 过滤条件留在 ON 内部，空板块仍然有一行，COUNT(p.id) 为零。
	err := model.DB.Table("boards AS b").
		Select("b.id, b.name, b.description, COUNT(p.id) AS post_count").
		Joins("LEFT JOIN post_boards pb ON pb.board_id = b.id AND pb.deleted_at IS NULL").
		Joins("LEFT JOIN posts p ON p.id = pb.post_id AND p.deleted_at IS NULL AND p.status IN ?", []int{model.Published, model.Closed}).
		Where("b.deleted_at IS NULL").
		Group("b.id,b.name,b.description,b.created_at").Order("b.created_at ASC,b.id ASC").Scan(&boards).Error
	return boards, err
}

func (Board) Create(name string, description *string) (BoardInfo, error) {
	name, err := textField(name, 20, "板块名")
	if err != nil {
		return BoardInfo{}, err
	}
	if description != nil {
		value := strings.TrimSpace(*description)
		if utf8.RuneCountInString(value) > 100 {
			return BoardInfo{}, invalid("板块描述不能超过100字")
		}
		description = &value
		if value == "" {
			description = nil
		}
	}
	b := model.Board{Name: name, Description: description}
	err = model.DB.Create(&b).Error
	if duplicate(err) {
		return BoardInfo{}, invalid("板块名已被占用")
	}
	if err != nil {
		return BoardInfo{}, err
	}
	return BoardInfo{BoardBrief: BoardBrief{ID: b.ID, Name: b.Name}, Description: b.Description}, nil
}
