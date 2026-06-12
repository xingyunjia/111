<template>
  <div class="workflow-editor">
    <n-page-header :title="currentProject?.title" @back="goBack">
      <template #subtitle>
        {{ currentProject?.idea }}
      </template>
    </n-page-header>

    <n-spin :show="loading">
      <div class="workflow-content">
        <!-- Stage Steps -->
        <div class="stage-steps">
          <n-steps :current="currentStageIndex" @update:current="handleStepClick">
            <n-step
              v-for="stage in stageOrder"
              :key="stage"
              :status="getStepStatus(stage)"
              :title="stageNames[stage]"
              :description="getStageDescription(stage)"
            >
              <template #indicator>
                <div class="step-indicator" :class="{ active: currentStage === stage }">
                  {{ getStageIndex(stage) + 1 }}
                </div>
              </template>
            </n-step>
          </n-steps>
        </div>

        <!-- Stage Content -->
        <div class="stage-content">
          <!-- Script Stage -->
          <div v-if="currentStage === 'script'" class="stage-panel">
            <n-card title="剧本生成">
              <template #header-extra>
                <n-button
                  type="primary"
                  :disabled="!canProcess('script')"
                  :loading="isProcessing('script')"
                  @click="processStage('script')"
                >
                  {{ isProcessing('script') ? '生成中...' : '生成剧本' }}
                </n-button>
                <n-button
                  v-if="canConfirm('script')"
                  type="success"
                  @click="confirmStage('script')"
                >
                  确认并继续
                </n-button>
              </template>
              
              <div v-if="scriptResult" class="script-result">
                <n-h3>{{ scriptResult.title }}</n-h3>
                <n-divider />
                <div v-for="(scene, index) in scriptResult.scenes" :key="index" class="scene-item">
                  <n-tag size="small">Scene {{ index + 1 }}</n-tag>
                  <n-p>{{ scene.description }}</n-p>
                  <n-quote v-if="scene.dialogue">{{ scene.dialogue }}</n-quote>
                </div>
              </div>
              
              <n-empty v-else-if="getStage('script')?.status !== 'processing'" description="点击上方按钮开始生成剧本" />
              
              <n-progress v-if="isProcessing('script')" type="line" :percentage="getStage('script')?.progress || 0" :show-indicator="false" />
              
              <n-alert v-if="getStage('script')?.status === 'failed'" type="error" title="生成失败">
                {{ getStage('script')?.error_message }}
              </n-alert>
            </n-card>
          </div>

          <!-- Storyboard Stage -->
          <div v-else-if="currentStage === 'storyboard'" class="stage-panel">
            <n-card title="分镜生成">
              <template #header-extra>
                <n-button
                  type="primary"
                  :disabled="!canProcess('storyboard')"
                  :loading="isProcessing('storyboard')"
                  @click="processStage('storyboard')"
                >
                  {{ isProcessing('storyboard') ? '生成中...' : '生成分镜' }}
                </n-button>
                <n-button
                  v-if="canConfirm('storyboard')"
                  type="success"
                  @click="confirmStage('storyboard')"
                >
                  确认并继续
                </n-button>
              </template>
              
              <div v-if="storyboardResult" class="storyboard-result">
                <n-grid :x-gap="16" :y-gap="16" :cols="2">
                  <n-grid-item v-for="shot in storyboardResult.shots" :key="shot.shot_id">
                    <n-card size="small">
                      <template #header>
                        <n-space justify="space-between">
                          <n-tag size="small">Shot {{ shot.shot_id }}</n-tag>
                          <n-tag size="small" type="info">{{ shot.camera_movement }}</n-tag>
                        </n-space>
                      </template>
                      <n-p>{{ shot.image_prompt }}</n-p>
                      <n-divider />
                      <n-text depth="3" line-clamp="2">{{ shot.dialogue }}</n-text>
                    </n-card>
                  </n-grid-item>
                </n-grid>
              </div>
              
              <n-empty v-else-if="getStage('storyboard')?.status !== 'processing'" description="点击上方按钮开始生成分镜" />
              
              <n-progress v-if="isProcessing('storyboard')" type="line" :percentage="getStage('storyboard')?.progress || 0" :show-indicator="false" />
              
              <n-alert v-if="getStage('storyboard')?.status === 'failed'" type="error" title="生成失败">
                {{ getStage('storyboard')?.error_message }}
              </n-alert>
            </n-card>
          </div>

          <!-- Images Stage -->
          <div v-else-if="currentStage === 'images'" class="stage-panel">
            <n-card title="图片生成">
              <template #header-extra>
                <n-button
                  type="primary"
                  :disabled="!canProcess('images')"
                  :loading="isProcessing('images')"
                  @click="processStage('images')"
                >
                  {{ isProcessing('images') ? '生成中...' : '生成图片' }}
                </n-button>
                <n-button
                  v-if="canConfirm('images')"
                  type="success"
                  @click="confirmStage('images')"
                >
                  确认并继续
                </n-button>
              </template>
              
              <div v-if="imagesResult" class="images-result">
                <n-image-group>
                  <n-grid :x-gap="12" :y-gap="12" :cols="3">
                    <n-grid-item v-for="img in imagesResult.images" :key="img.shot_id">
                      <n-image
                        :src="img.url"
                        :preview-src="getPreviewUrls(imagesResult.images)"
                        :title="img.prompt"
                        :width="100%"
                        :height="180"
                        object-fit="cover"
                      />
                      <n-text depth="3" line-clamp="1" style="display: block; margin-top: 8px">
                        Shot {{ img.shot_id }}
                      </n-text>
                    </n-grid-item>
                  </n-grid>
                </n-image-group>
              </div>
              
              <n-empty v-else-if="getStage('images')?.status !== 'processing'" description="点击上方按钮开始生成图片" />
              
              <n-progress v-if="isProcessing('images')" type="line" :percentage="getStage('images')?.progress || 0" :show-indicator="false" />
              
              <n-alert v-if="getStage('images')?.status === 'failed'" type="error" title="生成失败">
                {{ getStage('images')?.error_message }}
              </n-alert>
            </n-card>
          </div>

          <!-- Videos Stage -->
          <div v-else-if="currentStage === 'videos'" class="stage-panel">
            <n-card title="视频生成">
              <template #header-extra>
                <n-button
                  type="primary"
                  :disabled="!canProcess('videos')"
                  :loading="isProcessing('videos')"
                  @click="processStage('videos')"
                >
                  {{ isProcessing('videos') ? '生成中...' : '生成视频' }}
                </n-button>
                <n-button
                  v-if="canConfirm('videos')"
                  type="success"
                  @click="confirmStage('videos')"
                >
                  确认并继续
                </n-button>
              </template>
              
              <div v-if="videosResult" class="videos-result">
                <n-grid :x-gap="16" :y-gap="16" :cols="2">
                  <n-grid-item v-for="video in videosResult.videos" :key="video.shot_id">
                    <n-card size="small">
                      <video :src="video.url" controls style="width: 100%; border-radius: 8px" />
                      <n-text depth="3" style="display: block; margin-top: 8px">
                        Shot {{ video.shot_id }}
                      </n-text>
                    </n-card>
                  </n-grid-item>
                </n-grid>
              </div>
              
              <n-empty v-else-if="getStage('videos')?.status !== 'processing'" description="点击上方按钮开始生成视频" />
              
              <n-progress v-if="isProcessing('videos')" type="line" :percentage="getStage('videos')?.progress || 0" :show-indicator="false" />
              
              <n-alert v-if="getStage('videos')?.status === 'failed'" type="error" title="生成失败">
                {{ getStage('videos')?.error_message }}
              </n-alert>
            </n-card>
          </div>

          <!-- Dubbing Stage -->
          <div v-else-if="currentStage === 'dubbing'" class="stage-panel">
            <n-card title="配音字幕">
              <template #header-extra>
                <n-button
                  type="primary"
                  :disabled="!canProcess('dubbing')"
                  :loading="isProcessing('dubbing')"
                  @click="processStage('dubbing')"
                >
                  {{ isProcessing('dubbing') ? '生成中...' : '生成配音' }}
                </n-button>
                <n-button
                  v-if="canConfirm('dubbing')"
                  type="success"
                  @click="confirmStage('dubbing')"
                >
                  确认并继续
                </n-button>
              </template>
              
              <div v-if="dubbingResult" class="dubbing-result">
                <n-card title="音频">
                  <audio :src="dubbingResult.audio_url" controls style="width: 100%" />
                </n-card>
                <n-card title="字幕 SRT" style="margin-top: 16px">
                  <n-code :code="dubbingResult.subtitles" language="text" />
                </n-card>
              </div>
              
              <n-empty v-else-if="getStage('dubbing')?.status !== 'processing'" description="点击上方按钮开始生成配音" />
              
              <n-progress v-if="isProcessing('dubbing')" type="line" :percentage="getStage('dubbing')?.progress || 0" :show-indicator="false" />
              
              <n-alert v-if="getStage('dubbing')?.status === 'failed'" type="error" title="生成失败">
                {{ getStage('dubbing')?.error_message }}
              </n-alert>
            </n-card>
          </div>

          <!-- Final Clip Stage -->
          <div v-else-if="currentStage === 'final_clip'" class="stage-panel">
            <n-card title="最终合成">
              <template #header-extra>
                <n-button
                  type="primary"
                  :disabled="!canProcess('final_clip')"
                  :loading="isProcessing('final_clip')"
                  @click="processStage('final_clip')"
                >
                  {{ isProcessing('final_clip') ? '合成中...' : '开始合成' }}
                </n-button>
              </template>
              
              <div v-if="finalClipResult" class="final-result">
                <video :src="finalClipResult.video_url" controls style="width: 100%; border-radius: 8px" />
                <n-space justify="center" style="margin-top: 24px">
                  <n-button type="primary" tag="a" :href="finalClipResult.video_url" target="_blank">
                    下载视频
                  </n-button>
                </n-space>
              </div>
              
              <n-empty v-else-if="getStage('final_clip')?.status !== 'processing'" description="点击上方按钮开始合成最终视频" />
              
              <n-progress v-if="isProcessing('final_clip')" type="line" :percentage="getStage('final_clip')?.progress || 0" :show-indicator="false" />
              
              <n-alert v-if="getStage('final_clip')?.status === 'failed'" type="error" title="合成失败">
                {{ getStage('final_clip')?.error_message }}
              </n-alert>
            </n-card>
          </div>
        </div>
      </div>
    </n-spin>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useWorkflowStore } from '@/stores/workflow'
