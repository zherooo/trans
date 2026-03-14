import axios from 'axios'

const request = axios.create({
  baseURL: '/api',
  timeout: 30000,
})

// 请求拦截器
request.interceptors.request.use(
  config => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  error => {
    return Promise.reject(error)
  }
)

// 响应拦截器
request.interceptors.response.use(
  response => {
    const res = response.data
    if (res.code !== 0) {
      return Promise.reject(new Error(res.msg || '请求失败'))
    }
    return res.data
  },
  error => {
    // 处理 HTTP 错误状态码
    if (error.response) {
      const res = error.response.data
      if (res && res.msg) {
        return Promise.reject(new Error(res.msg))
      }
      if (error.response.status === 500) {
        return Promise.reject(new Error('服务器内部错误，请稍后重试'))
      }
      if (error.response.status === 404) {
        return Promise.reject(new Error('请求的资源不存在'))
      }
      if (error.response.status === 429) {
        return Promise.reject(new Error('请求过于频繁，请稍后重试'))
      }
    }
    // 网络错误
    if (error.message && error.message.includes('Network Error')) {
      return Promise.reject(new Error('网络连接失败，请检查网络'))
    }
    return Promise.reject(new Error(error.message || '请求失败'))
  }
)

export default request
