import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import axios from 'axios'

export const useModelsStore = defineStore('models', () => {
  // State
  const models = ref([])
  const loading = ref(false)
  const loaded = ref(false)
  const defaultModelId = ref('')
  const error = ref(null)

  // Getters
  const imageModels = computed(() => {
    const filtered = models.value.filter(m => 
      m.available !== false && 
      (m.id.includes('image') || m.id.includes('seedream'))
    )
    console.log('imageModels computed:', filtered)
    return filtered
  })

  const availableModels = computed(() => {
    const filtered = models.value.filter(m => m.available !== false)
    console.log('availableModels computed:', filtered)
    return filtered
  })

  const getModelById = computed(() => (id) => {
    return models.value.find(m => m.id === id) || null
  })

  // 获取模型显示名称（找不到时返回 null）
  const getDisplayName = computed(() => (id) => {
    const model = models.value.find(m => m.id === id)
    return model ? model.name : null
  })

  const ensureModelId = computed(() => (id) => {
    const validIds = models.value.map(m => m.id)
    if (validIds.includes(id)) return id
    if (defaultModelId.value) return defaultModelId.value
    if (validIds.length > 0) return validIds[0]
    return id
  })

  // Actions
  async function loadModels(force = false) {
    if (loaded.value && !force) return
    
    loading.value = true
    error.value = null
    try {
      console.log('Loading models from /api/models...')
      const { data } = await axios.get('/api/models')
      console.log('Models API response:', data)
      models.value = data.models || []
      console.log('Loaded models:', models.value)
      
      // 设置默认模型（优先 Nanobanana Pro，否则第一个可用模型）
      const priorityOrder = [
        'gemini-3.1-flash-image-preview',
        'gemini-3-pro-image-preview',
        'doubao-seedream-5-0-260128',
        'doubao-seedream-5-0-lite',
        'doubao-seedream-4-5',
        'doubao-seedream-4-5-lite',
        'doubao-seedance-2-0-pro-251215',
        'doubao-seedance-2-0-260128',
        'doubao-seedance-2-0-fast-260128'
      ]
      
      // 如果没有可用模型，强制刷新列表
      if (models.value.length === 0) {
        console.warn('No models loaded, will retry on next call')
      }
      
      for (const id of priorityOrder) {
        const found = models.value.find(m => m.id === id && m.available !== false)
        if (found) {
          defaultModelId.value = id
          console.log('Set default model to:', id)
          break
        }
      }
      
      if (!defaultModelId.value && models.value.length > 0) {
        // 找到第一个可用的图片模型
        const firstImageModel = models.value.find(m => 
          m.available !== false && 
          (m.id.includes('image') || m.id.includes('seedream'))
        )
        if (firstImageModel) {
          defaultModelId.value = firstImageModel.id
        } else {
          defaultModelId.value = models.value[0].id
        }
        console.log('Set default model to (fallback):', defaultModelId.value)
      }
      
      loaded.value = true
    } catch (e) {
      console.error('Failed to load models:', e)
      error.value = e.message || 'Failed to load models'
      models.value = []
    } finally {
      loading.value = false
    }
  }

  function reset() {
    models.value = []
    loading.value = false
    loaded.value = false
    defaultModelId.value = ''
    error.value = null
  }

  return {
    models,
    loading,
    loaded,
    defaultModelId,
    imageModels,
    availableModels,
    getModelById,
    ensureModelId,
    getDisplayName,
    loadModels,
    reset,
    error
  }
})
