package model

import "gorm.io/gorm"

type Resource struct {
	PostID *int64 `gorm:"index" json:"postId"`
	UserID int64  `gorm:"not null;index;comment:上传者" json:"userId"`

	Name string `gorm:"type:VARCHAR(128) NOT NULL;comment:名称" json:"name"`
	URL  string `gorm:"type:VARCHAR(128) NOT NULL;comment:资源URL" json:"url"`

	BaseModel
}

func (Resource) TableName() string {
	return "resource"
}

func (e *Resource) BeforeCreate(_ *gorm.DB) error {
	return nil
}

func (e *Resource) BeforeUpdate(_ *gorm.DB) error {
	return nil
}

func (e *Resource) AfterFind(_ *gorm.DB) error {
	return nil
}
