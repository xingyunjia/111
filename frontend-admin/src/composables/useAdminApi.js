import axios from 'axios'

const ADMIN_TOKEN_KEY = 'admin_token'

export function getStoredAdminToken() {
  const token = localStorage.getItem(ADMIN_TOKEN_KEY) || ''
  console.log('[useAdminApi] getStoredAdminToken:', {
    token: token ? `${token.substring(0, 30)}...` : 'empty',
    tokenLength: token.length,
    hasThreeDots: token.split('.').length === 3
  })
  return token
}

export function saveAdminToken(token) {
  const value = (token || '').trim()
  console.log('[useAdminApi] saveAdminToken:', {
    token: value ? `${value.substring(0, 30)}...` : 'empty',
    tokenLength: value.length,
    hasThreeDots: value.split('.').length === 3
  })
  if (value) {
    localStorage.setItem(ADMIN_TOKEN_KEY, value)
    return
  }
  localStorage.removeItem(ADMIN_TOKEN_KEY)
}

function adminHeaders() {
  const token = getStoredAdminToken()
  if (!token) {
    console.log('[useAdminApi] adminHeaders: no token, returning empty headers')
    return {}
  }
  const isJWT = token.split('.').length === 3
  let headers
  if (isJWT) {
    headers = { Authorization: `Bearer ${token}` }
  } else {
    headers = { 'X-Admin-Token': token }
  }
  console.log('[useAdminApi] adminHeaders:', { isJWT, headers: Object.keys(headers) })
  return headers
}

async function get(url, params = {}) {
  console.log('[useAdminApi] GET request:', url, { params })
  const { data } = await axios.get(url, { params, headers: adminHeaders() })
  return data
}

async function post(url, body = {}) {
  console.log('[useAdminApi] POST request:', url, { body })
  const { data } = await axios.post(url, body, { headers: adminHeaders() })
  return data
}

async function put(url, body = {}) {
  console.log('[useAdminApi] PUT request:', url, { body })
  const { data } = await axios.put(url, body, { headers: adminHeaders() })
  return data
}

async function del(url) {
  console.log('[useAdminApi] DELETE request:', url)
  const { data } = await axios.delete(url, { headers: adminHeaders() })
  return data
}

export function useAdminApi() {
  return {
    getStoredAdminToken,
    saveAdminToken,

    async adminLogin(email, password) {
      console.log('[useAdminApi] adminLogin called:', { email })
      const { data } = await axios.post('/api/admin/login', { email, password })
      console.log('[useAdminApi] adminLogin response:', data)
      return data
    },

    async getDashboardStats() { return get('/api/admin/stats') },

    async listUsers(params) { return get('/api/admin/users', params) },
    async getUser(id) { return get(`/api/admin/users/${id}`) },
    async banUser(id) { return post(`/api/admin/users/${id}/ban`) },
    async unbanUser(id) { return post(`/api/admin/users/${id}/unban`) },
    async setRole(id, role) { return put(`/api/admin/users/${id}/role`, { role }) },
    async resetPassword(id, newPassword) { return post(`/api/admin/users/${id}/reset-password`, { new_password: newPassword }) },

    async grantCredits(body) { return post('/api/admin/credits/grant', body) },
    async listCreditTransactions(params) { return get('/api/admin/credits/transactions', params) },

    async listLicenses(params) { return get('/api/admin/licenses', params) },
    async generateLicenses(body) { return post('/api/admin/licenses/generate', body) },
    async disableLicense(id) { return post(`/api/admin/licenses/${id}/disable`) },
    async deleteLicense(id) { return del(`/api/admin/licenses/${id}`) },

    async listAdminInspirations(params) { return get('/api/admin/inspirations', params) },
    async reviewInspiration(id, body) { return post(`/api/admin/inspirations/${id}/review`, body) },

    async listPaymentOrders(params) { return get('/api/admin/payment/orders', params) },
    async refundPaymentOrder(id) { return post(`/api/admin/payment/orders/${id}/refund`) },

    async listAuditLogs(params) { return get('/api/admin/audit-logs', params) },
  }
}
