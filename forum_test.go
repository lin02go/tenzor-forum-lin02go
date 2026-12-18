package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"template/model"
	"template/router"
	"template/service"
)

type apiClient struct {
	t    *testing.T
	url  string
	http *http.Client
}

func newClient(t *testing.T, server string) apiClient {
	jar, _ := cookiejar.New(nil)
	return apiClient{t, server, &http.Client{Jar: jar, Timeout: 10 * time.Second}}
}

func (a apiClient) request(method, path, ctype string, body io.Reader, want int) any {
	a.t.Helper()
	req, err := http.NewRequest(method, a.url+"/api"+path, body)
	if err != nil {
		a.t.Fatal(err)
	}
	req.Header.Set("Content-Type", ctype)
	resp, err := a.http.Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer resp.Body.Close()
	var r struct {
		Success *bool
		Code    int
		Message string
		Data    any
	}
	err = json.NewDecoder(resp.Body).Decode(&r)
	if err != nil || resp.StatusCode != 200 || r.Success == nil || *r.Success != (want == 0) || r.Code != want || (want != 0 && r.Message == "") {
		a.t.Fatalf("%s %s: want code %d, got HTTP %d code %d %s err=%v", method, path, want, resp.StatusCode, r.Code, r.Message, err)
	}
	return r.Data
}

func (a apiClient) call(method, path, body string, want int) map[string]any {
	a.t.Helper()
	data := a.request(method, path, "application/json", strings.NewReader(body), want)
	if data == nil {
		return nil
	}
	return data.(map[string]any)
}

