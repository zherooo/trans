import { defineStore } from 'pinia'
import { ref } from 'vue'
import { login as apiLogin, register as apiRegister, logout as apiLogout } from '@/api/auth'
import { ElMessage } from 'element-plus'

export const useUserStore = defineStore('user', () => {
  const token = ref(localStorage.getItem('token') || '')
  const userInfo = ref(null)
  const showDialog = ref(false)
  const isLoginMode = ref(true) // true: 登录，false: 注册

  const username = ref('')
  const password = ref('')
  const email = ref('')

  async function login() {
    try {
      const data = await apiLogin({
        username: username.value,
        password: password.value,
      })
      
      token.value = data.token
      localStorage.setItem('token', data.token)
      ElMessage.success('登录成功')
      showDialog.value = false
      username.value = ''
      password.value = ''
      return true
    } catch (error) {
      ElMessage.error(error.message || '登录失败')
      return false
    }
  }

  async function register() {
    try {
      await apiRegister({
        username: username.value,
        password: password.value,
        email: email.value,
      })
      
      ElMessage.success('注册成功，请登录')
      isLoginMode.value = true
      username.value = ''
      password.value = ''
      email.value = ''
      return true
    } catch (error) {
      ElMessage.error(error.message || '注册失败')
      return false
    }
  }

  async function logout() {
    try {
      await apiLogout()
    } catch (error) {
      console.error('登出错误:', error)
    } finally {
      token.value = ''
      userInfo.value = null
      localStorage.removeItem('token')
      ElMessage.success('已登出')
    }
  }

  function setShowDialog(value) {
    showDialog.value = value
  }

  function setIsLoginMode(value) {
    isLoginMode.value = value
  }

  const isLoggedIn = () => !!token.value

  return {
    token,
    userInfo,
    showDialog,
    isLoginMode,
    username,
    password,
    email,
    login,
    register,
    logout,
    setShowDialog,
    setIsLoginMode,
    isLoggedIn,
  }
})
