<script setup>
import { h, onMounted, ref } from 'vue'
import { message, Modal } from 'ant-design-vue'
import { ExclamationCircleOutlined } from '@ant-design/icons-vue'
import { useAdminApi } from '../composables/useAdminApi'

const { listUsers, banUser, unbanUser, setRole, resetPassword } = useAdminApi()

const loading = ref(false)
const items = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const statusFilter = ref('')

// 密码重置相关
const resetPasswordVisible = ref(false)
const resetPasswordLoading = ref(false)
const resetPasswordUser = ref(null)
const newPassword = ref('')
const confirmPassword = ref('')

const formatTime = (ts) => {
  if (!ts) return '-'
  return new Date(ts).toLocaleString('zh-CN', { hour12: false })
}

const roleColor = (role) => {
  if (role === 'admin') return 'red'
  if (role === 'operator') return 'orange'
  return 'default'
}

const roleLabel = (role) => {
  if (role === 'admin') return '管理员'
  if (role === 'operator') return '运营'
  return '用户'
}

const fetchList = async (resetPage = false) => {
  if (resetPage) page.value = 1
  loading.value = true
  try {
    const data = await listUsers({
      limit: pageSize.value,
      offset: (page.value - 1) * pageSize.value,
      q: keyword.value.trim(),
      status: statusFilter.value
    })
    items.value = data.items || []
    total.value = data.total || 0
  } catch (e) {
    message.error(e?.response?.data?.error || '加载用户列表失败')
  } finally {
    loading.value = false
  }
}

const onSearch = () => fetchList(true)

const handleBan = (user) => {
  Modal.confirm({
    title: '确认封禁',
    icon: h(ExclamationCircleOutlined),
    content: `确定封禁用户 ${user.nickname} (UID: ${user.id}) 吗？`,
    onOk: async () => {
      await banUser(user.id)
      message.success('已封禁')
      await fetchList()
    }
  })
}

const handleUnban = async (user) => {
  await unbanUser(user.id)
  message.success('已解封')
  await fetchList()
}

const changeRole = async (user, role) => {
  try {
    await setRole(user.id, role)
    message.success('角色已更新')
    await fetchList()
  } catch (e) {
    message.error(e?.response?.data?.error || '更新失败')
  }
}

// 打开密码重置弹窗
const openResetPassword = (user) => {
  resetPasswordUser.value = user
  newPassword.value = ''
  confirmPassword.value = ''
  resetPasswordVisible.value = true
}

// 关闭密码重置弹窗
const closeResetPassword = () => {
  resetPasswordVisible.value = false
  resetPasswordUser.value = null
  newPassword.value = ''
  confirmPassword.value = ''
}

// 确认密码重置
const handleResetPassword = async () => {
  if (!newPassword.value) {
    message.error('请输入新密码')
    return
  }
  if (newPassword.value.length < 6) {
    message.error('密码长度至少6位')
    return
  }
  if (newPassword.value !== confirmPassword.value) {
    message.error('两次输入的密码不一致')
    return
  }
  
  resetPasswordLoading.value = true
  try {
    await resetPassword(resetPasswordUser.value.id, newPassword.value)
    message.success('密码重置成功')
    closeResetPassword()
  } catch (e) {
    message.error(e?.response?.data?.error || '密码重置失败')
  } finally {
    resetPasswordLoading.value = false
  }
}

const toTitle = (s) => (s || '').charAt(0).toUpperCase() + (s || '').slice(1)

const columns = [
  { title: 'ID', dataIndex: 'id', width: 80 },
  { title: '邮箱', dataIndex: 'email', width: 220 },
  { title: '昵称', dataIndex: 'nickname', width: 150 },
  { title: '角色', dataIndex: 'role', width: 140 },
  { title: '状态', dataIndex: 'status', width: 100 },
  { title: '钻石', dataIndex: 'credits', width: 80 },
  { title: '邀请码', dataIndex: 'invite_code', width: 130 },
  { title: '注册时间', dataIndex: 'created_at', width: 180 },
  { title: '最后登录', dataIndex: 'last_login_at', width: 180 },
  { title: '操作', dataIndex: 'actions', width: 240 }
]

onMounted(fetchList)
</script>

<template>
  <a-card class="mb16 filter-card">
    <a-form layout="inline">
      <a-form-item label="搜索">
        <a-input v-model:value="keyword" allow-clear style="width: 260px" placeholder="邮箱/昵称" @press-enter="onSearch" />
      </a-form-item>
      <a-form-item label="状态">
        <a-select v-model:value="statusFilter" allow-clear style="width: 120px" @change="onSearch">
          <a-select-option value="">全部</a-select-option>
          <a-select-option value="active">正常</a-select-option>
          <a-select-option value="banned">封禁</a-select-option>
        </a-select>
      </a-form-item>
      <a-form-item>
        <a-button type="primary" @click="onSearch">查询</a-button>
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
      size="middle"
      :scroll="{ x: 1400 }"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'role'">
          <a-select
            :value="record.role"
            size="small"
            style="width: 100px"
            @change="(val) => changeRole(record, val)"
          >
            <a-select-option value="user">用户</a-select-option>
            <a-select-option value="operator">运营</a-select-option>
            <a-select-option value="admin">管理员</a-select-option>
          </a-select>
        </template>
        <template v-else-if="column.dataIndex === 'status'">
          <a-tag :color="record.status === 'active' ? 'green' : 'red'">{{ record.status }}</a-tag>
        </template>
        <template v-else-if="column.dataIndex === 'actions'">
          <a-button
            v-if="record.status === 'active'"
            danger size="small"
            @click="handleBan(record)"
          >封禁</a-button>
          <a-button
            v-else
            type="primary" size="small"
            @click="handleUnban(record)"
          >解封</a-button>
          <a-divider type="vertical" />
          <a-button size="small" @click="openResetPassword(record)">重置密码</a-button>
        </template>
        <template v-else-if="column.dataIndex === 'created_at' || column.dataIndex === 'last_login_at'">
          {{ formatTime(record[column.dataIndex]) }}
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

  <!-- 密码重置模态框 -->
  <a-modal
    v-model:open="resetPasswordVisible"
    title="重置用户密码"
    :confirm-loading="resetPasswordLoading"
    ok-text="确认重置"
    cancel-text="取消"
    @ok="handleResetPassword"
    @cancel="closeResetPassword"
  >
    <a-form layout="vertical">
      <a-form-item label="用户信息">
        <a-descriptions :column="1" size="small">
          <a-descriptions-item label="用户ID">{{ resetPasswordUser?.id }}</a-descriptions-item>
          <a-descriptions-item label="邮箱">{{ resetPasswordUser?.email }}</a-descriptions-item>
          <a-descriptions-item label="昵称">{{ resetPasswordUser?.nickname }}</a-descriptions-item>
        </a-descriptions>
      </a-form-item>
      <a-form-item label="新密码" required>
        <a-input-password
          v-model:value="newPassword"
          placeholder="请输入新密码（至少6位）"
          :minlength="6"
        />
      </a-form-item>
      <a-form-item label="确认密码" required>
        <a-input-password
          v-model:value="confirmPassword"
          placeholder="请再次输入新密码"
          :minlength="6"
        />
      </a-form-item>
    </a-form>
  </a-modal>
</template>

<style scoped>
.filter-card, .table-card { border: 1px solid #edf1f7; }
.mb16 { margin-bottom: 16px; }
.table-pagination { display: flex; justify-content: flex-end; margin-top: 16px; }
</style>
