<script setup>
import { onMounted, ref } from 'vue'
import { message, Modal } from 'ant-design-vue'
import { useAdminApi } from '../composables/useAdminApi'

const { listPaymentOrders, refundPaymentOrder } = useAdminApi()

const loading = ref(false)
const items = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const statusFilter = ref('')
const providerFilter = ref('')

const formatTime = (ts) => {
  if (!ts) return '-'
  return new Date(ts).toLocaleString('zh-CN', { hour12: false })
}

const fetchList = async (reset = false) => {
  if (reset) page.value = 1
  loading.value = true
  try {
    const data = await listPaymentOrders({
      limit: pageSize.value,
      offset: (page.value - 1) * pageSize.value,
      status: statusFilter.value,
      provider: providerFilter.value
    })
    items.value = data.items || []
    total.value = data.total || 0
  } catch (e) {
    message.error(e?.response?.data?.error || '加载失败')
  } finally {
    loading.value = false
  }
}

const handleRefund = (order) => {
  Modal.confirm({
    title: '确认退款',
    content: `确定对订单 ${order.order_no} (${order.amount} 元, ${order.diamonds} 钻石) 进行退款？`,
    onOk: async () => {
      await refundPaymentOrder(order.id)
      message.success('退款成功')
      await fetchList()
    }
  })
}

const columns = [
  { title: 'ID', dataIndex: 'id', width: 70 },
  { title: '订单号', dataIndex: 'order_no', width: 200 },
  { title: '用户ID', dataIndex: 'user_id', width: 80 },
  { title: '金额', dataIndex: 'amount', width: 80 },
  { title: '钻石', dataIndex: 'diamonds', width: 70 },
  { title: '套餐', dataIndex: 'plan_name', width: 100 },
  { title: '支付方式', dataIndex: 'provider', width: 100 },
  { title: '状态', dataIndex: 'status', width: 100 },
  { title: '支付时间', dataIndex: 'paid_at', width: 180 },
  { title: '创建时间', dataIndex: 'created_at', width: 180 },
  { title: '操作', dataIndex: 'actions', width: 100 }
]

onMounted(fetchList)
</script>

<template>
  <div>
    <a-card class="mb16 filter-card">
      <a-form layout="inline">
        <a-form-item label="状态">
          <a-select v-model:value="statusFilter" allow-clear style="width: 130px" @change="fetchList(true)">
            <a-select-option value="">全部</a-select-option>
            <a-select-option value="pending">待支付</a-select-option>
            <a-select-option value="paid">已支付</a-select-option>
            <a-select-option value="refunded">已退款</a-select-option>
            <a-select-option value="expired">已过期</a-select-option>
          </a-select>
        </a-form-item>
        <a-form-item label="支付方式">
          <a-select v-model:value="providerFilter" allow-clear style="width: 140px" @change="fetchList(true)">
            <a-select-option value="">全部</a-select-option>
            <a-select-option value="linuxdo">Linux.do</a-select-option>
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
        :scroll="{ x: 1300 }"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.dataIndex === 'status'">
            <a-tag :color="record.status === 'paid' ? 'green' : record.status === 'pending' ? 'orange' : record.status === 'refunded' ? 'red' : 'default'">
              {{ record.status }}
            </a-tag>
          </template>
          <template v-else-if="column.dataIndex === 'paid_at' || column.dataIndex === 'created_at'">
            {{ formatTime(record[column.dataIndex]) }}
          </template>
          <template v-else-if="column.dataIndex === 'actions'">
            <a-button v-if="record.status === 'paid'" size="small" @click="handleRefund(record)">退款</a-button>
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
  </div>
</template>

<style scoped>
.filter-card, .table-card { border: 1px solid #edf1f7; }
.mb16 { margin-bottom: 16px; }
.table-pagination { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
