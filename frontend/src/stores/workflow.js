import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import axios from 'axios'

export const useWorkflowStore = defineStore('workflow', () => {
  const projects = ref([])
  const currentProject = ref(null)
  const currentStages = ref([])
  const loading = ref(false)
  const error = ref(null)
  const ws = ref(null)

  // Stage order
  const stageOrder = [
    'script',
    'storyboard',
    'images',
    'videos',
    'dubbing',
    'final_clip'
  ]

  const stageNames = {
    script: '剧本生成',
    storyboard: '分镜生成',
    images: '图片生成',
    videos: '视频生成',
    dubbing: '配音字幕',
    final_clip: '最终合成'
  }

  const statusColors = {
    pending: 'gray',
    processing: 'blue',
    completed: 'green',
    confirmed: 'teal',
    failed: 'red'
  }

  // Fetch all projects
  async function fetchProjects() {
    loading.value = true
    error.value = null
    try {
      const { data } = await axios.get('/api/workflow/projects')
      projects.value = data.projects || []
    } catch (err) {
      error.value = err.message || 'Failed to fetch projects'
      console.error('Failed to fetch projects:', err)
    } finally {
      loading.value = false
    }
  }

  // Create a new project
  async function createProject(title, idea, config = '') {
    loading.value = true
    error.value = null
    try {
      const { data } = await axios.post('/api/workflow/projects', {
        title,
        idea,
        config
      })
      projects.value.unshift(data.project)
      return data.project
    } catch (err) {
      error.value = err.message || 'Failed to create project'
      console.error('Failed to create project:', err)
      throw err
    } finally {
      loading.value = false
    }
  }

  // Fetch a project with stages
  async function fetchProject(projectId) {
    loading.value = true
    error.value = null
    try {
      const { data } = await axios.get(`/api/workflow/projects/${projectId}`)
      currentProject.value = data.project
      currentStages.value = data.stages || []
      return data
    } catch (err) {
      error.value = err.message || 'Failed to fetch project'
      console.error('Failed to fetch project:', err)
      throw err
    } finally {
      loading.value = false
    }
  }

  // Delete a project
  async function deleteProject(projectId) {
    loading.value = true
    error.value = null
    try {
      await axios.delete(`/api/workflow/projects/${projectId}`)
      projects.value = projects.value.filter(p => p.id !== projectId)
      if (currentProject.value?.id === projectId) {
        currentProject.value = null
        currentStages.value = []
      }
    } catch (err) {
      error.value = err.message || 'Failed to delete project'
      console.error('Failed to delete project:', err)
      throw err
    } finally {
      loading.value = false
    }
  }

  // Process a stage
  async function processStage(projectId, stage) {
    loading.value = true
    error.value = null
    try {
      await axios.post(`/api/workflow/projects/${projectId}/stage/${stage}/process`)
      // Update local status
      const stageObj = currentStages.value.find(s => s.stage === stage)
      if (stageObj) {
        stageObj.status = 'processing'
        stageObj.progress = 0
      }
    } catch (err) {
      error.value = err.message || 'Failed to process stage'
      console.error('Failed to process stage:', err)
      throw err
    } finally {
      loading.value = false
    }
  }

  // Confirm a stage
  async function confirmStage(projectId, stage) {
    loading.value = true
    error.value = null
    try {
      await axios.post(`/api/workflow/projects/${projectId}/stage/${stage}/confirm`)
      // Update local status
      const stageObj = currentStages.value.find(s => s.stage === stage)
      if (stageObj) {
        stageObj.status = 'confirmed'
      }
    } catch (err) {
      error.value = err.message || 'Failed to confirm stage'
      console.error('Failed to confirm stage:', err)
      throw err
    } finally {
      loading.value = false
    }
  }

  // Edit a stage
  async function editStage(projectId, stage, resultData) {
    loading.value = true
    error.value = null
    try {
      await axios.put(`/api/workflow/projects/${projectId}/stage/${stage}`, {
        result_data: resultData
      })
      // Update local data
      const stageObj = currentStages.value.find(s => s.stage === stage)
      if (stageObj) {
        stageObj.result_data = resultData
        if (stageObj.status === 'pending') {
          stageObj.status = 'completed'
        }
      }
    } catch (err) {
      error.value = err.message || 'Failed to edit stage'
      console.error('Failed to edit stage:', err)
      throw err
    } finally {
      loading.value = false
    }
  }

  // Get stage by name
  function getStage(stageName) {
    return currentStages.value.find(s => s.stage === stageName)
  }

  // Get stage index
  function getStageIndex(stageName) {
    return stageOrder.indexOf(stageName)
  }

  // Check if stage is available
  function isStageAvailable(stageName) {
    const index = getStageIndex(stageName)
    if (index === 0) return true
    
    const prevStage = stageOrder[index - 1]
    const prevStageObj = getStage(prevStage)
    return prevStageObj?.status === 'confirmed'
  }

  // WebSocket connection
  function connectWebSocket(projectId) {
    if (ws.value) {
      ws.value.close()
    }

    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const token = localStorage.getItem('token')
    const wsUrl = `${protocol}//${window.location.host}/api/workflow/ws/${projectId}?token=${token}`
    
    ws.value = new WebSocket(wsUrl)

    ws.value.onopen = () => {
      console.log('WebSocket connected')
    }

    ws.value.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data)
        handleWebSocketMessage(message)
      } catch (err) {
        console.error('Failed to parse WebSocket message:', err)
      }
    }

    ws.value.onerror = (err) => {
      console.error('WebSocket error:', err)
    }

    ws.value.onclose = () => {
      console.log('WebSocket disconnected')
    }
  }

  function disconnectWebSocket() {
    if (ws.value) {
      ws.value.close()
      ws.value = null
    }
  }

  function handleWebSocketMessage(message) {
    if (message.type === 'stage_status') {
      const stageObj = currentStages.value.find(s => s.stage === message.stage)
      if (stageObj) {
        stageObj.status = message.status
        stageObj.progress = message.progress
        if (message.status === 'failed') {
          stageObj.error_message = message.message
        }
      }
    }
  }

  // Parse JSON result data
  function parseResultData(resultData) {
    if (!resultData) return null
    try {
      return JSON.parse(resultData)
    } catch (err) {
      return null
    }
  }

  return {
    projects,
    currentProject,
    currentStages,
    loading,
    error,
    stageOrder,
    stageNames,
    statusColors,
    fetchProjects,
    createProject,
    fetchProject,
    deleteProject,
    processStage,
    confirmStage,
    editStage,
    getStage,
    getStageIndex,
    isStageAvailable,
    connectWebSocket,
    disconnectWebSocket,
    parseResultData
  }
})
