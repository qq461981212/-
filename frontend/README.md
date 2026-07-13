# VIP System Frontend（Uni-app + uView）

目标：同时覆盖 **店员端（H5）** 与 **顾客端（微信小程序）**。  
当前先搭基础骨架与“美甲行业更美丽”的主题风格（柔和渐变 + 卡片化）。

## 运行说明

由于 Uni-app 通常使用 HBuilderX 或 uni-app CLI 运行，本仓库先提供**可导入 HBuilderX 的基础项目结构**：
- `pages.json`：页面路由
- `manifest.json`：应用配置
- `uni.scss`：全局主题（建议在此维护主色与圆角、阴影等视觉规范）
- `utils/request.js`：请求封装（JWT Token）
- `config.js`：API 地址配置，HBuilderX 发行前可通过 `VUE_APP_API_BASE_URL` 指向真实后端

## 推荐 UI 方案（uView）
你选择的是 **uView UI**。如果你用的是 Vue3 体系，通常会选 **uview-plus**（uView 的 Vue3 版本）。

当前页面已接入主要后台接口；若后续明确使用 Vue3 + CLI，可再补 `uview-plus` 依赖、自动构建脚本和小程序发行配置。
