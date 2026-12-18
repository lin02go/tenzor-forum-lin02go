package model

const (
	Draft     = 1
	Published = 2
	Closed    = 3
)

type Board struct {
	BaseModel
	Name        string  `gorm:"size:20;not null"`
	Description *string `gorm:"size:100"`
}

type Post struct {
	BaseModel
	Title    string `gorm:"size:100;not null"`
	Content  string `gorm:"type:text;not null"`
	AuthorID int64  `gorm:"index;not null"`
	Author   User   `gorm:"foreignKey:AuthorID"`
	Status   int    `gorm:"not null;default:1;index"`
}

// 关联本身也支持软删除。编辑时仅解除关联，不会删除板块。
type PostBoard struct {
	BaseModel
	PostID  int64 `gorm:"not null;index:idx_board_post,priority:2"`
	BoardID int64 `gorm:"not null;index:idx_board_post,priority:1"`
	Post    Post  `gorm:"foreignKey:PostID"`
	Board   Board `gorm:"foreignKey:BoardID"`
}

type Comment struct {
	BaseModel
	Content  string `gorm:"size:1000;not null"`
	AuthorID int64  `gorm:"index;not null"`
	Author   User   `gorm:"foreignKey:AuthorID"`
	PostID   int64  `gorm:"index;not null"`
	Post     Post   `gorm:"foreignKey:PostID"`
}
