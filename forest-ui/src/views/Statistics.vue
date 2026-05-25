<template>
  <div class="statistics">
    <div class="stats-header">
      <h2>数据统计</h2>
      <el-radio-group v-model="timeRange" @change="fetchTrendData">
        <el-radio-button value="7">近7天</el-radio-button>
        <el-radio-button value="30">近30天</el-radio-button>
        <el-radio-button value="90">近90天</el-radio-button>
      </el-radio-group>
    </div>

    <div class="stats-content">
      <div class="overview-cards">
        <el-card class="stat-card total">
          <div class="card-icon">
            <el-icon :size="32"><Tree /></el-icon>
          </div>
          <div class="card-info">
            <div class="card-value">{{ statsOverview?.total_trees || 0 }}</div>
            <div class="card-label">病树总数</div>
          </div>
        </el-card>

        <el-card class="stat-card today">
          <div class="card-icon">
            <el-icon :size="32"><Warning /></el-icon>
          </div>
          <div class="card-info">
            <div class="card-value">{{ statsOverview?.today_new || 0 }}</div>
            <div class="card-label">今日新增</div>
          </div>
        </el-card>

        <el-card class="stat-card pending">
          <div class="card-icon">
            <el-icon :size="32"><Clock /></el-icon>
          </div>
          <div class="card-info">
            <div class="card-value">{{ pendingCount }}</div>
            <div class="card-label">待处理</div>
          </div>
        </el-card>

        <el-card class="stat-card treated">
          <div class="card-icon">
            <el-icon :size="32"><CircleCheck /></el-icon>
          </div>
          <div class="card-info">
            <div class="card-value">{{ treatedCount }}</div>
            <div class="card-label">已处理</div>
          </div>
        </el-card>
      </div>

      <div class="charts-row">
        <el-card class="chart-card">
          <template #header>
            <div class="chart-header">
              <span>新增趋势</span>
            </div>
          </template>
          <div ref="trendChartRef" class="chart-container"></div>
        </el-card>

        <el-card class="chart-card">
          <template #header>
            <div class="chart-header">
              <span>病害类型分布</span>
            </div>
          </template>
          <div ref="diseaseChartRef" class="chart-container"></div>
        </el-card>
      </div>

      <div class="charts-row">
        <el-card class="chart-card">
          <template #header>
            <div class="chart-header">
              <span>严重程度分布</span>
            </div>
          </template>
          <div ref="severityChartRef" class="chart-container"></div>
        </el-card>

        <el-card class="chart-card">
          <template #header>
            <div class="chart-header">
              <span>处理状态分布</span>
            </div>
          </template>
          <div ref="statusChartRef" class="chart-container"></div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, computed, watch, nextTick } from 'vue'
import { useTreeStore } from '@/stores/tree'
import * as echarts from 'echarts'
import { DISEASE_TYPE_LABELS, STATUS_LABELS } from '@/types'

const treeStore = useTreeStore()

const timeRange = ref('30')
const trendChartRef = ref(null)
const diseaseChartRef = ref(null)
const severityChartRef = ref(null)
const statusChartRef = ref(null)

let trendChart = null
let diseaseChart = null
let severityChart = null
let statusChart = null

const statsOverview = computed(() => treeStore.statsOverview)

const pendingCount = computed(() => {
  const records = treeStore.allTreeRecords
  return records.filter(r => r.status === 'pending').length
})

const treatedCount = computed(() => {
  const records = treeStore.allTreeRecords
  return records.filter(r => r.status === 'treated' || r.status === 'removed').length
})

function initTrendChart() {
  if (!trendChartRef.value) return

  trendChart = echarts.init(trendChartRef.value, 'dark')

  const dates = treeStore.trendData.map(d => d.date)
  const counts = treeStore.trendData.map(d => d.count)

  trendChart.setOption({
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(26, 35, 50, 0.9)',
      borderColor: 'rgba(255, 255, 255, 0.1)',
      textStyle: { color: '#fff' }
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: dates,
      axisLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.2)' } },
      axisLabel: { color: 'rgba(255, 255, 255, 0.7)' }
    },
    yAxis: {
      type: 'value',
      axisLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.2)' } },
      axisLabel: { color: 'rgba(255, 255, 255, 0.7)' },
      splitLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.1)' } }
    },
    series: [{
      name: '新增数量',
      type: 'line',
      smooth: true,
      symbol: 'circle',
      symbolSize: 8,
      data: counts,
      lineStyle: {
        color: '#52B788',
        width: 3
      },
      itemStyle: {
        color: '#52B788',
        borderColor: '#fff',
        borderWidth: 2
      },
      areaStyle: {
        color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: 'rgba(82, 183, 136, 0.3)' },
          { offset: 1, color: 'rgba(82, 183, 136, 0.05)' }
        ])
      }
    }]
  })
}

function initDiseaseChart() {
  if (!diseaseChartRef.value || !statsOverview.value) return

  diseaseChart = echarts.init(diseaseChartRef.value, 'dark')

  const data = Object.entries(statsOverview.value.by_disease || {}).map(([key, value]) => ({
    name: DISEASE_TYPE_LABELS[key] || key,
    value
  }))

  diseaseChart.setOption({
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      backgroundColor: 'rgba(26, 35, 50, 0.9)',
      borderColor: 'rgba(255, 255, 255, 0.1)',
      textStyle: { color: '#fff' }
    },
    legend: {
      orient: 'vertical',
      right: '5%',
      top: 'center',
      textStyle: { color: 'rgba(255, 255, 255, 0.7)' }
    },
    series: [{
      type: 'pie',
      radius: ['40%', '70%'],
      center: ['40%', '50%'],
      avoidLabelOverlap: false,
      itemStyle: {
        borderRadius: 8,
        borderColor: '#1A2332',
        borderWidth: 2
      },
      label: {
        show: false
      },
      data,
      color: ['#D62828', '#E76F51', '#F4A261', '#52B788']
    }]
  })
}

