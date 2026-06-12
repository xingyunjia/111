<script setup>
import { onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import { useAdminApi } from '../composables/useAdminApi'

const { listAuditLogs } = useAdminApi()

const loading = ref(false)
const items = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const actionFilter = ref('')

const formatTime = (ts) => {
  if (!ts) return '-'
  return new Date(ts).toLocaleString('zh-CN', { hour12: false })
}

const actionLabel = (a) => {
  const map = {
    ban_user: '封禁用户',
    unban_user: '解封用户',
    set_user_role: '修改角色',
    grant_credits: '发放钻石',
    review_inspiration: '审核灵感'
  }
  return map[a] || a
}

const fetchList = async (reset = false) => {
  if (reset) page.value = 1
  loading.value = true
  try {
    const data = await listAuditLogs({
      limit: pageSize.value,
      offset: (page.value - 1) * pageSize.value,
      action: actionFilter.value
    })
    items.value = data.items || []
    total.value = data.total || 0
  } catch (e) {
    message.error(e?.response?.data?.error || '加载失败')
  } finally {
    loading.value = false
  }
}

const columns = [
  { title: 'ID', dataIndex: 'id', width: 70 },
  { title: '操作者', dataIndex: 'admin_id', width: 120 },
  { title: '操作', dataIndex: 'action', width: 120 },
  { title: '目标用户', dataIndex: 'target_user_id', width: 100 },
  { title: '详情', dataIndex: 'detail', width: 300 },
  { title: 'IP', dataIndex: 'ip', width: 140 },
  { title: '时间', dataIndex: 'created_at', width: 180 }
]

onMounted(fetchList)
</script>

<template>
  <div>
    <a-card class="mb16 filter-card">
      <a-form layout="inline">
        <a-form-item label="操作类型">
          <a-select v-model:value="actionFilter" allow-clear style="width: 160px" @change="fetchList(true)">
            <a-select-option value="">全部</a-select-option>
            <a-select-option value="ban_user">封禁用户</a-select-option>
            <a-select-option value="unban_user">解封用户</a-select-option>
            <a-select-option value="set_user_role">修改角色</a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item>
          <a-button type="primary" @click="fetchList(true)">查询</a-button>
        </a-form-item>
      </a-form>
    </a-card>

    <a-card class="table-card">
      <a-table
        :columns="columns"
        :data-source="items"
        :loading="loading"
        :pagination="false"
        :row-key="(r) => r.id"
        size="small"
        :scroll="{ x: 1100 }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.dataIndex === 'action'">
            {{ actionLabel(record.action) }}
          </template>
          <template v-else-if="column.dataIndex === 'created_at'">
            {{ formatTime(record.created_at) }}
          </template>
        </template>
      </a-table>
      <div class="table-pagination">
        <a-pagination
          :current="page"
          :page-size="pageSize"
          :total="total"
          :show-size-changer="false"
          @change="(p) => { page = p; fetchList() }"
        />
      </div>
    </a-card>
  </div>
</template>

<style scoped>
.filter-card, .table-card { border: 1px solid #edf1f7; }
.mb16 { margin-bottom: 16px; }
.table-pagination { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
