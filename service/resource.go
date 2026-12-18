package service

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"template/model"
)

const MaxImageSize = 5 << 20
const uploadDir = "static/uploads"

type Resource struct{}
type Image struct {
	ID  int64  `json:"id"`
	URL string `json:"url"`
}

// 不信任表单中的 MIME。标准库没有 WebP 解码器，检查 RIFF 容器及首块。
func imageType(data []byte) string {
	if http.DetectContentType(data) == "image/webp" {
		if len(data) < 25 || uint64(binary.LittleEndian.Uint32(data[4:8]))+8 != uint64(len(data)) {
			return ""
		}
		size := int64(binary.LittleEndian.Uint32(data[16:20]))
		if size > int64(len(data)-20) {
			return ""
		}
		switch string(data[12:16]) {
		case "VP8 ":
			if size >= 10 && string(data[23:26]) == "\x9d\x01\x2a" {
				return "webp"
			}
		case "VP8L":
			if size >= 5 && data[20] == 0x2f {
				return "webp"
			}
		case "VP8X":
			if size == 10 && len(data) > 38 {
				return "webp"
			}
		}
		return ""
	}
	_, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	return kind
}

func (Resource) Upload(userID int64, filename string, file io.Reader) (Image, error) {
	data, err := io.ReadAll(io.LimitReader(file, MaxImageSize+1))
	if err != nil || len(data) == 0 || len(data) > MaxImageSize {
		return Image{}, invalid("图片不能为空且不能超过5MB")
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(filename)), ".")
	if ext == "jpg" {
		ext = "jpeg"
	}
	if ext == "" || ext != imageType(data) {
		return Image{}, invalid("请上传格式正确的 jpg、jpeg、png、gif 或 webp 图片")
	}
	key := make([]byte, 16)
	rand.Read(key)
	name := hex.EncodeToString(key) + "." + ext
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return Image{}, err
	}
	path := filepath.Join(uploadDir, name)
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return Image{}, err
	}
	_, err = dst.Write(data)
	if closeErr := dst.Close(); err == nil {
		err = closeErr
	}
	row := model.Resource{UserID: userID, Name: name, URL: "/" + uploadDir + "/" + name}
	if err == nil {
		err = model.DB.Create(&row).Error
	}
	if err != nil {
		_ = os.Remove(path)
		return Image{}, err
	}
	return Image{ID: row.ID, URL: row.URL}, nil
}

// 调用者已持有上传者行锁。只允许编辑当前帖子时保留它原有的图片。
func checkImages(tx *gorm.DB, user model.User, ids []int64, postID int64) error {
	if len(ids) == 0 {
		return nil
	}
	if len(ids) > 9 || !validIDs(ids) {
		return invalid("图片 ID 必须为不重复的正整数，最多9张")
	}
	var rows []model.Resource
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ? AND id IN ?", user.ID, ids).Order("id").Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) != len(ids) {
		return invalid("资源不存在或不是本人上传")
	}
	for _, r := range rows {
		if (user.AvatarID != nil && *user.AvatarID == r.ID) || (r.PostID != nil && *r.PostID != postID) {
			return invalid("资源已被占用")
		}
	}
	return nil
}
