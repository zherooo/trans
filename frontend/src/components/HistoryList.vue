<template>
  <div class="history-list">
    <div class="list-header">
      <h3>翻译历史</h3>
      <el-button 
        link 
        type="primary"
        @click="handleRefresh"
        :loading="loading"
      >
        <el-icon><Refresh /></el-icon> 刷新
      </el-button>
    </div>
    
    <div class="list-content">
      <el-table 
        :data="list" 
        style="width: 100%"
        v-loading="loading"
        empty-text="暂无历史记录"
      >
        <el-table-column 
          prop="source_text" 
          label="原文"
          min-width="200"
          show-overflow-tooltip
        />
        <el-table-column 
          prop="translated_text" 
          label="译文"
          min-width="200"
          show-overflow-tooltip
        />
        <el-table-column 
          prop="target_lang" 
          label="目标语言"
          width="100"
        >
          <template #default="{ row }">
            {{ getLanguageLabel(row.target_lang) }}
          </template>
        </el-table-column>
        <el-table-column 
          prop="created_at" 
          label="时间"
          width="180"
        />
        <el-table-column 
          label="操作"
          width="80"
          fixed="right"
        >
          <template #default="{ row }">
            <el-button 
              link 
              type="danger"
              size="small"
              @click="handleDelete(row)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <div class="list-pagination">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="fetchHistory"
          @current-change="fetchHistory"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import { useTranslateStore } from '@/stores/translate'
import { getHistory as apiGetHistory, deleteHistory as apiDeleteHistory } from '@/api/translate'
import { useUserStore } from '@/stores/user'

const translateStore = useTranslateStore()
const userStore = useUserStore()

const list = ref([])
const total = ref(0)
const loading = ref(false)
const currentPage = ref(1)
const pageSize = ref(20)

const getLanguageLabel = (langCode) => {
  const lang = translateStore.languages.find(l => l.value === langCode)
  return lang ? lang.label : langCode
}

const fetchHistory = async () => {
  if (!userStore.isLoggedIn()) {
    return
  }
  
  loading.value = true
  
  try {
    const result = await apiGetHistory({
      page: currentPage.value,
      pageSize: pageSize.value,
    })
    
    list.value = result.list || []
    total.value = result.total || 0
    
    translateStore.setHistory(list.value, total.value)
  } catch (error) {
    if (error.response?.status === 401) {
      // 未授权，不显示错误
    } else {
      ElMessage.error(error.message || '加载历史失败')
    }
  } finally {
    loading.value = false
  }
}

const handleRefresh = () => {
  fetchHistory()
}

const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm('确定要删除这条历史记录吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    
    await apiDeleteHistory(row.id)
    ElMessage.success('删除成功')
    fetchHistory()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '删除失败')
    }
  }
}

onMounted(() => {
  if (userStore.isLoggedIn()) {
    fetchHistory()
  }
})
</script>

<style scoped>
.history-list {
  background: white;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.list-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.list-header h3 {
  margin: 0;
  font-size: 18px;
  color: #303133;
}

.list-content {
  min-height: 400px;
}

.list-pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
