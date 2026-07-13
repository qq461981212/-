// uni-app 运行环境配置。
// HBuilderX 可在发行前将 VUE_APP_API_BASE_URL 配置为真实后端地址。
export const API_BASE_URL =
  (typeof process !== "undefined" && process.env && process.env.VUE_APP_API_BASE_URL) ||
  "http://127.0.0.1:8080/api/v1";
