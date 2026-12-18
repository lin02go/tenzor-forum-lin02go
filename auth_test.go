package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"template/model"
	"template/router"
)

// 使用真实 MySQL，并在测试结束时回滚全部测试数据。这个测试会暂时替换 model.DB，不能并行。
func TestUserFlow(t *testing.T) {
	db := model.DB
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	model.DB = tx
	defer func() {
		tx.Rollback()
		model.DB = db
	}()

	server := httptest.NewServer(router.NewServer().Handler)
	defer server.Close()
	client := server.Client()
	client.Jar, _ = cookiejar.New(nil)

	type reply struct {
		Success bool           `json:"success"`
		Code    int            `json:"code"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}
	call := func(method, route, body string, code int) reply {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+"/api/user/"+route, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out reply
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 200 || out.Success != (code == 0) || out.Code != code {
			t.Fatalf("%s: HTTP %d, success=%t, code=%d, message=%s", route, resp.StatusCode, out.Success, out.Code, out.Message)
		}
		if out.Data != nil {
			for _, field := range []string{"id", "studentNo", "nickname", "avatarId", "avatar", "level", "createdAt"} {
				if _, ok := out.Data[field]; !ok {
					t.Fatalf("missing %s", field)
				}
			}
			if len(out.Data) != 7 {
				t.Fatal("unexpected user fields")
			}
		}
		return out
	}
	no := fmt.Sprintf("98%09d", time.Now().Nanosecond())
	pw := strings.Repeat("好", 32)
	body := fmt.Sprintf(`{"studentNo":"%s","password":"%s","level":2}`, no, pw)
	if call("GET", "status", "", 6).Message != "请先登录" {
		t.Fatal("auth message")
	}
	call("DELETE", "logout", "", 6)
	call("POST", "register", `{"studentNo":"1234567890x","password":"123456"}`, 3)
	call("POST", "register", strings.Replace(body, pw, "12345", 1), 3)
	call("POST", "register", strings.Replace(body, pw, pw+"好", 1), 3)
	call("POST", "register", "{", 3)
	info := call("POST", "register", body, 0).Data
	if info["nickname"] != no || info["level"] != float64(1) || info["avatar"] != nil || info["avatarId"] != nil {
		t.Fatal("wrong registration defaults")
	}
	if call("POST", "register", body, 3).Message != "学号已被注册" {
		t.Fatal("duplicate message")
	}
	var u model.User
	if err := tx.Where("student_no = ?", no).First(&u).Error; err != nil {
		t.Fatal(err)
	}
	if len(u.PasswordHash) != 32 || len(u.PasswordSalt) != 16 || bytes.Equal(u.PasswordHash, []byte(pw)) {
		t.Fatal("password storage")
	}
	if err := tx.Model(&u).Update("nickname", "新"+no).Error; err != nil {
		t.Fatal(err)
	}
	if call("GET", "status?userId=0", "", 0).Data["nickname"] != "新"+no {
		t.Fatal("status must read current database values")
	}
	call("DELETE", "logout", "", 0)
	call("GET", "status", "", 6)
	bad := call("POST", "login", strings.Replace(body, pw, "wrong-password", 1), 2)
	unknown := call("POST", "login", strings.Replace(body, no, "97"+no[2:], 1), 2)
	if bad.Message != "学号或密码错误" || bad.Message != unknown.Message {
		t.Fatal("login failure messages")
	}
	call("GET", "status", "", 6)
	call("POST", "login", body, 0)
	if call("GET", "status", "", 0).Data["studentNo"] != no {
		t.Fatal("login cookie")
	}
	if err := tx.Delete(&u).Error; err != nil {
		t.Fatal(err)
	}
	call("GET", "status", "", 6)
	call("POST", "login", body, 2)
	call("POST", "register", body, 0)
}
