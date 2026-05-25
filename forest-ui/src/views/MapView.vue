<template>
  <div class="map-view">
    <div id="map-container" ref="mapContainer"></div>

    <div class="map-overlay">
      <div class="stats-bar">
        <div class="stat-item">
          <div class="stat-value">{{ statsOverview?.total_trees || 0 }}</div>
          <div class="stat-label">病树总数</div>
        </div>
        <div class="stat-item">
          <div class="stat-value highlight">{{ statsOverview?.today_new || 0 }}</div>
          <div class="stat-label">今日新增</div>
        </div>
        <div class="stat-item">
          <div class="stat-value">{{ validMarkersCount }}</div>
          <div class="stat-label">地图标记</div>
        </div>
      </div>

      <div class="filter-bar">
        <el-select
          v-model="filterDiseaseType"
          placeholder="病害类型"
          clearable
          @change="handleFilterChange"
        >
          <el-option label="松材线虫病" value="pine_wood_nematode" />
          <el-option label="松树小蠹虫" value="pine_bark_beetle" />
          <el-option label="松树枯萎病" value="pine_wilt" />
          <el-option label="其他" value="other" />
        </el-select>
        <el-select
          v-model="filterStatus"
          placeholder="处理状态"
          clearable
          @change="handleFilterChange"
        >
          <el-option label="待处理" value="pending" />
          <el-option label="处理中" value="processing" />
          <el-option label="已处理" value="treated" />
          <el-option label="已移除" value="removed" />
        </el-select>
        <el-button type="primary" @click="refreshMap">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
      </div>
    </div>

    <div class="side-panel">
      <div class="panel-header">
        <h3>最新告警</h3>
        <span class="panel-badge">{{ latestRecords.length }}</span>
      </div>
      <div class="panel-content">
        <div
          v-for="record in latestRecords"
          :key="record.id"
          class="alert-card"
          @click="focusOnRecord(record)"
        >
          <div class="alert-icon">
            <el-icon :size="20"><Warning /></el-icon>
          </div>
          <div class="alert-info">
            <div class="alert-title">{{ getDiseaseLabel(record.disease_type) }}</div>
            <div class="alert-meta">
              <span>{{ record.drone_id }}</span>
              <span>{{ formatTime(record.created_at) }}</span>
            </div>
            <div class="alert-coords">
              {{ formatCoordinate(record.latitude, 'lat') }}, 
              {{ formatCoordinate(record.longitude, 'lng') }}
            </div>
          </div>
          <el-tag :type="getStatusTagType(record.status)" size="small">
            {{ getStatusLabel(record.status) }}
          </el-tag>
        </div>
        <el-empty v-if="latestRecords.length === 0" description="暂无告警数据" />
      </div>
    </div>

    <el-dialog
      v-model="dispatchDialogVisible"
      title="一键派单给护林员"
      width="500px"
      @close="handleDialogClose"
    >
      <div v-if="selectedRecord" class="dispatch-dialog-content">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="病害类型">
            {{ getDiseaseLabel(selectedRecord.disease_type) }}
          </el-descriptions-item>
          <el-descriptions-item label="严重程度">
            {{ getSeverityLabel(selectedRecord.severity) }}
          </el-descriptions-item>
          <el-descriptions-item label="坐标">
            {{ formatCoordinate(selectedRecord.latitude, 'lat') }}, 
            {{ formatCoordinate(selectedRecord.longitude, 'lng') }}
          </el-descriptions-item>
          <el-descriptions-item label="状态">
            {{ getStatusLabel(selectedRecord.status) }}
          </el-descriptions-item>
        </el-descriptions>

        <div class="ranger-selection">
          <div class="selection-header">
            <span>选择护林员</span>
            <el-button
              size="small"
              type="primary"
              text
              @click="loadRangers"
              :loading="loadingRangers"
            >
              <el-icon><Refresh /></el-icon>
              刷新列表
            </el-button>
          </div>

          <div class="ranger-list">
            <div
              v-for="ranger in rangers"
              :key="ranger.id"
              class="ranger-item"
              :class="{ active: selectedRangerId === ranger.id }"
              @click="selectRanger(ranger)"
            >
              <div class="ranger-info">
                <div class="ranger-name">{{ ranger.name }}</div>
                <div class="ranger-meta">
                  <span>{{ ranger.area }}</span>
                  <span v-if="ranger.distance !== undefined">
                    距离: {{ formatDistance(ranger.distance) }}
                  </span>
                </div>
              </div>
              <div class="ranger-phone">{{ ranger.phone }}</div>
            </div>
            <el-empty
              v-if="rangers.length === 0 && !loadingRangers"
              description="暂无可用护林员"
            />
          </div>
        </div>

        <el-form class="dispatch-form">
          <el-form-item label="备注信息">
            <el-input
              v-model="dispatchMessage"
              type="textarea"
              :rows="2"
              placeholder="可选：添加派单备注信息"
            />
          </el-form-item>
        </el-form>
      </div>

      <template #footer>
        <el-button @click="dispatchDialogVisible = false">取消</el-button>
        <el-button
          type="primary"
          :loading="dispatching"
          :disabled="!canDispatch"
          @click="confirmDispatch"
        >
          <el-icon><Promotion /></el-icon>
          确认派单
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, computed, watch, nextTick } from 'vue'
import L from 'leaflet'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Promotion } from '@element-plus/icons-vue'
import { useTreeStore } from '@/stores/tree'
import { dispatchApi } from '@/api'
import { DISEASE_TYPE_LABELS, STATUS_LABELS } from '@/types'

