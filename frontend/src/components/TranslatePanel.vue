<template>
  <div class="translate-panel">
    <div class="panel-container">
      <!-- 左侧输入区域 -->
      <div class="input-section">
        <div class="section-header">
          <LanguageSelector 
            v-model="sourceLang" 
            :options="sourceLanguages"
            placeholder="源语言"
          />
          <el-button 
            circle 
            size="small" 
            @click="swapLanguages"
            :disabled="loading"
          >
            <el-icon><SwitchIcon /></el-icon>
          </el-button>
          <LanguageSelector 
            v-model="targetLang" 
            :options="targetLanguages"
            placeholder="目标语言"
          />
        </div>
        
        <el-input
          v-model="sourceText"
          type="textarea"
          :rows="10"
          placeholder="请输入要翻译的文本..."
          :autosize="{ minRows: 8, maxRows: 20 }"
          @input="handleInput"
        />
        
        <div class="section-footer">
          <el-button 
            type="primary" 
            size="large" 
            :loading="loading"
            @click="handleTranslate"
          >
            翻译
          </el-button>
          <el-button 
            size="large"
            @click="handleClear"
          >
            清除
          </el-button>
        </div>
      </div>

      <!-- 右侧输出区域 -->
      <div class="output-section">
        <div class="section-header">
          <span class="output-title">翻译结果</span>
          <el-button 
            link 
            type="primary"
            :disabled="!translatedText"
            @click="handleCopy"
          >
            <el-icon><CopyDocument /></el-icon> 复制
          </el-button>
        </div>
        
        <div class="output-content">
          <div v-if="loading" class="loading-placeholder">
            <el-skeleton :rows="8" animated />
          </div>
          <div v-else-if="translatedText" class="result-text">
            {{ translatedText }}
          </div>
          <div v-else class="empty-placeholder">
            <el-empty description="翻译结果将显示在这里" :image-size="80" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Switch as SwitchIcon, CopyDocument } from '@element-plus/icons-vue'
import LanguageSelector from './LanguageSelector.vue'
import { useTranslateStore } from '@/stores/translate'
import { translate as apiTranslate } from '@/api/translate'
import { useUserStore } from '@/stores/user'

const translateStore = useTranslateStore()
const userStore = useUserStore()

const sourceText = ref('')
const translatedText = ref('')
const sourceLang = ref('auto')
const targetLang = ref('en')
const loading = ref(false)

// 源语言选项（排除 auto）
const sourceLanguages = computed(() => {
  return translateStore.languages.filter(l => l.value !== 'auto')
})

// 目标语言选项
const targetLanguages = computed(() => {
  return translateStore.languages.filter(l => l.value !== 'auto')
})

// 监听 store 变化
watch(() => translateStore.sourceText, (val) => {
  if (val) sourceText.value = val
})

watch(() => translateStore.targetLang, (val) => {
  if (val) targetLang.value = val
})

watch(() => translateStore.translatedText, (val) => {
  if (val) translatedText.value = val
})

const handleInput = (value) => {
  translateStore.setSourceText(value)
}

const swapLanguages = () => {
  if (sourceLang.value === 'auto') {
    ElMessage.warning('自动检测模式下无法交换语言')
    return
  }
  
  const temp = sourceLang.value
  sourceLang.value = targetLang.value
  targetLang.value = temp
  
  // 如果有翻译结果，也交换文本
  if (translatedText.value && sourceText.value) {
    const tempText = sourceText.value
    sourceText.value = translatedText.value
    translatedText.value = tempText
  }
}

const handleTranslate = async () => {
  if (!sourceText.value.trim()) {
    ElMessage.warning('请输入要翻译的文本')
    return
  }
  
  if (!targetLang.value || targetLang.value === 'auto') {
    ElMessage.warning('请选择目标语言')
    return
  }
  
  loading.value = true
  
  try {
    const result = await apiTranslate({
      text: sourceText.value,
      target: targetLang.value,
    })
    
    translatedText.value = result.translated_text
    translateStore.setTranslatedText(result.translated_text)
  } catch (error) {
    ElMessage.error(error.message || '翻译失败')
  } finally {
    loading.value = false
  }
}

const handleClear = () => {
  sourceText.value = ''
  translatedText.value = ''
  translateStore.clear()
}

const handleCopy = async () => {
  if (!translatedText.value) return
  
  try {
    await navigator.clipboard.writeText(translatedText.value)
    ElMessage.success('已复制到剪贴板')
  } catch (error) {
    ElMessage.error('复制失败')
  }
}
</script>

<style scoped>
.translate-panel {
  width: 100%;
  height: 100%;
  padding: 20px;
  background: #f5f7fa;
}

.panel-container {
  max-width: 1400px;
  margin: 0 auto;
  display: flex;
  gap: 20px;
  height: calc(100vh - 100px);
}

.input-section,
.output-section {
  flex: 1;
  background: white;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  display: flex;
  flex-direction: column;
}

.section-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.output-title {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
}

.section-footer {
  margin-top: 16px;
  display: flex;
  gap: 12px;
}

.output-content {
  flex: 1;
  overflow-y: auto;
  background: #f5f7fa;
  border-radius: 4px;
  padding: 16px;
}

.result-text {
  font-size: 16px;
  line-height: 1.8;
  color: #303133;
  white-space: pre-wrap;
  word-break: break-word;
}

.loading-placeholder,
.empty-placeholder {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

@media (max-width: 768px) {
  .panel-container {
    flex-direction: column;
    height: auto;
  }
  
  .input-section,
  .output-section {
    height: auto;
  }
}
</style>
