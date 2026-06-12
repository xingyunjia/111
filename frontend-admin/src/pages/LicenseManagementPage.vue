<script setup>
import { onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import { useAdminApi } from '../composables/useAdminApi'

const { listLicenses, generateLicenses, disableLicense, deleteLicense } = useAdminApi()

const activeTab = ref('list')
const loading = ref(false)

// Generate form
const genPrefix = ref('GY')
const genCount = ref(100)
const genCredits = ref(50)
const genExpireDays = ref(30)

// License list
const items = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const statusFilter = ref('')
const searchQuery = ref('')

const formatTime = (ts) => {
  if (!ts) return '-'
  return new Date(ts).toLocaleString('zh-CN', { hour12: false })
}

const fetchList = async (reset = false) => {
  if (reset) page.value = 1
  loading.value = true
  try {
    const data = await listLicenses({
      limit: pageSize.value,
      offset: (page.value - 1) * pageSize.value,
      status: statusFilter.value,
      q: searchQuery.value.trim()
    })
    items.value = data.items || []
    total.value = data.total || 0
  } catch (e) {
    message.error(e?.response?.data?.error || '加载失败')
  } finally {
    loading.value = false
  }
}

const doGenerate = async () => {
  loading.value = true
  try {
    const data = await generateLicenses({
      prefix: genPrefix.value,
      count: genCount.value,
      credits: genCredits.value,
      expire_days: genExpireDays.value
    })
    message.success(`成功生成 ${data.created?.length || 0} 个兑换码`)
    activeTab.value = 'list'
    await fetchList(true)
  } catch (e) {
    message.error(e?.response?.data?.error || '生成失败')
  } finally {
    loading.value = false
  }
}

const doDisable = async (id) => {
  try {
    await disableLicense(id)
    message.success('已作废')
    await fetchList()
  } catch (e) {
    message.error(e?.response?.data?.error || '操作失败')
  }
}

const doDelete = async (id) => {
  const confirm = window.confirm('确定要删除此兑换码吗？此操作不可撤销！')
  if (!confirm) return
  
  try {
    await deleteLicense(id)
    message.success('删除成功')
    await fetchList()
  } catch (e) {
    message.error(e?.response?.data?.error || '删除失败')
  }
}

const exportCSV = () => {
  const header = 'ID,OriginalKey,Balance,Status,ExpiresAt,CreatedAt\n'
  const rows = items.value.map(i =>
    `"${i.id}","${i.original_key}",${i.balance},${i.status},"${i.expires_at || ''}","${i.created_at}"`
  ).join('\n')
  const blob = new Blob(['\ufeff' + header + rows], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url; a.download = 'licenses.csv'; a.click()
  URL.revokeObjectURL(url)
}

const columns = [
  { title: 'ID', dataIndex: 'id', width: 260 },
  { title: '密钥', dataIndex: 'original_key', width: 200 },
  { title: '余额', dataIndex: 'balance', width: 70 },
  { title: '状态', dataIndex: 'status', width: 90 },
  { title: '过期时间', dataIndex: 'expires_at', width: 180 },
  { title: '使用次数', dataIndex: 'usage_count', width: 80 },
  { title: '创建时间', dataIndex: 'created_at', width: 180 },
  { title: '操作', dataIndex: 'actions', width: 100 }
]

onMounted(fetchList)
</script>

<template>
  <div>
    <a-tabs v-model:activeKey="activeTab">
      <a-tab-pane key="list" tab="兑换码列表">
        <a-card class="mb16 filter-card">
          <a-form layout="inline">
            <a-form-item label="状态">
              <a-select v-model:value="statusFilter" allow-clear style="width: 120px" @change="fetchList(true)">
                <a-select-option value="">全部</a-select-option>
                <a-select-option value="active">有效</a-select-option>
                <a-select-option value="disabled">已作废</a-select-option>
                <a-select-option value="redeemed">已使用</a-select-option>
              </a-select>
            </a-form-item>
            <a-form-item label="搜索">
              <a-input v-model:value="searchQuery" allow-clear style="width: 260px" placeholder="ID/密钥" @press-enter="fetchList(true)" />
            </a-form-item>
            <a-form-item>
              <a-button type="primary" @click="fetchList(true)">查询</a-button>
            </a-form-item>
            <a-form-item>
              <a-button @click="exportCSV">导出CSV</a-button>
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
            :scroll="{ x: 1200 }"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.dataIndex === 'status'">
                <a-tag :color="record.status === 'active' ? 'green' : record.status === 'redeemed' ? 'blue' : 'red'">
                  {{ record.status }}
                </a-tag>
              </template>
              <template v-else-if="column.dataIndex === 'expires_at' || column.dataIndex === 'created_at'">
                {{ formatTime(record[column.dataIndex]) }}
              </template>
              <template v-else-if="column.dataIndex === 'actions'">
                <template v-if="record.status === 'active'">
                  <a-button danger size="small" style="margin-right: 8px" @click="doDisable(record.id)">作废</a-button>
                  <a-button danger size="small" @click="doDelete(record.id)">删除</a-button>
                </template>
                <template v-else-if="record.status === 'disabled'">
                  <a-button danger size="small" @click="doDelete(record.id)">删除</a-button>
                </template>
                <span v-else>-</span>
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
      </a-tab-pane>
      <a-tab-pane key="generate" tab="批量生成">
        <a-card class="form-card">
          <a-form layout="vertical">
            <a-form-item label="兑换码前缀">
              <a-input v-model:value="genPrefix" placeholder="GY" style="width: 200px" />
            </a-form-item>
            <a-form-item label="生成数量">
              <a-input-number v-model:value="genCount" :min="1" :max="10000" style="width: 200px" />
            </a-form-item>
            <a-form-item label="面额（钻石）">
              <a-input-number v-model:value="genCredits" :min="1" style="width: 200px" />
            </a-form-item>
            <a-form-item label="有效期（天，0为永不过期）">
              <a-input-number v-model:value="genExpireDays" :min="0" :max="3650" style="width: 200px" />
            </a-form-item>
            <a-form-item>
              <a-button type="primary" :loading="loading" @click="doGenerate">生成</a-button>
            </a-form-item>
          </a-form>
        </a-card>
      </a-tab-pane>
    </a-tabs>
  </div>
</template>

<style scoped>
.form-card { max-width: 600px; border: 1px solid #edf1f7; }
.filter-card, .table-card { border: 1px solid #edf1f7; }
.mb16 { margin-bottom: 16px; }
.table-pagination { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