const treeStore = useTreeStore()
const mapContainer = ref(null)
let map = null
let tileLayer = null
const markers = []
const validMarkersCount = ref(0)
const filterDiseaseType = ref('')
const filterStatus = ref('')

const dispatchDialogVisible = ref(false)
const selectedRecord = ref(null)
const rangers = ref([])
const selectedRangerId = ref('')
const dispatchMessage = ref('')
const loadingRangers = ref(false)
const dispatching = ref(false)

const statsOverview = computed(() => treeStore.statsOverview)

const canDispatch = computed(() => {
  return selectedRecord.value && selectedRecord.value.status === 'pending'
})

function parseCoordinate(value) {
  if (value === null || value === undefined || value === '') {
    return null
  }
  const num = typeof value === 'number' ? value : parseFloat(value)
  if (isNaN(num) || !isFinite(num)) {
    return null
  }
  return num
}

function isValidCoordinate(lat, lng) {
  const latitude = parseCoordinate(lat)
  const longitude = parseCoordinate(lng)
  if (latitude === null || longitude === null) {
    return false
  }
  return latitude >= -90 && latitude <= 90 && longitude >= -180 && longitude <= 180
}

function formatCoordinate(value, type) {
  const num = parseCoordinate(value)
  if (num === null) return '未知'
  const suffix = type === 'lat' ? (num >= 0 ? '°N' : '°S') : (num >= 0 ? '°E' : '°W')
  return `${Math.abs(num).toFixed(4)}${suffix}`
}

function formatDistance(distance) {
  if (distance < 1000) {
    return `${distance.toFixed(0)}米`
  }
  return `${(distance / 1000).toFixed(2)}公里`
}

const latestRecords = computed(() => {
  let records = treeStore.allTreeRecords.filter(r => 
    isValidCoordinate(r.latitude, r.longitude)
  )
  if (filterDiseaseType.value) {
    records = records.filter(r => r.disease_type === filterDiseaseType.value)
  }
  if (filterStatus.value) {
    records = records.filter(r => r.status === filterStatus.value)
  }
  return records.slice(0, 10)
})

function initMap() {
  if (!mapContainer.value) {
    console.error('Map container not found')
    return
  }

  try {
    map = L.map(mapContainer.value, {
      center: [35.0, 105.0],
      zoom: 5,
      minZoom: 3,
      maxZoom: 19,
      zoomControl: true,
      attributionControl: true,
      worldCopyJump: true
    })

    tileLayer = L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      maxZoom: 19,
      attribution: '© OpenStreetMap contributors'
    }).addTo(map)

    map.on('error', (e) => {
      console.error('Map error:', e)
    })

    setTimeout(() => {
      if (map) {
        map.invalidateSize()
      }
    }, 100)

  } catch (error) {
    console.error('Failed to initialize map:', error)
  }
}

function createTreeIcon(severity) {
  const sev = severity || 1
  const size = 20 + sev * 4
  const color = sev >= 4 ? '#D62828' : sev >= 3 ? '#E76F51' : '#F4A261'

  return L.divIcon({
    className: 'tree-marker',
    html: `<div style="width:${size}px;height:${size}px;background:${color};border-radius:50%;border:2px solid white;box-shadow:0 0 10px ${color};"></div>`,
    iconSize: [size, size],
    iconAnchor: [size / 2, size / 2]
  })
}

