import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useTranslateStore = defineStore('translate', () => {
  const sourceText = ref('')
  const translatedText = ref('')
  const targetLang = ref('en')
  const loading = ref(false)
  const historyList = ref([])
  const historyTotal = ref(0)

  // 支持的语言列表
  const languages = [
    { value: 'auto', label: '自动检测' },
    { value: 'en', label: '英语' },
    { value: 'zh', label: '中文' },
    { value: 'ja', label: '日语' },
    { value: 'ko', label: '韩语' },
    { value: 'fr', label: '法语' },
    { value: 'de', label: '德语' },
    { value: 'es', label: '西班牙语' },
    { value: 'ru', label: '俄语' },
    { value: 'pt', label: '葡萄牙语' },
    { value: 'it', label: '意大利语' },
    { value: 'ar', label: '阿拉伯语' },
    { value: 'th', label: '泰语' },
    { value: 'vi', label: '越南语' },
  ]

  function setSourceText(text) {
    sourceText.value = text
  }

  function setTranslatedText(text) {
    translatedText.value = text
  }

  function setTargetLang(lang) {
    targetLang.value = lang
  }

  function setLoading(value) {
    loading.value = value
  }

  function setHistory(list, total) {
    historyList.value = list
    historyTotal.value = total
  }

  function clear() {
    sourceText.value = ''
    translatedText.value = ''
  }

  return {
    sourceText,
    translatedText,
    targetLang,
    loading,
    historyList,
    historyTotal,
    languages,
    setSourceText,
    setTranslatedText,
    setTargetLang,
    setLoading,
    setHistory,
    clear,
  }
})