function initSeverityChart() {
  if (!severityChartRef.value || !statsOverview.value) return

  severityChart = echarts.init(severityChartRef.value, 'dark')

  const data = Object.entries(statsOverview.value.by_severity || {}).map(([key, value]) => ({
    name: { 1: '轻微', 2: '轻度', 3: '中度', 4: '重度', 5: '严重' }[key] || key,
    value
  }))

  severityChart.setOption({
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      backgroundColor: 'rgba(26, 35, 50, 0.9)',
      borderColor: 'rgba(255, 255, 255, 0.1)',
      textStyle: { color: '#fff' }
    },
    xAxis: {
      type: 'category',
      data: data.map(d => d.name),
      axisLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.2)' } },
      axisLabel: { color: 'rgba(255, 255, 255, 0.7)' }
    },
    yAxis: {
      type: 'value',
      axisLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.2)' } },
      axisLabel: { color: 'rgba(255, 255, 255, 0.7)' },
      splitLine: { lineStyle: { color: 'rgba(255, 255, 255, 0.1)' } }
    },
    series: [{
      type: 'bar',
      data: data.map(d => d.value),
      barWidth: '50%',
      itemStyle: {
        color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: '#E76F51' },
          { offset: 1, color: '#D62828' }
        ]),
        borderRadius: [4, 4, 0, 0]
      }
    }]
  })
}

function initStatusChart() {
  if (!statusChartRef.value) return

  statusChart = echarts.init(statusChartRef.value, 'dark')

  const records = treeStore.allTreeRecords
  const statusCount = {}
  records.forEach(r => {
    statusCount[r.status] = (statusCount[r.status] || 0) + 1
  })

  const data = Object.entries(statusCount).map(([key, value]) => ({
    name: STATUS_LABELS[key] || key,
    value
  }))

  statusChart.setOption({
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      backgroundColor: 'rgba(26, 35, 50, 0.9)',
      borderColor: 'rgba(255, 255, 255, 0.1)',
      textStyle: { color: '#fff' }
    },
    series: [{
      type: 'pie',
      radius: '65%',
      center: ['50%', '50%'],
      itemStyle: {
        borderRadius: 8,
        borderColor: '#1A2332',
        borderWidth: 2
      },
      label: {
        color: 'rgba(255, 255, 255, 0.7)'
      },
      data,
      color: ['#F4A261', '#40916C', '#52B788', '#6c757d']
    }]
  })
}

function resizeCharts() {
  trendChart?.resize()
  diseaseChart?.resize()
  severityChart?.resize()
  statusChart?.resize()
}

async function fetchTrendData() {
  await treeStore.fetchTrendData(parseInt(timeRange.value))
  await nextTick()
  initTrendChart()
}

watch(() => treeStore.trendData, () => {
  initTrendChart()
})

watch(() => treeStore.statsOverview, () => {
  initDiseaseChart()
  initSeverityChart()
  initStatusChart()
})

onMounted(async () => {
  await Promise.all([
    treeStore.fetchStatsOverview(),
    treeStore.fetchAllTreeRecords(),
    treeStore.fetchTrendData(parseInt(timeRange.value))
  ])

  await nextTick()

  initTrendChart()
  initDiseaseChart()
  initSeverityChart()
  initStatusChart()

  window.addEventListener('resize', resizeCharts)
})

onUnmounted(() => {
  window.removeEventListener('resize', resizeCharts)
  trendChart?.dispose()
  diseaseChart?.dispose()
  severityChart?.dispose()
  statusChart?.dispose()
})
</script>

<style lang="scss" scoped>
.statistics {
  padding: 24px;
  height: calc(100vh - 60px);
  overflow-y: auto;
}

.stats-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;

  h2 {
    font-size: 22px;
    font-weight: 600;
    color: var(--text-primary);
  }
}

.stats-content {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.overview-cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}

.stat-card {
  border-radius: 12px;
  display: flex;
  align-items: center;
  gap: 16px;

  .card-icon {
    width: 56px;
    height: 56px;
    border-radius: 12px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  &.total .card-icon {
    background: rgba(82, 183, 136, 0.2);
    color: #52B788;
  }

  &.today .card-icon {
    background: rgba(231, 111, 81, 0.2);
    color: #E76F51;
  }

  &.pending .card-icon {
    background: rgba(244, 162, 97, 0.2);
    color: #F4A261;
  }

  &.treated .card-icon {
    background: rgba(64, 145, 108, 0.2);
    color: #40916C;
  }

  .card-info {
    .card-value {
      font-size: 28px;
      font-weight: 600;
      color: var(--text-primary);
    }

    .card-label {
      font-size: 13px;
      color: var(--text-muted);
    }
  }
}

.charts-row {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 24px;
}

.chart-card {
  border-radius: 12px;
}

.chart-header {
  font-weight: 600;
  color: var(--text-primary);
}

.chart-container {
  width: 100%;
  height: 300px;
}
</style>