function clearMarkers() {
  markers.forEach(m => {
    try {
      m.remove()
    } catch (e) {
      console.error('Error removing marker:', e)
    }
  })
  markers.length = 0
}

function getPopupHTML(record) {
  const isPending = record.status === 'pending'
  const dispatchBtn = isPending
    ? `<button class="dispatch-btn" data-id="${record.id}">
        <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
          <path d="M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5"/>
        </svg>
        一键派单给护林员
      </button>`
    : `<div class="dispatch-status">该任务已在处理中</div>`

  return `
    <div class="tree-popup">
      <h4>${getDiseaseLabel(record.disease_type)}</h4>
      <p>严重程度: ${getSeverityLabel(record.severity)}</p>
      <p>状态: ${getStatusLabel(record.status)}</p>
      <p>无人机: ${record.drone_id || '未知'}</p>
      <p>坐标: ${parseCoordinate(record.latitude).toFixed(6)}, ${parseCoordinate(record.longitude).toFixed(6)}</p>
      <p>时间: ${formatTime(record.created_at)}</p>
      ${dispatchBtn}
    </div>
  `
}

function updateMarkers() {
  if (!map) {
    console.warn('Map not initialized, skipping marker update')
    return
  }

  clearMarkers()

  const records = treeStore.allTreeRecords
  let validCount = 0

  records.forEach(record => {
    if (filterDiseaseType.value && record.disease_type !== filterDiseaseType.value) return
    if (filterStatus.value && record.status !== filterStatus.value) return

    const lat = parseCoordinate(record.latitude)
    const lng = parseCoordinate(record.longitude)

    if (!isValidCoordinate(lat, lng)) {
      console.warn('Invalid coordinates for record:', record.id, lat, lng)
      return
    }

    try {
      const marker = L.marker([lat, lng], {
        icon: createTreeIcon(record.severity)
      }).addTo(map)

      marker.bindPopup(getPopupHTML(record))

      marker.on('popupopen', () => {
        const popupEl = marker.getPopup()?.getElement()
        if (popupEl) {
          const btn = popupEl.querySelector('.dispatch-btn')
          if (btn) {
            btn.addEventListener('click', () => {
              openDispatchDialog(record)
            })
          }
        }
      })

      markers.push(marker)
      validCount++
    } catch (error) {
      console.error('Error adding marker:', error, record)
    }
  })

  validMarkersCount.value = validCount

  if (validCount > 0 && markers.length > 0) {
    try {
      const group = L.featureGroup(markers)
      map.fitBounds(group.getBounds().pad(0.2), {
        animate: true,
        duration: 0.5
      })
    } catch (e) {
      console.error('Error fitting bounds:', e)
    }
  }

  setTimeout(() => {
    if (map) {
      map.invalidateSize()
    }
  }, 50)
}

function focusOnRecord(record) {
  if (!map) return

  const lat = parseCoordinate(record.latitude)
  const lng = parseCoordinate(record.longitude)

  if (!isValidCoordinate(lat, lng)) {
    console.warn('Cannot focus on invalid coordinates')
    return
  }

  map.setView([lat, lng], 15, {
    animate: true,
    duration: 1
  })

  const marker = markers.find(m => {
    const latlng = m.getLatLng()
    return latlng.lat === lat && latlng.lng === lng
  })

  if (marker) {
    marker.openPopup()
  }
}

function openDispatchDialog(record) {
  selectedRecord.value = record
  selectedRangerId.value = ''
  dispatchMessage.value = ''
  dispatchDialogVisible.value = true
  loadRangers()
}

function selectRanger(ranger) {
  selectedRangerId.value = ranger.id
}

async function loadRangers() {
  if (!selectedRecord.value) return

  loadingRangers.value = true
  try {
    const lat = parseCoordinate(selectedRecord.value.latitude)
    const lng = parseCoordinate(selectedRecord.value.longitude)

    const nearbyRangers = await dispatchApi.getRangersNearby(lat, lng)
    rangers.value = nearbyRangers || []

    if (rangers.value.length > 0) {
      selectedRangerId.value = rangers.value[0].id
    }
  } catch (error) {
    console.error('Failed to load rangers:', error)
    rangers.value = []
  } finally {
    loadingRangers.value = false
  }
}

