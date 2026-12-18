package service

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"template/common"
	"template/model"
)

type Comment struct{}
type CommentInfo struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	Author    Author    `json:"author"`
	CreatedAt time.Time `json:"createdAt"`
}

func commentInfo(row model.Comment) CommentInfo {
	return CommentInfo{ID: row.ID, Content: row.Content, Author: authorOf(row.Author), CreatedAt: row.CreatedAt}
}

func (Comment) List(postID int64, pager common.PagerForm) (Page[CommentInfo], error) {
	out := Page[CommentInfo]{List: []CommentInfo{}}
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Select("id").Where("status IN ?", []int{model.Published, model.Closed}).First(&model.Post{}, postID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return missing("帖子不存在")
		}
		if err != nil {
			return err
		}
		q := tx.Model(&model.Comment{}).Where("post_id = ?", postID)
		if err := q.Count(&out.Total).Error; err != nil {
			return err
		}
		var rows []model.Comment
		if err := withAuthor(q).Scopes(model.Paginate(pager)).Order("created_at ASC,id ASC").Find(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			out.List = append(out.List, commentInfo(row))
		}
		return nil
	})
	return out, err
}

func (Comment) Create(userID, postID int64, content string) (CommentInfo, error) {
	var out CommentInfo
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		// 与编辑帖子一致，先锁用户，再锁帖子。
		if _, err := lockUser(tx, userID); err != nil {
			return err
		}
		p, err := lockPost(tx, postID)
		if err != nil {
			return err
		}
		if p.Status != model.Published {
			return disallowed("仅已发布的帖子可以评论")
		}
		text, err := textField(content, 1000, "评论")
		if err != nil {
			return err
		}
		row := model.Comment{PostID: postID, AuthorID: userID, Content: text}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if err := tx.Preload("Avatar").First(&row.Author, userID).Error; err != nil {
			return err
		}
		out = commentInfo(row)
		return nil
	})
	return out, err
}

func (Comment) Delete(userID, id int64) error {
	return model.DB.Transaction(func(tx *gorm.DB) error {
		var row model.Comment
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&row, id).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return missing("评论不存在")
		}
		if err != nil {
			return err
		}
		if row.AuthorID != userID {
			return forbidden()
		}
		return tx.Delete(&row).Error
	})
}
