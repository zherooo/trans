<template>
  <div class="home-container">
    <!-- 顶部导航栏 -->
    <header class="header">
      <div class="header-content">
        <h1 class="logo">Web 翻译系统</h1>
        
        <div class="header-actions">
          <template v-if="userStore.isLoggedIn()">
            <span class="username">{{ userStore.username }}</span>
            <el-button link type="primary" @click="handleLogout">
              登出
            </el-button>
          </template>
          <el-button 
            v-else 
            type="primary" 
            @click="handleLogin"
          >
            登录/注册
          </el-button>
        </div>
      </div>
    </header>

    <!-- 主要内容区域 -->
    <main class="main-content">
      <TranslatePanel />
      
      <div class="history-section" v-if="userStore.isLoggedIn()">
        <HistoryList />
      </div>
    </main>

    <!-- 登录/注册对话框 -->
    <el-dialog
      v-model="userStore.showDialog"
      :title="userStore.isLoginMode ? '用户登录' : '用户注册'"
      width="400px"
      @closed="handleDialogClosed"
    >
      <el-form :model="form" label-width="80px">
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" placeholder="请输入用户名" />
        </el-form-item>
        
        <el-form-item label="密码" required>
          <el-input 
            v-model="form.password" 
            type="password" 
            placeholder="请输入密码"
            show-password
          />
        </el-form-item>
        
        <el-form-item 
          v-if="!userStore.isLoginMode" 
          label="邮箱"
        >
          <el-input 
            v-model="form.email" 
            type="email" 
            placeholder="请输入邮箱（选填）"
          />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="userStore.setShowDialog(false)">取消</el-button>
          <el-button 
            type="primary" 
            :loading="submitting"
            @click="handleSubmit"
          >
            {{ userStore.isLoginMode ? '登录' : '注册' }}
          </el-button>
          
          <div class="switch-mode">
            <span v-if="userStore.isLoginMode">
              还没有账号？
              <el-button link type="primary" @click="userStore.setIsLoginMode(false)">
                立即注册
              </el-button>
            </span>
            <span v-else>
              已有账号？
              <el-button link type="primary" @click="userStore.setIsLoginMode(true)">
                立即登录
              </el-button>
            </span>
          </div>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import TranslatePanel from '@/components/TranslatePanel.vue'
import HistoryList from '@/components/HistoryList.vue'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const submitting = ref(false)

const form = reactive({
  username: '',
  password: '',
  email: '',
})

const handleLogin = () => {
  userStore.setIsLoginMode(true)
  userStore.setShowDialog(true)
}

const handleSubmit = async () => {
  if (!form.username || !form.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  
  submitting.value = true
  
  try {
    // 将表单数据同步到 userStore
    userStore.username = form.username
    userStore.password = form.password
    userStore.email = form.email
    
    if (userStore.isLoginMode) {
      const success = await userStore.login()
      if (success) {
        // 登录后刷新历史
        form.username = ''
        form.password = ''
        form.email = ''
      }
    } else {
      const success = await userStore.register()
      if (success) {
        form.username = ''
        form.password = ''
        form.email = ''
      }
    }
  } finally {
    submitting.value = false
  }
}

const handleLogout = async () => {
  await userStore.logout()
}

const handleDialogClosed = () => {
  form.username = ''
  form.password = ''
  form.email = ''
}
</script>

<style scoped>
.home-container {
  min-height: 100vh;
  background: #f5f7fa;
}

.header {
  background: white;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  padding: 0 24px;
}

.header-content {
  max-width: 1400px;
  margin: 0 auto;
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 60px;
}

.logo {
  font-size: 24px;
  font-weight: 600;
  color: #409EFF;
  margin: 0;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 16px;
}

.username {
  color: #606266;
}

.main-content {
  max-width: 1400px;
  margin: 0 auto;
  padding: 20px;
}

.history-section {
  margin-top: 24px;
}

.dialog-footer {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.switch-mode {
  text-align: center;
  margin-top: 8px;
  font-size: 14px;
}
</style>
