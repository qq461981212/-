# 美甲美睫会员管理平台

单店版会员/预约/收银/库存/营销/员工/财务/报表系统。

## 目录

- `backend`：Gin + GORM 后端 API
- `web-admin`：Vue 3 + Vite 管理端与顾客 H5
- `frontend`：Uni-app 店员端骨架
- `docs`：功能清单与盘点文档

## 本地开发

后端：

```bash
cd backend
cp .env.example .env
# 本地零依赖可保持 DB_DRIVER=sqlite
go run ./cmd/server
```

管理端：

```bash
cd web-admin
npm ci
npm run dev
```

默认访问：

- 后端健康检查：`http://127.0.0.1:8080/healthz`
- 管理端：`http://127.0.0.1:5173`
- 默认账号：`admin / admin123`，仅限本地开发。

## Docker 部署

生产/准生产部署需要显式提供强密钥：

```bash
export MYSQL_ROOT_PASSWORD='change-this-root-password'
export JWT_SECRET='replace-with-at-least-32-random-characters'
export INIT_ADMIN_PASSWORD='replace-with-strong-admin-password'
export DB_RUN_MIGRATIONS=true
docker compose up -d --build
```

首次建库或升级表结构时设置 `DB_RUN_MIGRATIONS=true`。迁移完成后建议改为 `false` 并重启，避免误操作；生产环境默认不启用 `DB_AUTO_MIGRATE`。

## 安全约束

- 生产环境拒绝默认 `JWT_SECRET` 和 `admin123`。
- 顾客端会员资产、预约操作、邀请码和评价提交需要手机号验证码换取短期 token。
- 操作日志会脱敏手机号、密码、token、secret、验证码等字段。
- 上传图片会限制扩展名、MIME 类型和大小。
- 后端接口主要通过 RBAC 权限点控制，修改角色权限后需要用户重新登录刷新 token。