import { useMessage } from 'naive-ui'

const route = useRoute()
const router = useRouter()
const workflowStore = useWorkflowStore()
const message = useMessage()

const loading = ref(true)
const currentStage = ref('script')

const {
  currentProject,
  currentStages,
  stageOrder,
  stageNames,
  fetchProject,
  processStage: doProcessStage,
  confirmStage: doConfirmStage,
  getStage,
  getStageIndex,
  isStageAvailable,
  connectWebSocket,
  disconnectWebSocket,
  parseResultData
} = workflowStore

const currentStageIndex = computed(() => {
  let latestIndex = 0
  currentStages.value.forEach((stage) => {
    const index = getStageIndex(stage.stage)
    if (stage.status !== 'pending' && index > latestIndex) {
      latestIndex = index
    }
  })
  return latestIndex
})

const scriptResult = computed(() => {
  const stage = getStage('script')
  return parseResultData(stage?.result_data)
})

const storyboardResult = computed(() => {
  const stage = getStage('storyboard')
  return parseResultData(stage?.result_data)
})

const imagesResult = computed(() => {
  const stage = getStage('images')
  return parseResultData(stage?.result_data)
})

const videosResult = computed(() => {
  const stage = getStage('videos')
  return parseResultData(stage?.result_data)
})

const dubbingResult = computed(() => {
  const stage = getStage('dubbing')
  return parseResultData(stage?.result_data)
})

