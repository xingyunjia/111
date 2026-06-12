<template>
  <div class="project-list">
    <n-page-header title="AI视频工作流" subtitle="创建和管理您的视频项目">
      <template #extra>
        <n-button type="primary" @click="showCreateModal = true">
          <template #icon>
            <n-icon><PlusOutlined /></n-icon>
          </template>
          新建项目
        </n-button>
      </template>
    </n-page-header>

    <n-spin :show="loading">
      <div v-if="projects.length === 0" class="empty-state">
        <n-empty description="暂无项目，点击上方按钮创建">
          <template #image>
            <n-icon size="64"><CreateOutlined /></n-icon>
          </template>
        </n-empty>
      </div>
      
      <n-grid :x-gap="20" :y-gap="20" :cols="3" v-else>
        <n-grid-item v-for="project in projects" :key="project.id">
          <n-card hoverable @click="openProject(project.id)">
            <template #header>
              <n-thing :title="project.title">
                <template #header-extra>
                  <n-tag :type="getStatusType(project.status)">
                    {{ getStatusText(project.status) }}
                  </n-tag>
                </template>
              </n-thing>
            </template>
            <n-text depth="3" line-clamp="3">
              {{ project.idea }}
            </n-text>
            <template #footer>
              <n-space justify="end">
                <n-button quaternary size="small" @click.stop="confirmDelete(project)">
                  <template #icon>
                    <n-icon><DeleteOutlined /></n-icon>
                  </template>
                </n-button>
              </n-space>
            </template>
          </n-card>
        </n-grid-item>
      </n-grid>
    </n-spin>

    <!-- Create Project Modal -->
    <n-modal v-model:show="showCreateModal" preset="card" title="创建新项目" style="width: 500px">
      <n-form ref="createFormRef" :model="createForm" :rules="createRules">
        <n-form-item label="项目标题" path="title">
          <n-input v-model:value="createForm.title" placeholder="请输入项目标题" />
        </n-form-item>
        <n-form-item label="创意描述" path="idea">
          <n-input
            v-model:value="createForm.idea"
            type="textarea"
            :autosize="{ minRows: 4, maxRows: 8 }"
            placeholder="描述您想要创建的视频内容..."
          />
        </n-form-item>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="showCreateModal = false">取消</n-button>
          <n-button type="primary" :loading="creating" @click="handleCreate">
            创建
          </n-button>
        </n-space>
      </template>
    </n-modal>

    <!-- Delete Confirm Modal -->
    <n-modal v-model:show="showDeleteModal" preset="confirm" title="确认删除" positive-text="删除" negative-text="取消" @positive-click="handleDelete" @negative-click="showDeleteModal = false">
      确定要删除项目「{{ projectToDelete?.title }}」吗？此操作不可撤销。
    </n-modal>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useWorkflowStore } from '@/stores/workflow'
import { useMessage } from 'naive-ui'
import { PlusOutlined, CreateOutlined, DeleteOutlined } from '@vicons/antd'

const router = useRouter()
const workflowStore = useWorkflowStore()
const message = useMessage()

const loading = ref(false)
const showCreateModal = ref(false)
const showDeleteModal = ref(false)
const creating = ref(false)
const projectToDelete = ref(null)
const createFormRef = ref(null)

const createForm = ref({
  title: '',
  idea: ''
})

const createRules = {
  title: { required: true, message: '请输入项目标题' },
  idea: { required: true, message: '请输入创意描述' }
}

const { projects, fetchProjects, createProject, deleteProject } = workflowStore

const getStatusType = (status) => {
  const types = {
    draft: 'default',
    processing: 'info',
    completed: 'success',
    failed: 'error'
  }
  return types[status] || 'default'
}

const getStatusText = (status) => {
  const texts = {
    draft: '草稿',
    processing: '处理中',
    completed: '已完成',
    failed: '失败'
  }
  return texts[status] || '草稿'
}

const openProject = (projectId) => {
  router.push(`/workflow/${projectId}`)
}

const confirmDelete = (project) => {
  projectToDelete.value = project
  showDeleteModal.value = true
}

const handleDelete = async () => {
  try {
    loading.value = true
    await deleteProject(projectToDelete.value.id)
    message.success('项目已删除')
  } catch (err) {
    message.error('删除失败')
  } finally {
    loading.value = false
    showDeleteModal.value = false
  }
}

const handleCreate = async () => {
  try {
    await createFormRef.value?.validate()
    creating.value = true
    const project = await createProject(createForm.value.title, createForm.value.idea)
    message.success('项目创建成功')
    showCreateModal.value = false
    createForm.value = { title: '', idea: '' }
    openProject(project.id)
  } catch (err) {
    if (err !== false) {
      message.error('创建失败')
    }
  } finally {
    creating.value = false
  }
}

onMounted(() => {
  fetchProjects()
})
</script>

<style scoped>
.project-list {
  padding: 20px;
}

.empty-state {
  margin-top: 60px;
}

.empty-state :deep(.n-empty) {
  padding: 40px;
}
</style>
