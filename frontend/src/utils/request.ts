import axios from 'axios'

const AUTH_HEADER = 'Authorization'

const api = axios.create({
  baseURL: `${import.meta.env.BASE_URL}api`,
  timeout: 10000,
})

// 请求拦截器
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    // 飞牛网关会把 Authorization 当作它自己的会话令牌并提前拒绝；
    // 网关版改用独立应用头，直连版保持原有 Authorization 协议。
    const header = import.meta.env.VITE_FNOS_APP === 'true' ? 'X-App-Token' : AUTH_HEADER
    config.headers[header] = token
  }
  return config
})

// 响应拦截器
api.interceptors.response.use(
  (response) => response.data,
  (error) => {
    const hadToken = Boolean(localStorage.getItem('token'))
    const requestUrl = String(error.config?.url || '')
    const isLoginRequest = ['/auth/login', '/auth/fnos/login', '/auth/fnos/bind'].some((path) => requestUrl.endsWith(path))
    if (error.response?.status === 401 && hadToken && !isLoginRequest) {
      localStorage.removeItem('token')
      window.location.href = `${import.meta.env.BASE_URL}login`
    }
    return Promise.reject(error)
  }
)

export default api
