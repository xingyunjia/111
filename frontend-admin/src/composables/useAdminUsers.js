import axios from 'axios'

const ADMIN_TOKEN_KEY = 'admin_token'

function getStoredAdminToken() {
  return localStorage.getItem(ADMIN_TOKEN_KEY) || ''
}

function adminHeaders() {
  const token = getStoredAdminToken()
  if (!token) return {}
  return { 'X-Admin-Token': token }
}

export function useAdminUsers() {
  async function listAdminUsers(params = {}) {
    const { data } = await axios.get('/api/admin/users', {
      params,
      headers: adminHeaders()
    })
    return data
  }

  async function updateAdminUser(userID, payload = {}) {
    const { data } = await axios.patch(`/api/admin/users/${userID}`, payload, {
      headers: adminHeaders()
    })
    return data
  }

  return {
    listAdminUsers,
    updateAdminUser,
    getStoredAdminToken
  }
}
