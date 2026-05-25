import { defineStore } from 'pinia'
import { treeApi, statsApi } from '@/api'

export const useTreeStore = defineStore('tree', {
  state: () => ({
    treeRecords: [],
    allTreeRecords: [],
    currentRecord: null,
    pagination: {
      page: 1,
      pageSize: 20,
      total: 0
    },
    filters: {
      diseaseType: '',
      status: ''
    },
    statsOverview: null,
    trendData: [],
    loading: false,
    wsConnected: false
  }),

  actions: {
    async fetchTreeRecords(page = 1) {
      this.loading = true
      try {
        const params = {
          page,
          page_size: this.pagination.pageSize,
          ...this.filters
        }
        const data = await treeApi.getTreeRecords(params)
        this.treeRecords = data.data
        this.pagination.total = data.total
        this.pagination.page = data.page
      } catch (error) {
        console.error('获取病树记录失败:', error)
      } finally {
        this.loading = false
      }
    },

    async fetchAllTreeRecords() {
      this.loading = true
      try {
        const data = await treeApi.getAllTreeRecords()
        this.allTreeRecords = data
      } catch (error) {
        console.error('获取所有病树记录失败:', error)
      } finally {
        this.loading = false
      }
    },

    async fetchTreeRecord(id) {
      this.loading = true
      try {
        const data = await treeApi.getTreeRecord(id)
        this.currentRecord = data
      } catch (error) {
        console.error('获取病树详情失败:', error)
      } finally {
        this.loading = false
      }
    },

    async updateTreeRecord(id, data) {
      try {
        const result = await treeApi.updateTreeRecord(id, data)
        const index = this.treeRecords.findIndex(r => r.id === id)
        if (index !== -1) {
          this.treeRecords[index] = result
        }
        const allIndex = this.allTreeRecords.findIndex(r => r.id === id)
        if (allIndex !== -1) {
          this.allTreeRecords[allIndex] = result
        }
        return result
      } catch (error) {
        console.error('更新病树记录失败:', error)
        throw error
      }
    },

    async deleteTreeRecord(id) {
      try {
        await treeApi.deleteTreeRecord(id)
        this.treeRecords = this.treeRecords.filter(r => r.id !== id)
        this.allTreeRecords = this.allTreeRecords.filter(r => r.id !== id)
      } catch (error) {
        console.error('删除病树记录失败:', error)
        throw error
      }
    },

    async fetchStatsOverview() {
      try {
        this.statsOverview = await statsApi.getOverview()
      } catch (error) {
        console.error('获取统计数据失败:', error)
      }
    },

    async fetchTrendData(days = 30) {
      try {
        this.trendData = await statsApi.getTrend(days)
      } catch (error) {
        console.error('获取趋势数据失败:', error)
      }
    },

    addNewTree(record) {
      this.treeRecords.unshift(record)
      this.allTreeRecords.unshift(record)
      if (this.pagination.total) {
        this.pagination.total++
      }
    },

    updateTree(record) {
      const index = this.treeRecords.findIndex(r => r.id === record.id)
      if (index !== -1) {
        this.treeRecords[index] = record
      }
      const allIndex = this.allTreeRecords.findIndex(r => r.id === record.id)
      if (allIndex !== -1) {
        this.allTreeRecords[allIndex] = record
      }
    },

    removeTree(id) {
      this.treeRecords = this.treeRecords.filter(r => r.id !== id)
      this.allTreeRecords = this.allTreeRecords.filter(r => r.id !== id)
      if (this.pagination.total) {
        this.pagination.total--
      }
    },

    setFilters(filters) {
      this.filters = { ...this.filters, ...filters }
    },

    setWsConnected(connected) {
      this.wsConnected = connected
    }
  }
})