const finalClipResult = computed(() => {
  const stage = getStage('final_clip')
  return parseResultData(stage?.result_data)
})

const getStepStatus = (stage) => {
  const stageObj = getStage(stage)
  if (!stageObj) return 'wait'
  
  const statusMap = {
    pending: 'wait',
    processing: 'process',
    completed: 'finish',
    confirmed: 'finish',
    failed: 'error'
  }
  return statusMap[stageObj.status] || 'wait'
}

const getStageDescription = (stage) => {
  const stageObj = getStage(stage)
  if (!stageObj) return ''
  
  if (stageObj.status === 'processing') {
    return `${stageObj.progress}%`
  }
  if (stageObj.status === 'completed') {
    return '可确认'
  }
  if (stageObj.status === 'confirmed') {
    return '已确认'
  }
  return ''
}

const canProcess = (stage) => {
  const stageObj = getStage(stage)
  if (!stageObj) return false
  if (stageObj.status === 'processing') return false
  if (!isStageAvailable(stage) && stageObj.status === 'pending') return false
  return stageObj.status === 'pending' || stageObj.status === 'failed'
}

const canConfirm = (stage) => {
  const stageObj = getStage(stage)
  return stageObj?.status === 'completed'
}

const isProcessing = (stage) => {
  return getStage(stage)?.status === 'processing'
}

