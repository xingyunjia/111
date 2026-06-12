<script setup>
import { computed, h, onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import {
  DashboardOutlined,
  UserOutlined,
  FileSearchOutlined,
  DollarOutlined,
  KeyOutlined,
  WalletOutlined,
  AuditOutlined,
  LockOutlined,
} from '@ant-design/icons-vue'
import { useAdminApi, getStoredAdminToken, saveAdminToken } from './composables/useAdminApi'
import InspirationReviewPage from './pages/InspirationReviewPage.vue'
import UserListPage from './pages/UserListPage.vue'
import CreditsManagementPage from './pages/CreditsManagementPage.vue'
import LicenseManagementPage from './pages/LicenseManagementPage.vue'
import PaymentOrdersPage from './pages/PaymentOrdersPage.vue'
import AuditLogPage from './pages/AuditLogPage.vue'

const { getDashboardStats } = useAdminApi()

const adminToken = ref(getStoredAdminToken())
const loginTokenInput = ref(adminToken.value)
const loginEmail = ref('')
const loginPassword = ref('')
const loginMode = ref('token')
const authLoading = ref(false)

const activeModule = ref('dashboard')
const stats = ref(null)

const hasAdminToken = computed(() => !!adminToken.value)

const moduleMenuItems = [
  { key: 'dashboard', icon: () => h(DashboardOutlined), label: '仪表盘' },
  { key: 'user_list', icon: () => h(UserOutlined), label: '用户管理' },
  { key: 'inspiration_review', icon: () => h(FileSearchOutlined), label: '灵感审核' },
  { key: 'credits', icon: () => h(DollarOutlined), label: '额度管理' },
  { key: 'licenses', icon: () => h(KeyOutlined), label: '兑换码管理' },
  { key: 'payment_orders', icon: () => h(WalletOutlined), label: '支付订单' },
  { key: 'audit_logs', icon: () => h(AuditOutlined), label: '审计日志' },
]

const moduleTitle = computed(() => {
  const m = moduleMenuItems.find(i => i.key === activeModule.value)
  return m ? m.label : ''
})

const logout = () => {
  saveAdminToken('')
  adminToken.value = ''
  loginTokenInput.value = ''
  stats.value = null
  message.info('已退出登录')
}

const verifyToken = async () => {
  console.log('Verifying admin token...')
  try {
    stats.value = await getDashboardStats()
    console.log('Token verified successfully')
    return true
  } catch (error) {
    console.error('Token verification failed:', error)
    throw error
  }
}

const authenticate = async () => {
  authLoading.value = true
  try {
    if (loginMode.value === 'token') {
      const token = loginTokenInput.value.trim()
      if (!token) {
        message.warning('请输入管理端 Token')
        return
      }
      saveAdminToken(token)
      adminToken.value = getStoredAdminToken()
    } else {
      if (!loginEmail.value || !loginPassword.value) {
        message.warning('请输入邮箱和密码')
        return
      }
      console.log('Attempting admin login for:', loginEmail.value)
      const res = await useAdminApi().adminLogin(loginEmail.value.trim(), loginPassword.value)
      console.log('Login response:', res)
      if (res?.token) {
        saveAdminToken(res.token)
        adminToken.value = getStoredAdminToken()
      } else {
        throw new Error('登录失败：未返回 token')
      }
    }
    await verifyToken()
    message.success('登录成功')
  } catch (error) {
    console.error('Login error:', error)
    logout()
    const errorMsg = error?.response?.data?.error || error?.message || '登录失败或服务不可用'
    message.error(errorMsg)
  } finally {
    authLoading.value = false
  }
}

const fetchStats = async () => {
  try {
    stats.value = await getDashboardStats()
  } catch (error) {
    console.error('Failed to fetch stats:', error)
  }
}

onMounted(async () => {
  if (hasAdminToken.value) {
    loginTokenInput.value = adminToken.value
    try {
      await fetchStats()
    } catch (error) {
      console.error('Failed to fetch stats on mount:', error)
    }
  }
})
</script>

<template>
  <div v-if="!hasAdminToken" class="login-shell">
    <div class="login-grid">
      <section class="intro-panel">
        <span class="intro-badge">ADMIN PANEL</span>
        <h1>果漾AI 管理端</h1>
        <p>统一管理用户、审核、额度、兑换码和支付订单。</p>
      </section>

      <a-card class="login-card" :bordered="false">
        <div class="login-head">
          <span class="logo-mark">GY</span>
          <div>
            <h2>管理端登录</h2>
            <p>请输入后端配置的 ADMIN_TOKEN</p>
          </div>
        </div>
        <a-alert type="info" show-icon message="仅授权管理员可访问此后台" class="login-alert" />
        <div style="display:flex;gap:8px;align-items:center;margin-bottom:10px">
          <a-button type="link" @click="loginMode = 'token'" :disabled="loginMode==='token'">使用静态 Token</a-button>
          <a-button type="link" @click="loginMode = 'credentials'" :disabled="loginMode==='credentials'">使用邮箱/密码登录</a-button>
        </div>

        <template v-if="loginMode==='token'">
          <a-input-password
            v-model:value="loginTokenInput"
            size="large"
            :prefix="h(LockOutlined)"
            placeholder="请输入 ADMIN_TOKEN 或 管理员 JWT"
            @press-enter="authenticate"
          />
        </template>
        <template v-else>
          <a-input v-model:value="loginEmail" size="large" placeholder="管理员邮箱" @press-enter="authenticate" />
          <a-input-password v-model:value="loginPassword" size="large" placeholder="密码" @press-enter="authenticate" />
        </template>

        <a-button type="primary" size="large" block :loading="authLoading" @click="authenticate">登录</a-button>
      </a-card>
    </div>
  </div>

  <a-layout v-else class="admin-layout">
    <a-layout-sider :width="232" theme="dark" class="admin-sider">
      <div class="sider-logo">
        <span class="logo-mark">GY</span>
        <div class="logo-text">
          <strong>果漾AI</strong>
          <span>Admin Workspace</span>
        </div>
      </div>
      <a-menu
        theme="dark"
        mode="inline"
        :items="moduleMenuItems"
        :selected-keys="[activeModule]"
        @select="({ key }) => { activeModule = key; if (key === 'dashboard') fetchStats() }"
      />
    </a-layout-sider>

    <a-layout>
      <a-layout-header class="admin-header">
        <div class="header-left">
          <h2>{{ moduleTitle }}</h2>
        </div>
        <div class="header-right">
          <a-tag color="blue">已登录</a-tag>
          <a-button @click="logout">退出登录</a-button>
        </div>
      </a-layout-header>

      <a-layout-content class="admin-content">
        <!-- Dashboard -->
        <template v-if="activeModule === 'dashboard'">
          <a-row :gutter="16">
            <a-col :xs="12" :sm="8" :md="4">
              <a-card class="stat-card"><a-statistic title="用户总数" :value="stats?.total_users || 0" /></a-card>
            </a-col>
            <a-col :xs="12" :sm="8" :md="4">
              <a-card class="stat-card"><a-statistic title="生成记录" :value="stats?.total_generations || 0" /></a-card>
            </a-col>
            <a-col :xs="12" :sm="8" :md="4">
              <a-card class="stat-card"><a-statistic title="灵感帖" :value="stats?.total_inspirations || 0" /></a-card>
            </a-col>
            <a-col :xs="12" :sm="8" :md="4">
              <a-card class="stat-card"><a-statistic title="待审核" :value="stats?.pending_reviews || 0" /></a-card>
            </a-col>
            <a-col :xs="12" :sm="8" :md="4">
              <a-card class="stat-card"><a-statistic title="总钻石" :value="stats?.total_credits || 0" /></a-card>
            </a-col>
            <a-col :xs="12" :sm="8" :md="4">
              <a-card class="stat-card"><a-statistic title="支付订单" :value="stats?.total_orders || 0" /></a-card>
            </a-col>
          </a-row>
        </template>

        <UserListPage v-else-if="activeModule === 'user_list'" />
        <InspirationReviewPage v-else-if="activeModule === 'inspiration_review'" />
        <CreditsManagementPage v-else-if="activeModule === 'credits'" />
        <LicenseManagementPage v-else-if="activeModule === 'licenses'" />
        <PaymentOrdersPage v-else-if="activeModule === 'payment_orders'" />
        <AuditLogPage v-else-if="activeModule === 'audit_logs'" />
      </a-layout-content>
    </a-layout>
  </a-layout>
</template>

<style>
body { margin: 0; font-family: 'PingFang SC','Microsoft YaHei',sans-serif; }
</style>

<style scoped>
.login-shell {
  min-height: 100vh; padding: 24px; display: flex; align-items: center; justify-content: center;
  background: radial-gradient(circle at 10% 15%, rgba(22,119,255,0.18), transparent 36%),
    radial-gradient(circle at 84% 5%, rgba(0,21,41,0.16), transparent 42%), #f3f6fb;
}
.login-grid { width: 100%; max-width: 900px; display: grid; grid-template-columns: 1fr 1fr; gap: 18px; }
.intro-panel {
  border-radius: 16px; padding: 34px; color: #fff;
  background: radial-gradient(circle at 20% 20%, rgba(126,194,255,0.3), transparent 40%),
    linear-gradient(150deg, #0a315f 0%, #0b3a73 50%, #1b4f9d 100%);
  box-shadow: 0 16px 40px rgba(16,58,110,0.25);
}
.intro-badge { font-size: 11px; letter-spacing: 0.12em; opacity: 0.78; }
.intro-panel h1 { margin: 14px 0 10px; font-size: 32px; line-height: 1.15; }
.intro-panel p { margin: 0; color: rgba(255,255,255,0.86); font-size: 14px; }
.login-card { border-radius: 16px; box-shadow: 0 12px 36px rgba(0,0,0,0.08); }
.login-head { display: flex; align-items: center; gap: 12px; margin-bottom: 12px; }
.login-head h2 { margin: 0; font-size: 22px; }
.login-head p { margin: 2px 0 0; color: rgba(0,0,0,0.45); font-size: 13px; }
.login-alert { margin-bottom: 12px; }
.admin-layout { min-height: 100vh; background: #f3f5f9; }
.admin-sider { box-shadow: 2px 0 10px rgba(0,21,41,0.35); }
.sider-logo { height: 64px; display: flex; align-items: center; gap: 10px; padding: 0 16px; }
.logo-mark {
  width: 30px; height: 30px; border-radius: 7px; display: inline-flex;
  align-items: center; justify-content: center; font-weight: 700;
  color: #001529; background: linear-gradient(135deg, #8fccff, #ffffff);
}
.logo-text { display: flex; flex-direction: column; color: #fff; line-height: 1.1; }
.logo-text strong { font-size: 13px; }
.logo-text span { font-size: 12px; color: rgba(255,255,255,0.72); }
.admin-header {
  height: 64px; padding: 0 20px; background: #fff; border-bottom: 1px solid #e9edf3;
  display: flex; align-items: center; justify-content: space-between;
}
.header-left h2 { margin: 0; font-size: 18px; font-weight: 600; color: rgba(0,0,0,0.88); }
.header-right { display: flex; align-items: center; gap: 8px; }
.admin-content { padding: 16px; }
.stat-card { border: 1px solid #eef2f8; margin-bottom: 16px; }

@media (max-width: 1200px) { .login-grid { grid-template-columns: 1fr; } .intro-panel { min-height: 200px; } }
@media (max-width: 640px) { .login-shell { padding: 12px; } .intro-panel { padding: 20px; } .intro-panel h1 { font-size: 28px; } }
</style>
