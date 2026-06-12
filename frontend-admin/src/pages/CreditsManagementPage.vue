<script setup>
import { onMounted, ref } from 'vue'
import { message, Modal } from 'ant-design-vue'
import { useAdminApi } from '../composables/useAdminApi'

const { grantCredits, listCreditTransactions } = useAdminApi()

const activeTab = ref('grant')
const loading = ref(false)

// Grant form
const grantUserIDs = ref('')
const grantDelta = ref(100)
const grantNote = ref('')

// Transaction list
const txItems = ref([])
const txTotal = ref(0)
const txPage = ref(1)
const txPageSize = ref(20)
const txUserID = ref('')
const txType = ref('')

const formatTime = (ts) => {
  if (!ts) return '-'
  return new Date(ts).toLocaleString('zh-CN', { hour12: false })
}

const fetchTx = async (reset = false) => {
  if (reset) txPage.value = 1
  loading.value = true
  try {
    const data = await listCreditTransactions({
      limit: txPageSize.value,
      offset: (txPage.value - 1) * txPageSize.value,
      user_id: txUserID.value.trim(),
      type: txType.value
    })
    txItems.value = data.items || []
    txTotal.value = data.total || 0
  } catch (e) {
    message.error(e?.response?.data?.error || '加载失败')
  } finally {
    loading.value = false
  }
}

const doGrant = async () => {
  const ids = grantUserIDs.value.split(',').map(s => s.trim()).filter(Boolean).map(Number)
  if (!ids.length || !grantDelta.value) {
    message.warning('请输入有效的用户ID和数额')
    return
  }
  loading.value = true
  try {
    await grantCredits({ user_ids: ids, delta: grantDelta.value, note: grantNote.value })
    message.success('发放成功')
    grantUserIDs.value = ''
    grantDelta.value = 100
    grantNote.value = ''
  } catch (e) {
    message.error(e?.response?.data?.error || '发放失败')
  } finally {
    loading.value = false
  }
}

const txColumns = [
  { title: 'ID', dataIndex: 'id', width: 80 },
  { title: '用户ID', dataIndex: 'user_id', width: 90 },
  { title: '变动', dataIndex: 'delta', width: 80 },
  { title: '余额', dataIndex: 'balance_after', width: 80 },
  { title: '类型', dataIndex: 'type', width: 140 },
  { title: '来源', dataIndex: 'source', width: 140 },
  { title: '备注', dataIndex: 'note', width: 250 },
  { title: '时间', dataIndex: 'created_at', width: 180 }
]

onMounted(() => fetchTx())
</script>

<template>
  <div>
    <a-tabs v-model:activeKey="activeTab" @change="fetchTx">
      <a-tab-pane key="grant" tab="额度发放">
        <a-card class="form-card">
          <a-form layout="vertical">
            <a-form-item label="用户ID（多个用逗号分隔）">
              <a-input v-model:value="grantUserIDs" placeholder="例如: 1,2,3" />
            </a-form-item>
            <a-form-item label="数额（正数发放，负数扣除）">
              <a-input-number v-model:value="grantDelta" :min="-100000" :max="100000" style="width: 200px" />
            </a-form-item>
            <a-form-item label="备注">
              <a-input v-model:value="grantNote" placeholder="发放原因" />
            </a-form-item>
            <a-form-item>
              <a-button type="primary" :loading="loading" @click="doGrant">提交</a-button>
            </a-form-item>
          </a-form>
        </a-card>
      </a-tab-pane>
      <a-tab-pane key="history" tab="流水查询">
        <a-card class="mb16 filter-card">
          <a-form layout="inline">
            <a-form-item label="用户ID">
              <a-input v-model:value="txUserID" allow-clear style="width: 120px" @press-enter="fetchTx(true)" />
            </a-form-item>
            <a-form-item label="类型">
              <a-input v-model:value="txType" allow-clear style="width: 160px" placeholder="如: admin_adjust" @press-enter="fetchTx(true)" />
            </a-form-item>
            <a-form-item>
              <a-button type="primary" @click="fetchTx(true)">查询</a-button>
            </a-form-item>
          </a-form>
        </a-card>
        <a-card class="table-card">
          <a-table
            :columns="txColumns"
            :data-source="txItems"
            :loading="loading"
            :pagination="false"
            :row-key="(r) => r.id"
            size="small"
            :scroll="{ x: 1100 }"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.dataIndex === 'delta'">
                <span :style="{ color: record.delta > 0 ? '#52c41a' : '#ff4d4f' }">
                  {{ record.delta > 0 ? '+' : '' }}{{ record.delta }}
                </span>
              </template>
              <template v-else-if="column.dataIndex === 'created_at'">
                {{ formatTime(record.created_at) }}
              </template>
            </template>
          </a-table>
          <div class="table-pagination">
            <a-pagination
              :current="txPage"
              :page-size="txPageSize"
              :total="txTotal"
              :show-size-changer="false"
              @change="(p) => { txPage = p; fetchTx() }"
            />
          </div>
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
