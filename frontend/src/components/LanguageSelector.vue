<template>
  <div class="language-selector">
    <el-select v-model="selectedLang" :placeholder="placeholder" :disabled="disabled" @change="handleChange">
      <el-option
        v-for="lang in options"
        :key="lang.value"
        :label="lang.label"
        :value="lang.value"
      />
    </el-select>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  modelValue: {
    type: String,
    default: 'auto',
  },
  options: {
    type: Array,
    default: () => [],
  },
  placeholder: {
    type: String,
    default: '选择语言',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:modelValue', 'change'])

const selectedLang = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value),
})

const handleChange = (value) => {
  emit('change', value)
}
</script>

<style scoped>
.language-selector {
  width: 100%;
}
</style>
