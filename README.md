# Tenzor Forum 后端

基于 [xjtu-tenzor/tz-gin-template](https://github.com/xjtu-tenzor/tz-gin-template/tree/e07b636) 实现校园论坛的 18 个接口。环境为 Go 1.25+ 和 MySQL 8.4，开发入口为 `http://127.0.0.1:8088/api`。接口使用 Session / Cookie，JSON 业务响应均为 HTTP 200。原始模板说明保留在 [README-template.md](README-template.md)。

## Windows 快速审核

在有 `go.mod` 的目录打开 PowerShell。当前工作区在项目外的 `work` 中已准备免安装 MySQL 和 tz-gin CLI。

**先测试，再启动**。这两条命令依次执行，测试结束后会停止测试进程。

```powershell
powershell.exe -NoProfile -File .\start-local.ps1 -Check
powershell.exe -NoProfile -File .\start-local.ps1 -Hot
```

- `-Check` 使用单独的 `tenzor_forum_check` 库，执行 `go test -p 1 -count=1 ./...` 和 `go vet ./...`。常规接口测试回滚数据，真实并发测试会在专用检查库留下模拟记录。此模式不操作日常练习库中的表。
- `-Hot` 在独立练习库 `tenzor_forum` 上运行 `tz-gin run`。不加参数则使用 `go run .`。两种方式都用本机 8088 和 13388 端口。Ctrl+C 停止，MySQL 数据保留。只运行一种启动方式。CLI 退出会清理项目的 `tmp`，不要把个人文件放进去。
- **只拿到了 ZIP** 时，在解压后的项目目录首次运行 `powershell.exe -NoProfile -File .\start-local.ps1 -DownloadMySQL -Check`，再运行 `powershell.exe -NoProfile -File .\start-local.ps1`。下载来自 [MySQL 官方站](https://dev.mysql.com/downloads/mysql/8.4.html?os=3)，约 268 MB，要求 Windows x64。也可以用 `-MySqlHome 'D:\mysql-8.4.13.1-winx64'` 指向对应的解压目录。源码包不含数据库和 CLI。
- 脚本只启动本机临时进程，不注册系统服务。第一次初始化时，MySQL 可能打印临时空密码警告。正常启动时会在接收请求前执行初始化 SQL 设置随机密码。数据和本机配置位于 `.local/`，不要提交或分享这个目录。数据库启动日志在 `.local/mysql.err`。
- 启动后浏览器访问 [当前用户](http://127.0.0.1:8088/api/user/status)，未登录时应看到 `code=6`。第二个 PowerShell 窗口运行 `powershell.exe -NoProfile -File .\smoke.ps1` 可复测注册到登出的六个请求。它会创建模拟账号，第四行的 `success=False code=6` 是预期结果。

## 管理员和首个板块

启动脚本把管理员学号和随机密码保存在本机 `.local/forum-admin.json`。默认学号为 `90000000001`。首次启动时服务读取这两个值并创建等级 2 的管理员，后续启动会校验原账号。若已存在同学号普通用户，或密码与原配置不符，服务会提示冲突并停止，保留原有账号和权限。注册接口固定创建等级 1 的普通用户。

板块初始为空。保持服务运行，在第二个窗口的项目目录运行下列命令，使用本机配置登录并创建第一个板块。相同板块名只创建一次。

```powershell
$api = 'http://127.0.0.1:8088/api'
$admin = New-Object Microsoft.PowerShell.Commands.WebRequestSession
$account = Get-Content .\.local\forum-admin.json -Raw
Invoke-RestMethod "$api/user/login" -Method Post -Body $account -ContentType 'application/json' -WebSession $admin
$board = @{ name = '校园生活' } | ConvertTo-Json
Invoke-RestMethod "$api/boards" -Method Post -ContentType 'application/json; charset=utf-8' -Body ([Text.Encoding]::UTF8.GetBytes($board)) -WebSession $admin
Invoke-RestMethod "$api/boards" | ConvertTo-Json -Depth 5
```

### 普通用户发帖

在同一个窗口使用另一个 Cookie 容器。示例从现有板块读取 ID，发帖时不传作者、身份等级或状态。只用测试密码。

```powershell
$user = New-Object Microsoft.PowerShell.Commands.WebRequestSession
$no = '88' + (Get-Random -Minimum 100000000 -Maximum 1000000000)
$body = @{studentNo=$no; password='LocalDemo123'} | ConvertTo-Json
Invoke-RestMethod "$api/user/register" -Method Post -WebSession $user -ContentType 'application/json' -Body $body
$boardId = (Invoke-RestMethod "$api/boards").data[0].id
$form = @{title='First post'; content='Hello forum'; boardIds=@($boardId)} | ConvertTo-Json
$draft = Invoke-RestMethod "$api/posts" -Method Post -WebSession $user -ContentType 'application/json' -Body $form
$id = $draft.data.id
Invoke-RestMethod "$api/posts/$id"                       # 游客看草稿，code=2
Invoke-RestMethod "$api/posts/$id" -WebSession $user     # 作者能看到草稿
Invoke-RestMethod "$api/posts/$id/status" -Method Put -WebSession $user -ContentType 'application/json' -Body '{"status":2}'
Invoke-RestMethod "$api/posts/$id/comments" -Method Post -WebSession $user -ContentType 'application/json' -Body '{"content":"Hello"}'
Invoke-RestMethod "$api/posts/$id/status" -Method Put -WebSession $user -ContentType 'application/json' -Body '{"status":3}'
Invoke-RestMethod "$api/posts/$id/comments?page=1&limit=10" | ConvertTo-Json -Depth 6
```

切换用户时请使用不同的 Cookie 容器。浏览器、Apifox、PowerShell 默认各自保存 Cookie。不要混用 localhost 和 127.0.0.1。

## 自行配置 MySQL 和 CLI

已有 MySQL 时可以不使用 PowerShell 脚本。使用空练习库并授予开发账户该库内的建表、修改表、索引、外键和数据读写权限。启动会自动迁移，请勿指向其他业务库，也无需导入模板中的旧示例 SQL。

```sql
CREATE DATABASE tenzor_forum CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

复制 `.env.example` 为 `.env`，保留已有的本地配置。停止脚本后在根目录运行 `go run .`。如需热更新，安装 [社团 CLI](https://github.com/xjtu-tenzor/tz-gin)，在项目根目录用 `tz-gin run` 启动。

```powershell
go install github.com/xjtu-tenzor/tz-gin@v0.5.19
$env:Path += ";" + (Join-Path (go env GOPATH) 'bin')
tz-gin -v
tz-gin run
```

| 环境变量 | 配置说明 |
| --- | --- |
| APP_MYSQL_HOST / PORT / NAME / USER / PASS | 分别填写地址、端口、库名、用户名和密码，五个完整键名见 `.env.example` |
| APP_SECRET | 使用独立随机长字符串作为 Cookie 签名密钥。变更后需重新登录 |
| APP_ADMIN_STUDENT_NO / APP_ADMIN_PASSWORD | 管理员学号为 11 位数字，密码 6 至 32 个字符。首次启动前请设置两项。若两者均为空，跳过管理员初始化 |
| APP_LANGUAGE / APP_LOG_LEVEL | 推荐 zh 和 info。日志目录为 log，使用模拟数据，不要分享日志 |
| APP_PROD | 开发时不要设置。模板把任意非空值（包括 false）当作生产模式，该模式不自动建表并要求 HTTPS Cookie |
| APP_ALLOW_ORIGINS / APP_ALLOW_HEADERS | 沿用模板 CORS 配置。此作业只做本地接口测试 |

## 接口速查

所有路径统一加 `/api`。请求体使用 JSON，只有上传使用 multipart/form-data。分页要求 `page≥1`，`limit` 为 1–20，空列表为 `[]`。失败时读取 `code` 和 `message`。

| 方法与路径 | 身份 | 重点 |
| --- | --- | --- |
| POST /user/register | 公开 | studentNo、password。默认昵称为学号，自动登录 |
| POST /user/login | 公开 | 账号不存在与密码错误均为 2 |
| DELETE /user/logout | 登录 | 清空 Session，令客户端 Cookie 到期 |
| GET /user/status | 登录 | 从数据库查询最新用户信息 |
| PUT /user/update | 登录 | nickname、avatarId 按需传入。头像只能替换 |
| GET /user/posts | 登录 | 分页，包含自己的草稿 |
| POST /upload | 登录 | file，jpg、jpeg、png、gif、webp，≤5 MiB |
| GET /boards | 公开 | 不分页，创建时间正序，帖子数排除草稿及软删记录 |
| POST /boards | 管理员 | name 必填，description 可选 |
| GET /posts | 公开 | 分页，可按 boardId 筛选。公开列表不含草稿 |
| GET /posts/:postID | 可选登录 | 仅作者能看草稿，其他用户均为 2 |
| POST /posts | 登录 | title、content、boardIds，imageIds 可选。创建为草稿 |
| PUT /posts/:postID | 作者 | 仅编辑草稿，省略字段不改，imageIds 传 [] 清空 |
| PUT /posts/:postID/status | 作者 | status 只能为 2 或 3，状态仅能 1 → 2 → 3 |
| DELETE /posts/:postID | 作者或管理员 | 同事务软删帖子、评论和板块关联，保留资源 |
| GET /posts/:postID/comments | 公开 | 分页、正序。草稿即使作者访问也为 2 |
| POST /posts/:postID/comments | 登录 | content 为 1–1000 字。草稿及已结帖为 5 |
| DELETE /comments/:commentID | 评论作者 | 管理员不能代删他人评论 |

## 审核代码的顺序

1. 从 [路由](router/router.go) 看权限分组。只有建板块用 `CheckRole(2)`。已登录用户通过 `CheckRole(1)` 后，控制器取 Session 中的身份，服务层判断作者权限。详情允许匿名，非作者查询草稿按不存在处理。
2. 对照 [模型](model/forum.go) 和 [建表](model/init.go)。6 张表、8 个外键。头像和帖子资源形成循环引用，资源侧外键等所有表创建完成再加入。所有模型嵌入 BaseModel。用户学号、昵称、板块名及帖子与板块的关系均使用生成列 `active_marker` 和联合唯一索引。有效记录标记为 1，软删除后为 NULL，使同名新记录可再次创建。
3. 查看 [用户](service/user.go)、[资料](service/profile.go) 和 [图片](service/resource.go)。用户密码采用随机盐与 [Argon2id](https://pkg.go.dev/golang.org/x/crypto/argon2)，服务层单独组装响应字段。图片随机命名，写库失败会清理刚创建的文件。替换头像与发帖绑定图片时先锁上传者，再检查资源归属和占用。
4. 查看 [帖子写入](service/post_write.go) 和 [评论](service/comment.go)。编辑、流转、评论和删帖先锁帖子再判断状态。有两种锁时遵循先用户、后帖子的顺序。删帖时的多个软删除在单个事务里提交，避免部分成功。资源文件保持原样。
5. 查看 [帖子查询](service/post_read.go) 和 [板块](service/board.go)。查询按页批量预加载作者和头像，用一条关联查询读取整页板块。板块筛选使用 EXISTS。板块计数用 LEFT JOIN 和聚合，保留计数为零的板块。可执行 [只读检查 SQL](sql/review.sql) 查看外键、两个方向的 EXPLAIN、孤立评论及资源重复占用。

## 测试和已知限制

- [登录测试](auth_test.go) 使用真实 Cookie 容器，验证注册、重复注册、中文密码边界、资料刷新、登出和软删除后再注册。
- [论坛测试](forum_test.go) 通过 HTTP 验证游客、作者、其他用户和管理员的操作。包含图片上传回读、资料、筛选、分页、编辑、状态流转、板块计数、评论和级联软删除。
- [并发测试](concurrency_test.go) 仅在 `tenzor_forum_check` 执行，验证并发注册、同时发布、删帖或结帖与评论同时发生、头像和帖子争用同一资源。手动运行测试需将数据库配置导出为环境变量，使用 `go test -p 1 -count=1 ./...`，避免不同包首次迁移时互相竞争。
- 本地约定为昵称上限 128 字、JSON 请求体上限 1 MiB。图片检查文件扩展名与格式头，JPEG、GIF、PNG 读取图像配置，WebP 校验 RIFF 与首块结构。没有做完整像素解码。静态图片按题意可直接通过 URL 访问。
- 模板 CookieStore 把登录信息存于签名 Cookie，开发会话有效期 30 分钟。服务端没有旧 Cookie 撤销列表，登出会使当前客户端的 Cookie 过期。库中直接修改等级需要重新登录。此配置仅用于本机考核。

## 相对模板的修改清单

- 入口 `main.go` 检查默认密钥、初始化管理员，开发模式只监听 127.0.0.1。开发环境补充 `.env.example`、Windows 脚本和 `.gitignore`，忽略密钥、日志、数据库及上传目录，保留 go.sum。原有 MySQL 驱动与 x/crypto 改为直接引用，未新增第三方模块或变更版本。
- `model/init.go` 注册全部模型、外键和唯一索引，检查迁移错误，启用参数化数据库日志。`model/resource-example.go` 上传者 ID 改为 int64，新增可空的帖子 ID。
- 在 `router/router.go`、`controller/controller.go`、`service/service.go` 注册业务路由、控制器和服务。新增论坛错误中间件以对齐考核消息，保留 `controller.Response` 和 HTTP 200。原示例继续使用模板中间件，论坛组不记录请求正文或 Cookie。
- 按考核说明，仅在 `controller/session.go` 的 `SessionClear` 设置同路径及 MaxAge=-1。保留模板的登录等级校验。新增 `service/validator` 学号规则和翻译，新增 `logger/forum.go` 与 `middleware/forum_audit.go` 记录写操作的身份、路由、路径资源 ID 和结果码。
