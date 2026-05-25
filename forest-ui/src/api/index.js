import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 30000
})

api.interceptors.response.use(
  response => response.data,
  error => {
    console.error('API Error:', error)
    return Promise.reject(error)
  }
)

export const treeApi = {
  getTreeRecords: (params = {}) => api.get('/trees', { params }),
  getAllTreeRecords: () => api.get('/trees/all'),
  getTreeRecord: (id) => api.get(`/trees/${id}`),
  createTreeRecord: (data) => api.post('/trees', data),
  updateTreeRecord: (id, data) => api.put(`/trees/${id}`, data),
  deleteTreeRecord: (id) => api.delete(`/trees/${id}`)
}

export const dispatchApi = {
  dispatchToRanger: (data) => api.post('/dispatch', data),
  getRangers: () => api.get('/dispatch/rangers'),
  getRangersNearby: (lat, lng) => api.get('/dispatch/rangers/nearby', { params: { lat, lng } })
}

export const statsApi = {
  getOverview: () => api.get('/stats/overview'),
  getTrend: (days = 30) => api.get('/stats/trend', { params: { days } })
}

export default api
