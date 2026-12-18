package service

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"time"

	"template/common"
	"template/model"

	"golang.org/x/crypto/argon2"
	"gorm.io/gorm"
)

type User struct{}

// 返回对象只列出考核要求的字段，避免把密码哈希和删除时间传给客户端。
type UserInfo struct {
	ID        int64     `json:"id"`
	StudentNo string    `json:"studentNo"`
	Nickname  string    `json:"nickname"`
	AvatarID  *int64    `json:"avatarId"`
	Avatar    *string   `json:"avatar"`
	Level     int       `json:"level"`
	CreatedAt time.Time `json:"createdAt"`
}

func userInfo(u model.User) UserInfo {
	info := UserInfo{
		ID: u.ID, StudentNo: u.StudentNo, Nickname: u.Nickname,
		AvatarID: u.AvatarID, Level: u.Level, CreatedAt: u.CreatedAt,
	}
	if u.Avatar != nil {
		info.Avatar = &u.Avatar.URL
	}
	return info
}

// Argon2id 参数为 2 轮、19 MiB 内存、1 路并行、32 字节输出。
// 同一个密码搭配不同的随机盐，入库结果也不同。
func hashPassword(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
}

func (User) Register(studentNo, password string) (UserInfo, error) {
	salt := make([]byte, 16)
	rand.Read(salt)
	u := model.User{
		StudentNo: studentNo, Nickname: studentNo, Level: 1,
		PasswordSalt: salt, PasswordHash: hashPassword(password, salt),
	}
	// 由数据库唯一索引裁决并发注册。昵称默认等于学号，也可能与别人的昵称冲突。
	if err := model.DB.Create(&u).Error; err != nil {
		if duplicate(err) {
			var count int64
			if err := model.DB.Model(&model.User{}).Where("student_no = ?", studentNo).Count(&count).Error; err != nil {
				return UserInfo{}, common.ErrNew(err, common.SysErr)
			}
			if count > 0 {
				return UserInfo{}, common.ErrNew(errors.New("学号已被注册"), common.ParamErr)
			}
			return UserInfo{}, common.ErrNew(errors.New("昵称已被他人占用"), common.ParamErr)
		}
		return UserInfo{}, common.ErrNew(err, common.SysErr)
	}
	return userInfo(u), nil
}

func (User) Login(studentNo, password string) (UserInfo, error) {
	var u model.User
	err := model.DB.Preload("Avatar").Where("student_no = ?", studentNo).First(&u).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return UserInfo{}, common.ErrNew(err, common.SysErr)
	}
	// 查无此人时也计算一次哈希，统一返回同一条消息和公开错误码 2。
	if errors.Is(err, gorm.ErrRecordNotFound) {
		u.PasswordSalt = make([]byte, 16)
	}
	got := hashPassword(password, u.PasswordSalt)
	if subtle.ConstantTimeCompare(got, u.PasswordHash) != 1 {
		return UserInfo{}, common.ErrNew(errors.New("学号或密码错误"), 2)
	}
	return userInfo(u), nil
}

func (User) Status(id int64) (UserInfo, error) {
	var u model.User
	err := model.DB.Preload("Avatar").First(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return UserInfo{}, common.ErrNew(errors.New("请先登录"), common.AuthErr)
	}
	if err != nil {
		return UserInfo{}, common.ErrNew(err, common.SysErr)
	}
	return userInfo(u), nil
}