async function confirmDispatch() {
  if (!selectedRecord.value) return

  try {
    await ElMessageBox.confirm(
      '确认派单给该护林员？派单后将发送短信通知护林员前往处理。',
      '确认派单',
      {
        confirmButtonText: '确认派单',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
  } catch {
    return
  }

  dispatching.value = true
  try {
    const result = await dispatchApi.dispatchToRanger({
      tree_id: selectedRecord.value.id,
      ranger_id: selectedRangerId.value || undefined,
      message: dispatchMessage.value || undefined
    })

    if (result.success) {
      ElMessage({
        message: result.message,
        type: 'success',
        duration: 3000
      })

      if (result.ranger_name && result.ranger_phone) {
        ElMessage({
          message: `已发送短信通知: ${result.ranger_name} (${result.ranger_phone})`,
          type: 'info',
          duration: 3000
        })
      }

      dispatchDialogVisible.value = false
      await refreshMap()
    } else {
      ElMessage.error(result.message || '派单失败')
    }
  } catch (error) {
    console.error('Dispatch failed:', error)
    ElMessage.error('派单失败，请重试')
  } finally {
    dispatching.value = false
  }
}

function handleDialogClose() {
  selectedRecord.value = null
  rangers.value = []
  selectedRangerId.value = ''
  dispatchMessage.value = ''
}

function getDiseaseLabel(type) {
  return DISEASE_TYPE_LABELS[type] || type || '未知'
}

function getStatusLabel(status) {
  return STATUS_LABELS[status] || status || '未知'
}

function getSeverityLabel(severity) {
  const labels = { 1: '轻微', 2: '轻度', 3: '中度', 4: '重度', 5: '严重' }
  return labels[severity] || severity || '未知'
}

function getStatusTagType(status) {
  const types = {
    pending: 'warning',
    processing: 'primary',
    treated: 'success',
    removed: 'info'
  }
  return types[status] || ''
}

function formatTime(timeStr) {
  if (!timeStr) return '未知时间'
  try {
    const date = new Date(timeStr)
    if (isNaN(date.getTime())) return '未知时间'
    return date.toLocaleString('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    })
  } catch (e) {
    return '未知时间'
  }
}

function handleFilterChange() {
  treeStore.setFilters({
    diseaseType: filterDiseaseType.value,
    status: filterStatus.value
  })
  updateMarkers()
}

async function refreshMap() {
  try {
    await Promise.all([
      treeStore.fetchAllTreeRecords(),
      treeStore.fetchStatsOverview()
    ])
    await nextTick()
    updateMarkers()
  } catch (error) {
    console.error('Failed to refresh map:', error)
  }
}

watch(() => treeStore.allTreeRecords, () => {
  updateMarkers()
}, { deep: true })

onMounted(async () => {
  await nextTick()
  initMap()
  await refreshMap()

  window.addEventListener('resize', handleResize)
})

function handleResize() {
  if (map) {
    setTimeout(() => {
      map.invalidateSize()
    }, 100)
  }
}

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  clearMarkers()
  if (map) {
    map.remove()
    map = null
  }
  if (tileLayer) {
    tileLayer = null
  }
})
</script>

<style lang="scss" scoped>
.map-view {
  position: relative;
  width: 100%;
  height: calc(100vh - 60px);
  overflow: hidden;
}

#map-container {
  width: 100%;
  height: 100%;
  background: #1a2332;
}

.map-overlay {
  position: absolute;
  top: 20px;
  left: 20px;
  z-index: 500;
  display: flex;
  flex-direction: column;
  gap: 12px;
  pointer-events: none;
}

.map-overlay > * {
  pointer-events: auto;
}

.stats-bar {
  display: flex;
  gap: 16px;
  padding: 16px 24px;
  background: rgba(26, 35, 50, 0.95);
  backdrop-filter: blur(10px);
  border-radius: 12px;
  border: 1px solid var(--border-color);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
}

.stat-item {
  text-align: center;

  .stat-value {
    font-size: 24px;
    font-weight: 600;
    color: var(--text-primary);

    &.highlight {
      color: var(--accent-color);
    }
  }

  .stat-label {
    font-size: 12px;
    color: var(--text-muted);
    margin-top: 4px;
  }
}

