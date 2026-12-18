package service

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"template/common"
	"template/model"
)

type Post struct{}

type PostSummary struct {
	ID        int64        `json:"id"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Boards    []BoardBrief `json:"boards"`
	Author    Author       `json:"author"`
	CreatedAt time.Time    `json:"createdAt"`
}
type PostDetail struct {
	PostSummary
	Content   string    `json:"content"`
	Images    []Image   `json:"images"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// 一页的板块仅查询一次。按 boardId 筛选时仍返回每篇帖子的全部板块。
func summaries(tx *gorm.DB, posts []model.Post) ([]PostSummary, error) {
	out := make([]PostSummary, len(posts))
	if len(posts) == 0 {
		return out, nil
	}
	ids := make([]int64, len(posts))
	positions := make(map[int64]int, len(posts))
	for i, p := range posts {
		ids[i] = p.ID
		positions[p.ID] = i
		out[i] = PostSummary{ID: p.ID, Title: p.Title, Status: p.Status, CreatedAt: p.CreatedAt,
			Author: authorOf(p.Author), Boards: []BoardBrief{}}
	}
	var links []struct {
		PostID int64
		ID     int64
		Name   string
	}
	err := tx.Table("post_boards AS pb").Select("pb.post_id,b.id,b.name").
		Joins("JOIN boards b ON b.id=pb.board_id AND b.deleted_at IS NULL").
		Where("pb.deleted_at IS NULL AND pb.post_id IN ?", ids).Order("b.id ASC").Scan(&links).Error
	if err != nil {
		return nil, err
	}
	for _, link := range links {
		i := positions[link.PostID]
		out[i].Boards = append(out[i].Boards, BoardBrief{ID: link.ID, Name: link.Name})
	}
	return out, nil
}

func (Post) List(pager common.PagerForm, boardID *int64, ownerID int64) (Page[PostSummary], error) {
	var result Page[PostSummary]
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		query := tx.Model(&model.Post{})
		if ownerID != 0 {
			query = query.Where("author_id = ?", ownerID)
		} else {
			query = query.Where("status IN ?", []int{model.Published, model.Closed})
		}
		if boardID != nil {
			err := tx.First(&model.Board{}, *boardID).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return missing("板块不存在")
			}
			if err != nil {
				return err
			}
			query = query.Where("EXISTS (SELECT 1 FROM post_boards pb WHERE pb.post_id=posts.id AND pb.board_id=? AND pb.deleted_at IS NULL)", *boardID)
		}
		if err := query.Count(&result.Total).Error; err != nil {
			return err
		}
		var posts []model.Post
		err := withAuthor(query).Omit("Content").Order("created_at DESC,id DESC").Scopes(model.Paginate(pager)).Find(&posts).Error
		if err != nil {
			return err
		}
		result.List, err = summaries(tx, posts)
		return err
	})
	return result, err
}

func detail(tx *gorm.DB, id, viewerID int64) (PostDetail, error) {
	var p model.Post
	err := withAuthor(tx).Where("status <> ? OR author_id = ?", model.Draft, viewerID).First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return PostDetail{}, missing("帖子不存在")
	}
	if err != nil {
		return PostDetail{}, err
	}
	brief, err := summaries(tx, []model.Post{p})
	if err != nil {
		return PostDetail{}, err
	}
	out := PostDetail{PostSummary: brief[0], Content: p.Content, UpdatedAt: p.UpdatedAt, Images: []Image{}}
	err = tx.Model(&model.Resource{}).Select("id,url").Where("post_id = ?", id).Order("id ASC").Scan(&out.Images).Error
	return out, err
}

func (Post) Detail(id, viewerID int64) (PostDetail, error) {
	var out PostDetail
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		var err error
		out, err = detail(tx, id, viewerID)
		return err
	})
	return out, err
}
