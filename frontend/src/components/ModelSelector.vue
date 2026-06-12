<template>
  <div class="model-selector">
    <div class="selector-header">
      <h3 class="selector-title">选择AI模型</h3>
      <p class="selector-subtitle">{{ modelCount }} 个可用模型</p>
    </div>

    <!-- 模型分类标签 -->
    <div class="category-tabs">
      <button
        v-for="cat in categories"
        :key="cat"
        :class="['category-tab', { active: selectedCategory === cat }]"
        @click="selectedCategory = cat"
      >
        {{ getCategoryLabel(cat) }}
      </button>
    </div>

    <!-- 模型网格 -->
    <div class="models-grid">
      <div
        v-for="model in filteredModels"
        :key="model.id"
        :class="['model-card', { selected: selectedModel?.id === model.id }]"
        @click="selectModel(model)"
      >
        <div class="model-icon">
          <span class="icon-text">{{ getCategoryIcon(model.category) }}</span>
        </div>
        <div class="model-info">
          <h4 class="model-name">{{ model.name }}</h4>
          <p class="model-provider">{{ getProviderLabel(model.provider) }}</p>
          <p class="model-desc">{{ model.description }}</p>
        </div>
        <div class="model-badge" v-if="isNewModel(model.id)">
          新增
        </div>
        <div class="checkmark" v-if="selectedModel?.id === model.id">
          ✓
        </div>
      </div>
    </div>

    <!-- 已选模型详情 -->
    <div v-if="selectedModel" class="model-details">
      <h4>{{ selectedModel.name }} 详情</h4>
      <div class="details-content">
        <div class="detail-item">
          <span class="detail-label">模型ID:</span>
          <span class="detail-value">{{ selectedModel.id }}</span>
        </div>
        <div class="detail-item">
          <span class="detail-label">提供商:</span>
          <span class="detail-value">{{ getProviderLabel(selectedModel.provider) }}</span>
        </div>
        <div class="detail-item">
          <span class="detail-label">功能:</span>
          <span class="detail-value">{{ getCategoryLabel(selectedModel.category) }}</span>
        </div>
        <div class="detail-item">
          <span class="detail-label">建议用途:</span>
          <span class="detail-value">{{ getModelUsage(selectedModel) }}</span>
        </div>
      </div>
      <button class="confirm-btn" @click="confirmModel">
        确定选择
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from "vue"

const props = defineProps({
  modelValue: Object,
  models: {
    type: Array,
    required: true,
  },
})

const emit = defineEmits(["update:modelValue", "change"])

const selectedModel = ref(props.modelValue)
const selectedCategory = ref("all")

const categoryLabels = {
  "text-to-video": "文生视频",
  "image-to-video": "图生视频",
  "reference-to-video": "参考生视频",
  "video-editing": "视频编辑",
  "text-to-image": "文生图",
}

const categories = computed(() => {
  const cats = new Set(props.models.map((m) => m.category))
  return ["all", ...Array.from(cats)]
})

const modelCount = computed(() => props.models.length)

const filteredModels = computed(() => {
  if (selectedCategory.value === "all") {
    return props.models
  }
  return props.models.filter((m) => m.category === selectedCategory.value)
})

const getCategoryLabel = (cat) => {
  return categoryLabels[cat] || cat
}

const getCategoryIcon = (cat) => {
  const icons = {
    "text-to-video": "🎬",
    "image-to-video": "🖼️",
    "reference-to-video": "📷",
    "video-editing": "✏️",
    "text-to-image": "🎨",
  }
  return icons[cat] || "🤖"
}

const getProviderLabel = (provider) => {
  const labels = {
    volcengine: "火山引擎",
    google: "Google",
    dashscope: "阿里云",
    kling: "快手",
  }
  return labels[provider] || provider
}

const isNewModel = (modelId) => {
  const newModels = [
    "happyhorse-1.0-t2v",
    "happyhorse-1.0-i2v",
    "happyhorse-1.0-r2v",
    "happyhorse-1.0-video-edit",
    "wan2.7-t2v",
    "wan2.7-i2v",
    "wan2.7-r2v",
    "wan2.7-videoedit",
    "wan2.6-t2i",
  ]
  return newModels.includes(modelId)
}

