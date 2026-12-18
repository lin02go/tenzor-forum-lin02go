package model

// AvatarID 为 nil 时，数据库中是 NULL，接口中也是 null。
type User struct {
	BaseModel
	StudentNo    string `gorm:"type:char(11);not null"`
	Nickname     string `gorm:"size:128;not null"`
	PasswordHash []byte `gorm:"type:binary(32);not null" json:"-"`
	PasswordSalt []byte `gorm:"type:binary(16);not null" json:"-"`
	AvatarID     *int64
	Avatar       *Resource `gorm:"foreignKey:AvatarID"`
	Level        int       `gorm:"not null;default:1"`
}
