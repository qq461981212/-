/**
 * 请求封装（适用于 H5 / 小程序）
 * - 自动带上 JWT Token（Authorization: Bearer xxx）
 * - 统一错误提示
 */

import { API_BASE_URL } from "../config";

const BASE_URL = API_BASE_URL;

function getToken() {
  return uni.getStorageSync("token") || "";
}

export function request(options) {
  const token = getToken();

  return new Promise((resolve, reject) => {
    uni.request({
      url: BASE_URL + options.url,
      method: options.method || "GET",
      data: options.data || {},
      header: {
        "Content-Type": "application/json",
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(options.header || {})
      },
      success(res) {
        // 后端统一返回：{ code, message, data }
        if (res.statusCode >= 200 && res.statusCode < 300) {
          const body = res.data || {};
          if (body.code === 0) {
            resolve(body.data);
            return;
          }
          uni.showToast({ title: body.message || "请求失败", icon: "none" });
          reject(body);
          return;
        }
        uni.showToast({ title: "请求失败", icon: "none" });
        reject(res);
      },
      fail(err) {
        uni.showToast({ title: "网络错误", icon: "none" });
        reject(err);
      }
    });
  });
}
