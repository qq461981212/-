import axios from 'axios'
import { notify } from './feedback'

// 顾客端公共接口（无需登录）
export const publicApi = axios.create({
  baseURL: '/api/v1/public',
  timeout: 15000,
})

publicApi.interceptors.response.use(
  (res) => {
    const body = res.data || {}
    if (body.code === 0) return body.data
    const msg = body.message || '请求失败'
    notify(msg, 'error')
    return Promise.reject(new Error(msg))
  },
  (err) => {
    notify(err?.message || '网络错误', 'error')
    return Promise.reject(err)
  },
)