func (a apiClient) upload(filename string, raw []byte, want int) int {
	a.t.Helper()
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", filename)
	if err != nil {
		a.t.Fatal(err)
	}
	part.Write(raw)
	form.Close()
	data := a.request("POST", "/upload", form.FormDataContentType(), &buf, want)
	if want != 0 {
		return 0
	}
	obj := data.(map[string]any)
	url := obj["url"].(string)
	if !strings.HasPrefix(url, "/static/uploads/") || strings.Contains(url, filename) {
		a.t.Fatal("bad image URL")
	}
	resp, err := a.http.Get(a.url + url)
	if err != nil {
		a.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != 200 || !bytes.Equal(b, raw) {
		a.t.Fatal("cannot retrieve uploaded image")
	}
	return int(obj["id"].(float64))
}

func (a apiClient) boardCount(id int, want int) {
	a.t.Helper()
	list := a.request("GET", "/boards", "", nil, 0).([]any)
	for _, item := range list {
		v := item.(map[string]any)
		if v["id"] == float64(id) {
			if v["postCount"] != float64(want) {
				a.t.Fatalf("board count %v, expected %d", v, want)
			}
			return
		}
	}
	a.t.Fatal("board missing")
}

func TestForumFlow(t *testing.T) {
	t.Chdir(t.TempDir())
	db := model.DB
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	model.DB = tx
	defer func() { tx.Rollback(); model.DB = db }()
	server := httptest.NewServer(router.NewServer().Handler)
	defer server.Close()
	guest, owner, peer, admin := newClient(t, server.URL), newClient(t, server.URL), newClient(t, server.URL), newClient(t, server.URL)
	tag := fmt.Sprintf("%09d", time.Now().Nanosecond())
	login := func(prefix string) string {
		return fmt.Sprintf(`{"studentNo":"%s%s","password":"test123"}`, prefix, tag)
	}
	if err := service.EnsureAdmin("91"+tag, "test123"); err != nil {
		t.Fatal(err)
	}
	admin.call("POST", "/user/login", login("91"), 0)
	owner.call("POST", "/user/register", login("92"), 0)
	peer.call("POST", "/user/register", login("93"), 0)
	if service.EnsureAdmin("93"+tag, "test123") == nil {
		t.Fatal("ordinary account promoted")
	}
	for _, v := range []string{"GET /user/posts", "PUT /user/update", "POST /posts", "PUT /posts/1", "DELETE /posts/1", "POST /upload", "POST /boards", "POST /posts/1/comments", "DELETE /comments/1", "PUT /posts/1/status"} {
		method, path, _ := strings.Cut(v, " ")
		guest.call(method, path, "{}", 6)
	}
	owner.call("POST", "/boards", "{}", 7)
	admin.call("POST", "/boards", `{"name":"  "}`, 3)
	board := fmt.Sprintf(`{"name":"校区%s"}`, tag)
	first := admin.call("POST", "/boards", board, 0)
	if first["description"] != nil || first["postCount"] != float64(0) {
		t.Fatal(first)
	}
	admin.call("POST", "/boards", board, 3)
	b1 := int(first["id"].(float64))
	b2 := int(admin.call("POST", "/boards", fmt.Sprintf(`{"name":"美食%s","description":"食堂"}`, tag), 0)["id"].(float64))
	guest.boardCount(b1, 0)
	var pngFile bytes.Buffer
	if err := png.Encode(&pngFile, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	owner.call("POST", "/upload", "", 3)
	owner.upload("a.png", []byte("abc"), 3)
	owner.upload("a.jpg", pngFile.Bytes(), 3)
	owner.upload("a.png", make([]byte, service.MaxImageSize+1), 3)
	var jpgFile, gifFile bytes.Buffer
	pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if err := jpeg.Encode(&jpgFile, pixel, nil); err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(&gifFile, pixel, nil); err != nil {
		t.Fatal(err)
	}
	owner.upload("photo.JPG", jpgFile.Bytes(), 0)
	owner.upload("photo.jpeg", jpgFile.Bytes(), 0)
	owner.upload("photo.gif", gifFile.Bytes(), 0)
	webp, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if err != nil {
		t.Fatal(err)
	}
	owner.upload("photo.webp", webp, 0)
	owner.upload("truncated.webp", webp[:24], 3)
	avatar := owner.upload("avatar.png", pngFile.Bytes(), 0)
	i1 := owner.upload("photo.png", pngFile.Bytes(), 0)
	i2 := owner.upload("photo.png", pngFile.Bytes(), 0)
	useAvatar := func(id int) string { return fmt.Sprintf(`{"avatarId":%d}`, id) }
	peer.call("PUT", "/user/update", useAvatar(avatar), 3)
	owner.call("PUT", "/user/update", useAvatar(avatar), 0)
	owner.call("PUT", "/user/update", `{"avatarId":null}`, 3)
	owner.call("PUT", "/user/update", `{"nickname":"   "}`, 3)
	name := fmt.Sprintf(`{"nickname":"昵称%s","level":2}`, tag)
	profile := owner.call("PUT", "/user/update", name, 0)
	if profile["avatar"] == nil || profile["avatarId"] != float64(avatar) || profile["level"] != float64(1) {
		t.Fatal(profile)
	}
	owner.call("PUT", "/user/update", name, 0)
	owner.call("PUT", "/user/update", "{}", 0)
	peer.call("PUT", "/user/update", name, 3)

	page := "?page=1&limit=20"
	filter := fmt.Sprintf("/posts%s&boardId=%d", page, b1)
	for _, query := range []string{"", "?page=0&limit=1", "?page=1&limit=21", page + "&boardId=0", page + "&boardId=x"} {
		guest.call("GET", "/posts"+query, "", 3)
	}
	guest.call("GET", "/posts"+page+"&boardId=9223372036854775807", "", 2)
	create := func(boards, imgs string) string {
		return fmt.Sprintf(`{"title":" 标题 ","content":" 内容 ","boardIds":[%s],"imageIds":[%s]}`, boards, imgs)
	}
	boards := fmt.Sprintf("%d,%d", b2, b1)
	images := fmt.Sprintf("%d,%d", i2, i1)
	owner.call("POST", "/posts", create("", ""), 3)
	owner.call("POST", "/posts", create(boards, "1,2,3,4,5,6,7,8,9,10"), 3)
	owner.call("POST", "/posts", strings.Replace(create(boards, ""), " 标题 ", strings.Repeat("题", 101), 1), 3)
	owner.call("POST", "/posts", strings.Replace(create(boards, ""), " 内容 ", strings.Repeat("字", 5001), 1), 3)
	owner.call("POST", "/posts", create(fmt.Sprintf("%d,%d", b1, b1), ""), 3)
	owner.call("POST", "/posts", create(boards+",9223372036854775807", ""), 3)
	owner.call("POST", "/posts", create(boards, fmt.Sprint(avatar)), 3)
	peer.call("POST", "/posts", create(boards, images), 3)
	draft := owner.call("POST", "/posts", create(boards, images), 0)
	if draft["title"] != "标题" || draft["content"] != "内容" || draft["status"] != float64(1) ||
		draft["boards"].([]any)[0].(map[string]any)["id"] != float64(b1) ||
		draft["images"].([]any)[0].(map[string]any)["id"] != float64(i1) {
		t.Fatal(draft)
	}
	path := fmt.Sprintf("/posts/%.0f", draft["id"])
	status, comments := path+"/status", path+"/comments"
	owner.call("POST", "/posts", create(boards, images), 3)
	owner.call("PUT", "/user/update", useAvatar(i1), 3)
	guest.call("GET", path, "", 2)
	peer.call("GET", path, "", 2)
	admin.call("GET", path, "", 2)
	owner.call("GET", path, "", 0)
	owner.call("GET", comments+page, "", 2)
	owner.call("POST", comments, `{"content":"x"}`, 5)
	if len(owner.call("GET", filter, "", 0)["list"].([]any)) != 0 {
		t.Fatal("draft leaked")
	}
	if owner.call("GET", "/user/posts"+page, "", 0)["total"] != float64(1) {
		t.Fatal("unexpected owner list")
	}
	guest.boardCount(b1, 0)
	peer.call("PUT", path, "{}", 7)
	peer.call("DELETE", path, "", 7)
	admin.call("PUT", status, `{"status":2}`, 7)
	owner.call("PUT", status, `{"status":1}`, 3)
	owner.call("PUT", status, `{"status":3}`, 5)
	owner.call("PUT", path, "{}", 0)
	owner.call("PUT", path, `{"boardIds":[]}`, 3)
	owner.call("PUT", path, `{"imageIds":null}`, 3)
	owner.call("PUT", path, `{"title":"不应写入","imageIds":[0]}`, 3)
	edited := owner.call("PUT", path, fmt.Sprintf(`{"boardIds":[%d],"imageIds":[]}`, b2), 0)
	if len(edited["images"].([]any)) != 0 || len(edited["boards"].([]any)) != 1 || edited["title"] != "标题" {
		t.Fatal(edited)
	}
	owner.call("PUT", path, fmt.Sprintf(`{"imageIds":[%s],"boardIds":[%s]}`, images, boards), 0)
	owner.call("PUT", path, fmt.Sprintf(`{"imageIds":[%d]}`, i1), 0)
	pub := owner.call("PUT", status, `{"status":2}`, 0)
	if pub["status"] != float64(2) || len(pub["images"].([]any)) != 1 {
		t.Fatal(pub)
	}
	guest.call("GET", path, "", 0)
	guest.boardCount(b1, 1)
	list := guest.call("GET", filter, "", 0)
	brief := list["list"].([]any)[0].(map[string]any)
	if len(brief) != 6 || len(brief["boards"].([]any)) != 2 || list["total"] != float64(1) {
		t.Fatal(brief)
	}
	owner.call("PUT", path, `{"title":"test"}`, 5)
	owner.call("PUT", status, `{"status":2}`, 5)
	peer.call("POST", comments, `{"content":" "}`, 3)
	peer.call("POST", comments, fmt.Sprintf(`{"content":"%s"}`, strings.Repeat("字", 1001)), 3)
	c1 := peer.call("POST", comments, `{"content":" 楼一 "}`, 0)
	owner.call("POST", comments, `{"content":"楼二"}`, 0)
	cl := guest.call("GET", comments+"?page=1&limit=1", "", 0)
	if cl["total"] != float64(2) || cl["list"].([]any)[0].(map[string]any)["content"] != "楼一" {
		t.Fatal(cl)
	}
	cp := fmt.Sprintf("/comments/%.0f", c1["id"])
	admin.call("DELETE", cp, "", 7)
	peer.call("DELETE", cp, "", 0)
	peer.call("DELETE", cp, "", 2)
	owner.call("PUT", status, `{"status":3}`, 0)
	owner.call("PUT", status, `{"status":2}`, 5)
	peer.call("POST", comments, `{"content":"x"}`, 5)
	guest.call("GET", comments+page, "", 0)
	guest.boardCount(b1, 1)
	admin.call("DELETE", path, "", 0)
	owner.call("DELETE", path, "", 2)
	guest.call("GET", path, "", 2)
	guest.call("GET", comments+page, "", 2)
	guest.boardCount(b1, 0)
	var count int64
	for _, row := range []any{&model.Comment{}, &model.PostBoard{}} {
		if err := tx.Model(row).Where("post_id = ?", draft["id"]).Count(&count).Error; err != nil || count != 0 {
			t.Fatalf("orphan %T", row)
		}
	}
	owner.call("PUT", "/user/update", useAvatar(i1), 3)
	owner.call("PUT", "/user/update", useAvatar(i2), 0)
	another := owner.call("POST", "/posts", create(boards, ""), 0)
	owner.call("DELETE", fmt.Sprintf("/posts/%.0f", another["id"]), "", 0)
}
