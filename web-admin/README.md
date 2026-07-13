# Web Admin

Vue 3 + Vite 管理端，包含门店后台与 `/c` 顾客 H5 页面。

## 本地运行

```bash
npm ci
npm run dev
```

开发服务默认监听 `5173`，并通过 `vite.config.js` 将 `/api/v1`、`/uploads`、`/healthz` 代理到 `http://127.0.0.1:8080`。

## 构建

```bash
npm run build
npm run preview
```

## 顾客 H5 验证

会员中心、我的预约、邀请码和评价提交会先调用：

- `POST /api/v1/public/auth_codes`
- `POST /api/v1/public/auth_verify`

本地后端 `PUBLIC_AUTH_DEBUG=true` 时会在响应里返回 `debug_code`，页面会把它作为验证码输入框默认值。生产环境必须关闭 debug，并配置通知通道。
