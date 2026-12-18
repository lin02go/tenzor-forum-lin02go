package service

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"regexp"
	"unicode/utf8"

	"gorm.io/gorm"
	"template/model"
)

// 只创建新管理员，绝不将同学此前注册的普通账号自动提权。
func EnsureAdmin(no, password string) error {
	if no == "" && password == "" {
		return nil
	}
	n := utf8.RuneCountInString(password)
	if ok, _ := regexp.MatchString("^[0-9]{11}$", no); !ok || n < 6 || n > 32 {
		return errors.New("管理员初始化需要 11 位学号和 6–32 字符密码，请检查 APP_ADMIN_STUDENT_NO 与 APP_ADMIN_PASSWORD")
	}
	var u model.User
	err := model.DB.Where("student_no = ?", no).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		salt := make([]byte, 16)
		rand.Read(salt)
		return model.DB.Create(&model.User{StudentNo: no, Nickname: no, Level: 2,
			PasswordSalt: salt, PasswordHash: hashPassword(password, salt)}).Error
	}
	if err != nil {
		return err
	}
	if u.Level != 2 || subtle.ConstantTimeCompare(u.PasswordHash, hashPassword(password, u.PasswordSalt)) != 1 {
		return errors.New("管理员配置与现有账号不匹配，未覆盖密码或权限")
	}
	return nil
}

type ProfileEdit struct {
	Nickname *string `json:"nickname"`
	AvatarID *int64  `json:"avatarId"`
}

func (User) Update(userID int64, edit ProfileEdit) (UserInfo, error) {
	var out UserInfo
	err := model.DB.Transaction(func(tx *gorm.DB) error {
		u, err := lockUser(tx, userID)
		if err != nil {
			return err
		}
		values := map[string]any{}
		if edit.Nickname != nil {
			name, err := textField(*edit.Nickname, 128, "昵称")
			if err != nil {
				return err
			}
			values["nickname"] = name
		}
		if edit.AvatarID != nil {
			if err := checkImages(tx, u, []int64{*edit.AvatarID}, 0); err != nil {
				return err
			}
			values["avatar_id"] = *edit.AvatarID
		}
		if len(values) > 0 {
			err := tx.Model(&u).Updates(values).Error
			if duplicate(err) {
				return invalid("昵称已被他人占用")
			}
			if err != nil {
				return err
			}
		}
		var latest model.User
		if err := tx.Preload("Avatar").First(&latest, userID).Error; err != nil {
			return err
		}
		out = userInfo(latest)
		return nil
	})
	return out, err
}
