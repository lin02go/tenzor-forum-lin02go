package service

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"template/model"
)

// nil 表示不修改；显式传入 imageIds: [] 时解除全部图片关联。
type PostForm struct {
	Title    *string  `json:"title"`
	Content  *string  `json:"content"`
	BoardIDs *[]int64 `json:"boardIds"`
	ImageIDs *[]int64 `json:"imageIds"`
}

// 编辑、流转、删除和新增评论共用行锁，锁定后再检查状态。
func lockPost(tx *gorm.DB, id int64) (model.Post, error) {
	var p model.Post
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return p, missing("帖子不存在")
	}
	return p, err
}

func checkBoards(tx *gorm.DB, ids []int64) error {
	if len(ids) == 0 || !validIDs(ids) {
		return invalid("至少指定一个板块，ID 必须为不重复的正整数")
	}
	var count int64
	if err := tx.Model(&model.Board{}).Where("id IN ?", ids).Count(&count).Error; err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return invalid("板块不存在")
	}
	return nil
}

func replaceLinks(tx *gorm.DB, id int64, form PostForm) error {
	if form.BoardIDs != nil {
		if err := tx.Where("post_id = ?", id).Delete(&model.PostBoard{}).Error; err != nil {
			return err
		}
		links := make([]model.PostBoard, 0, len(*form.BoardIDs))
		for _, boardID := range *form.BoardIDs {
			links = append(links, model.PostBoard{PostID: id, BoardID: boardID})
		}
		if err := tx.CreateInBatches(&links, 500).Error; err != nil {
			return err
		}
	}
	if form.ImageIDs != nil {
		if err := tx.Model(&model.Resource{}).Where("post_id = ?", id).Update("post_id", nil).Error; err != nil {
			return err
		}
		if len(*form.ImageIDs) > 0 {
			return tx.Model(&model.Resource{}).Where("id IN ?", *form.ImageIDs).Update("post_id", id).Error
		}
	}
	return nil
}

// id 为 0 仅用于创建。编辑时路由参数必须是正整数。
func (Post) Save(userID, id int64, form PostForm) (PostDetail, error) {
	var out PostDetail
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		u, err := lockUser(tx, userID)
		if err != nil {
			return err
		}
		p := model.Post{AuthorID: userID, Status: model.Draft}
		if id != 0 {
			p, err = lockPost(tx, id)
			if err != nil {
				return err
			}
			if p.AuthorID != userID {
				return forbidden()
			}
			if p.Status != model.Draft {
				return disallowed("只有草稿可以编辑")
			}
		} else if form.Title == nil || form.Content == nil || form.BoardIDs == nil {
			return invalid("标题、正文和板块为必填项")
		}
		if form.Title != nil {
			p.Title, err = textField(*form.Title, 100, "标题")
			if err != nil {
				return err
			}
		}
		if form.Content != nil {
			p.Content, err = textField(*form.Content, 5000, "正文")
			if err != nil {
				return err
			}
		}
		if form.BoardIDs != nil {
			if err := checkBoards(tx, *form.BoardIDs); err != nil {
				return err
			}
		}
		if form.ImageIDs != nil {
			if err := checkImages(tx, u, *form.ImageIDs, id); err != nil {
				return err
			}
		}
		if id == 0 {
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
		} else if form != (PostForm{}) {
			if err := tx.Model(&p).Updates(map[string]any{"title": p.Title, "content": p.Content, "updated_at": time.Now()}).Error; err != nil {
				return err
			}
		}
		if err := replaceLinks(tx, p.ID, form); err != nil {
			return err
		}
		out, err = detail(tx, p.ID, userID)
		return err
	})
	return out, err
}

func (Post) ChangeStatus(userID, id int64, target int) (PostDetail, error) {
	var out PostDetail
	if target != model.Published && target != model.Closed {
		return out, invalid("目标状态只能是2或3")
	}
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		p, err := lockPost(tx, id)
		if err != nil {
			return err
		}
		if p.AuthorID != userID {
			return forbidden()
		}
		if target != p.Status+1 {
			return disallowed(fmt.Sprintf("当前状态为%d，不能转到%d", p.Status, target))
		}
		if err := tx.Model(&p).Update("status", target).Error; err != nil {
			return err
		}
		out, err = detail(tx, id, userID)
		return err
	})
	return out, err
}

func (Post) Delete(userID int64, level int, id int64) error {
	return model.DB.Transaction(func(tx *gorm.DB) error {
		p, err := lockPost(tx, id)
		if err != nil {
			return err
		}
		if p.AuthorID != userID && level != 2 {
			return forbidden()
		}
		if err := tx.Where("post_id = ?", id).Delete(&model.Comment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("post_id = ?", id).Delete(&model.PostBoard{}).Error; err != nil {
			return err
		}
		// 按契约保留资源和文件，删除评论、关联、帖子本身在一个事务里完成。
		return tx.Delete(&p).Error
	})
}