.filter-bar {
  display: flex;
  gap: 12px;
  padding: 12px 16px;
  background: rgba(26, 35, 50, 0.95);
  backdrop-filter: blur(10px);
  border-radius: 12px;
  border: 1px solid var(--border-color);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);

  .el-select {
    width: 140px;
  }
}

.side-panel {
  position: absolute;
  top: 20px;
  right: 20px;
  width: 320px;
  max-height: calc(100vh - 100px);
  background: rgba(26, 35, 50, 0.95);
  backdrop-filter: blur(10px);
  border-radius: 12px;
  border: 1px solid var(--border-color);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
  z-index: 500;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border-color);

  h3 {
    font-size: 16px;
    font-weight: 600;
    color: var(--text-primary);
  }

  .panel-badge {
    background: var(--accent-color);
    color: white;
    padding: 2px 10px;
    border-radius: 10px;
    font-size: 12px;
    font-weight: 500;
  }
}

.panel-content {
  flex: 1;
  overflow-y: auto;
  padding: 12px;
}

.alert-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  margin-bottom: 12px;
  background: rgba(255, 255, 255, 0.03);
  border-radius: 8px;
  border: 1px solid var(--border-color);
  cursor: pointer;
  transition: all 0.2s ease;

  &:last-child {
    margin-bottom: 0;
  }

  &:hover {
    background: rgba(255, 255, 255, 0.06);
    border-color: var(--primary-color);
    transform: translateX(-2px);
  }

  .alert-icon {
    color: var(--accent-color);
    flex-shrink: 0;
  }

  .alert-info {
    flex: 1;
    min-width: 0;

    .alert-title {
      font-size: 14px;
      font-weight: 500;
      color: var(--text-primary);
      margin-bottom: 4px;
    }

    .alert-meta {
      display: flex;
      gap: 12px;
      font-size: 12px;
      color: var(--text-muted);
      margin-bottom: 2px;
    }

    .alert-coords {
      font-size: 11px;
      color: var(--text-muted);
    }
  }
}

.dispatch-dialog-content {
  :deep(.el-descriptions__label) {
    width: 100px;
  }
}

.ranger-selection {
  margin-top: 20px;

  .selection-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
    font-weight: 500;
  }

  .ranger-list {
    max-height: 250px;
    overflow-y: auto;
    border: 1px solid var(--border-color);
    border-radius: 8px;
  }

  .ranger-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    cursor: pointer;
    transition: all 0.2s;

    &:last-child {
      border-bottom: none;
    }

    &:hover {
      background: rgba(255, 255, 255, 0.03);
    }

    &.active {
      background: rgba(64, 158, 255, 0.1);
      border-left: 3px solid var(--primary-color);
    }

    .ranger-info {
      .ranger-name {
        font-weight: 500;
        margin-bottom: 4px;
      }

      .ranger-meta {
        display: flex;
        gap: 12px;
        font-size: 12px;
        color: var(--text-muted);
      }
    }

    .ranger-phone {
      color: var(--text-muted);
      font-size: 13px;
    }
  }
}

.dispatch-form {
  margin-top: 20px;
}

:deep(.tree-popup) {
  h4 {
    margin: 0 0 8px 0;
    font-size: 14px;
    font-weight: 600;
    color: #1a2332;
  }

  p {
    margin: 4px 0;
    font-size: 12px;
    color: #666;
  }

  .dispatch-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    width: 100%;
    margin-top: 12px;
    padding: 10px 16px;
    background: linear-gradient(135deg, #409eff 0%, #337ecc 100%);
    color: white;
    border: none;
    border-radius: 6px;
    font-size: 13px;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.2s;

    &:hover {
      background: linear-gradient(135deg, #66b1ff 0%, #409eff 100%);
      transform: translateY(-1px);
      box-shadow: 0 4px 12px rgba(64, 158, 255, 0.4);
    }

    &:active {
      transform: translateY(0);
    }
  }

  .dispatch-status {
    margin-top: 12px;
    padding: 10px;
    background: #ecf5ff;
    color: #409eff;
    border-radius: 6px;
    text-align: center;
    font-size: 13px;
  }
}

:deep(.tree-marker) {
  background: transparent !important;
  border: none !important;
}

:deep(.leaflet-popup-content-wrapper) {
  border-radius: 8px;
}

:deep(.leaflet-container) {
  background: #1a2332;
}
</style>
