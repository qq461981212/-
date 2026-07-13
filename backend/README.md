# VIP System Backend（Golang）

后端：Gin + GORM + MySQL  
表命名/字段命名遵循：复数表名 + 下划线字段名（`created_at` 等）。

## 本地运行

1. 复制环境变量文件并按需修改：
```bash
cp .env.example .env
```

2. 安装依赖并启动：
```bash
go mod tidy
go run ./cmd/server
```

3. 健康检查：
```bash
curl "http://127.0.0.1:8080/healthz"
```

## 零依赖启动（无需 MySQL/Docker）
若你只想快速体验（或网络/环境不方便拉起 MySQL），可切换为 SQLite：
```bash
cp .env.example .env
# 编辑 .env：DB_DRIVER="sqlite"
go mod tidy
go run ./cmd/server
```

## 生产配置要点

- `APP_ENV=prod` 时会拒绝默认 `JWT_SECRET=please-change-me` 和 `INIT_ADMIN_PASSWORD=admin123`。
- `DB_AUTO_MIGRATE` 在生产默认关闭；首次部署/升级可设置 `DB_RUN_MIGRATIONS=true` 执行受版本表约束的迁移。
- `ALLOW_SQLITE_FALLBACK` 生产建议为 `false`，避免 MySQL 异常时静默写入 SQLite。
- `PUBLIC_AUTH_DEBUG` 生产必须为 `false`，顾客端验证码需要通过通知通道发送。

## 默认账号
首次启动会自动初始化管理员（若数据库无用户）：
- 用户名：`admin`
- 密码：`admin123`

## 图片上传（本地存储）
本项目支持图片上传到本地目录，并通过静态路径访问：
- 上传接口：`POST /api/v1/uploads`（需要登录，`multipart/form-data`，字段名 `file`）
- 静态访问：`/uploads/...`

环境变量：
- `UPLOAD_DIR`：上传文件存储目录（默认 `./uploads`）
- `UPLOAD_MAX_MB`：单文件大小限制（默认 `5`）

## 顾客端手机号验证

敏感公共接口需要先完成手机号验证：

1. `POST /api/v1/public/auth_codes`，body：`{"phone":"138..."}`。
2. `POST /api/v1/public/auth_verify`，body：`{"phone":"138...","code":"123456"}`，返回短期 token。
3. 查询会员中心、预约列表、取消/改期/提醒、邀请码、评价提交时带上 `Authorization: Bearer <token>`。

示例：上传成功后接口会返回（data.url）：
```json
{"code":0,"message":"ok","data":{"url":"/uploads/images/2026/04/xxxx.jpg"}}
```