const handleStepClick = (index) => {
  const stage = stageOrder[index]
  if (isStageAvailable(stage) || getStage(stage)?.status !== 'pending') {
    currentStage.value = stage
  }
}

const processStage = async (stage) => {
  try {
    await doProcessStage(currentProject.value.id, stage)
    message.success('已开始生成')
  } catch (err) {
    message.error('启动失败')
  }
}

const confirmStage = async (stage) => {
  try {
    await doConfirmStage(currentProject.value.id, stage)
    message.success('已确认')
    // Auto move to next stage
    const index = getStageIndex(stage)
    if (index < stageOrder.length - 1) {
      currentStage.value = stageOrder[index + 1]
    }
  } catch (err) {
    message.error('确认失败')
  }
}

const getPreviewUrls = (images) => {
  return images.map(img => img.url)
}

const goBack = () => {
  router.push('/workflow')
}

onMounted(async () => {
  try {
    await fetchProject(route.params.id)
    // Auto select first available stage
    for (const stage of stageOrder) {
      const stageObj = getStage(stage)
      if (stageObj && stageObj.status !== 'pending') {
        currentStage.value = stage
      }
    }
    connectWebSocket(route.params.id)
  } catch (err) {
    message.error('加载项目失败')
    router.push('/workflow')
  } finally {
    loading.value = false
  }
})

onUnmounted(() => {
  disconnectWebSocket()
})
</script>

<style scoped>
.workflow-editor {
  padding: 20px;
}

.workflow-content {
  margin-top: 24px;
}

.stage-steps {
  margin-bottom: 32px;
  padding: 20px;
  background: var(--n-color-card);
  border-radius: 12px;
}

.step-indicator {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--n-color-border);
  color: var(--n-color-text-2);
  font-weight: 500;
}

.step-indicator.active {
  background: var(--n-primary-color);
  color: white;
}

.stage-panel {
  max-width: 900px;
  margin: 0 auto;
}

.scene-item {
  padding: 16px;
  background: var(--n-color-body);
  border-radius: 8px;
  margin-bottom: 12px;
}

.scene-item :deep(.n-p) {
  margin: 8px 0;
}

.storyboard-result {
  margin-top: 16px;
}

.images-result,
.videos-result {
  margin-top: 16px;
}

.dubbing-result,
.final-result {
  margin-top: 16px;
}
</style>