const getModelUsage = (model) => {
  const usages = {
    "doubao-seedance-1-5-pro-251215": "基础文生视频需求",
    "doubao-seedance-2-0-260128": "通用文生视频，性价比最高",
    "doubao-seedance-2-0-fast-260128": "快速文生视频需求",
    "doubao-seedream-5-0-260128": "快速文生图需求",
    "happyhorse-1.0-t2v": "动画风格视频",
    "happyhorse-1.0-i2v": "稳定图生视频",
    "happyhorse-1.0-r2v": "参考图控制，多参考图",
    "happyhorse-1.0-video-edit": "基础视频编辑",
    "wan2.7-t2v": "电影级文生视频，最新最强",
    "wan2.7-i2v": "高质量图生视频",
    "wan2.7-r2v": "参考生视频，混合参考",
    "wan2.7-videoedit": "高级视频编辑",
    "wan2.6-t2i": "电影级文生图，最高质感",
  }
  return usages[model.id] || "专业视频生成"
}

const selectModel = (model) => {
  selectedModel.value = model
}

const confirmModel = () => {
  emit("update:modelValue", selectedModel.value)
  emit("change", selectedModel.value)
}
</script>

<style scoped>
.model-selector {
  width: 100%;
  padding: 24px;
  background: linear-gradient(135deg, rgba(102, 126, 234, 0.05) 0%, rgba(118, 75, 162, 0.05) 100%);
  border-radius: 16px;
  border: 1px solid rgba(165, 180, 252, 0.2);
}

.selector-header {
  margin-bottom: 24px;
}

.selector-title {
  margin: 0 0 8px 0;
  font-size: 18px;
  font-weight: 600;
  color: #fff;
}

.selector-subtitle {
  margin: 0;
  font-size: 14px;
  color: rgba(255, 255, 255, 0.6);
}

/* 分类标签 */
.category-tabs {
  display: flex;
  gap: 8px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.category-tab {
  padding: 8px 16px;
  border: 1px solid rgba(165, 180, 252, 0.3);
  background: rgba(165, 180, 252, 0.05);
  color: rgba(255, 255, 255, 0.7);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  font-size: 13px;
  font-weight: 500;
}

.category-tab:hover {
  background: rgba(165, 180, 252, 0.15);
  color: #fff;
  border-color: rgba(165, 180, 252, 0.5);
}

.category-tab.active {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
  border-color: transparent;
}

/* 模型网格 */
.models-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
  margin-bottom: 32px;
}

.model-card {
  padding: 16px;
  background: rgba(15, 15, 26, 0.5);
  border: 1px solid rgba(165, 180, 252, 0.2);
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  overflow: hidden;
}

.model-card:hover {
  background: rgba(102, 126, 234, 0.1);
  border-color: rgba(165, 180, 252, 0.4);
  transform: translateY(-2px);
}

.model-card.selected {
  background: rgba(102, 126, 234, 0.15);
  border-color: #667eea;
  box-shadow: 0 0 20px rgba(102, 126, 234, 0.3);
}

.model-icon {
  width: 48px;
  height: 48px;
  background: rgba(165, 180, 252, 0.1);
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 12px;
  font-size: 24px;
}

.model-info {
  flex: 1;
}

.model-name {
  margin: 0 0 4px 0;
  font-size: 14px;
  font-weight: 600;
  color: #fff;
}

.model-provider {
  margin: 0 0 8px 0;
  font-size: 12px;
  color: rgba(165, 180, 252, 0.8);
}

.model-desc {
  margin: 0;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.5);
  line-height: 1.4;
}

.model-badge {
  position: absolute;
  top: 8px;
  right: 8px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 600;
}

.checkmark {
  position: absolute;
  bottom: 8px;
  right: 8px;
  width: 24px;
  height: 24px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 14px;
  font-weight: 700;
}

/* 模型详情 */
.model-details {
  padding: 20px;
  background: rgba(102, 126, 234, 0.05);
  border: 1px solid rgba(102, 126, 234, 0.2);
  border-radius: 12px;
  margin-top: 24px;
}

.model-details h4 {
  margin: 0 0 16px 0;
  font-size: 16px;
  font-weight: 600;
  color: #fff;
}

.details-content {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
  margin-bottom: 20px;
}

@media (max-width: 768px) {
  .details-content {
    grid-template-columns: 1fr;
  }
}

.detail-item {
  display: flex;
  flex-direction: column;
}

.detail-label {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.5);
  margin-bottom: 4px;
}

.detail-value {
  font-size: 14px;
  color: rgba(165, 180, 252, 0.9);
  font-family: monospace;
  word-break: break-all;
}

.confirm-btn {
  width: 100%;
  padding: 12px 24px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.confirm-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 20px rgba(102, 126, 234, 0.4);
}

.confirm-btn:active {
  transform: translateY(0);
}
</style>
