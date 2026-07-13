import axios from 'axios'
import { clearToken, getToken } from './auth'
import { notify } from './feedback'

// 说明：
// - dev 环境通过 Vite proxy 代理到后端 http://127.0.0.1:8080
// - 统一后端返回：{ code, message, data }
export const api = axios.create({
  baseURL: '/api/v1',
  timeout: 15000,
})

let redirectingToLogin = false

function isLoginRequest(config) {
  return String(config?.url || '').includes('/auth/login')
}

function redirectToLogin(message = '登录已失效，请重新登录') {
  clearToken()
  notify(message, 'error')
  if (!redirectingToLogin && window.location.pathname !== '/login') {
    redirectingToLogin = true
    window.location.replace('/login')
  }
}

api.interceptors.request.use((config) => {
  const token = getToken()
  if (token) {
    config.headers = config.headers || {}
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (res) => {
    const body = res.data || {}
    if (body.code === 0) return body.data
    const msg = body.message || '请求失败'
    if (body.code === 40100 && !isLoginRequest(res.config)) {
      redirectToLogin(msg)
      return new Promise(() => {})
    }
    notify(msg, 'error')
    return Promise.reject(new Error(msg))
  },
  (err) => {
    const status = err?.response?.status
    // 后端统一用 200 返回业务码，这里主要兜底网络/代理错误
    if (status === 401 && !isLoginRequest(err?.config)) {
      redirectToLogin('登录已失效，请重新登录')
      return new Promise(() => {})
    }
    if (status === 403) {
      notify('无权限访问', 'error')
      return Promise.reject(err)
    }
    notify(err?.message || '网络错误', 'error')
    return Promise.reject(err)
  },
)
