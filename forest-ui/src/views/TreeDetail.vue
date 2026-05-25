<template>
  <div class="tree-detail">
    <div class="detail-header">
      <el-button @click="goBack">
        <el-icon><ArrowLeft /></el-icon>
        返回
      </el-button>
      <h2>病树详情</h2>
    </div>

    <div v-if="treeStore.currentRecord" class="detail-content">
      <div class="detail-left">
        <div class="image-container">
          <el-image
            :src="getImageUrl(treeStore.currentRecord.image_url)"
            :preview-src-list="[getImageUrl(treeStore.currentRecord.image_url)]"
            fit="contain"
            style="width: 100%; height: 100%"
          />
        </div>
        <div class="location-map">
          <div id="detail-map" ref="mapRef"></div>
        </div>
      </div>

      <div class="detail-right">
        <el-card class="info-card">
          <template #header>
            <div class="card-header">
              <el-icon><InfoFilled /></el-icon>
              <span>基本信息</span>
            </div>
          </template>
          <div class="info-grid">
            <div class="info-item">
              <span class="label">记录ID</span>
              <span class="value">{{ treeStore.currentRecord.id }}</span>
            </div>
            <div class="info-item">
              <span class="label">病害类型</span>
              <el-tag :type="getDiseaseTagType(treeStore.currentRecord.disease_type)">
                {{ getDiseaseLabel(treeStore.currentRecord.disease_type) }}
              </el-tag>
            </div>
            <div class="info-item">
              <span class="label">严重程度</span>
              <el-tag :type="getSeverityTagType(treeStore.currentRecord.severity)">
                {{ getSeverityLabel(treeStore.currentRecord.severity) }}
              </el-tag>
            </div>
            <div class="info-item">
              <span class="label">处理状态</span>
              <el-tag :type="getStatusTagType(treeStore.currentRecord.status)">
                {{ getStatusLabel(treeStore.currentRecord.status) }}
              </el-tag>
            </div>
            <div class="info-item">
              <span class="label">无人机编号</span>
              <span class="value">{{ treeStore.currentRecord.drone_id }}</span>
            </div>
            <div class="info-item">
              <span class="label">上报时间</span>
              <span class="value">{{ formatTime(treeStore.currentRecord.created_at) }}</span>
            </div>
          </div>
        </el-card>

        <el-card class="location-card">
          <template #header>
            <div class="card-header">
              <el-icon><Location /></el-icon>
              <span>位置信息</span>
            </div>
          </template>
          <div class="info-grid">
            <div class="info-item">
              <span class="label">纬度</span>
              <span class="value">{{ formatLatitude(treeStore.currentRecord.latitude) }}</span>
            </div>
            <div class="info-item">
              <span class="label">经度</span>
              <span class="value">{{ formatLongitude(treeStore.currentRecord.longitude) }}</span>
            </div>
            <div class="info-item full-width">
              <span class="label">坐标链接</span>
              <a
                v-if="hasValidCoordinates"
                :href="getMapLink()"
                target="_blank"
                class="map-link"
              >
                <el-icon><Link /></el-icon>
                在地图中打开
              </a>
              <span v-else class="value text-muted">坐标无效</span>
            </div>
          </div>
        </el-card>

        <el-card class="action-card">
          <template #header>
            <div class="card-header">
              <el-icon><Operation /></el-icon>
              <span>操作</span>
            </div>
          </template>
          <div class="action-buttons">
            <el-select v-model="newStatus" placeholder="更新状态" style="width: 160px">
              <el-option label="待处理" value="pending" />
              <el-option label="处理中" value="processing" />
              <el-option label="已处理" value="treated" />
              <el-option label="已移除" value="removed" />
            </el-select>
            <el-button type="primary" @click="handleUpdateStatus">
              更新状态
            </el-button>
            <el-button type="danger" @click="handleDelete">
              删除记录
            </el-button>
          </div>
        </el-card>
      </div>
    </div>

    <el-empty v-else description="加载中..." />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTreeStore } from '@/stores/tree'
import { ElMessage, ElMessageBox } from 'element-plus'
import L from 'leaflet'
import { DISEASE_TYPE_LABELS, STATUS_LABELS } from '@/types'
import { parseCoordinate, isValidCoordinate, formatLatitude, formatLongitude } from '@/utils/coordinates'

const route = useRoute()
const router = useRouter()
const treeStore = useTreeStore()

const mapRef = ref(null)
let map = null
let marker = null
const newStatus = ref('')

const hasValidCoordinates = computed(() => {
  if (!treeStore.currentRecord) return false
  return isValidCoordinate(
    treeStore.currentRecord.latitude, 
    treeStore.currentRecord.longitude
  )
})

function getImageUrl(path) {
  if (!path) return ''
  return `/uploads/${path}`
}

function getDiseaseLabel(type) {
  return DISEASE_TYPE_LABELS[type] || type
}

function getDiseaseTagType(type) {
  const types = {
    pine_wood_nematode: 'danger',
    pine_bark_beetle: 'warning',
    pine_wilt: 'warning',
    other: 'info'
  }
  return types[type] || ''
}

function getStatusLabel(status) {
  return STATUS_LABELS[status] || status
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

function getSeverityLabel(severity) {
  const labels = { 1: '轻微', 2: '轻度', 3: '中度', 4: '重度', 5: '严重' }
  return labels[severity] || severity
}

function getSeverityTagType(severity) {
  const types = { 1: 'success', 2: '', 3: 'warning', 4: 'danger', 5: 'danger' }
  return types[severity] || ''
}

function formatTime(timeStr) {
  if (!timeStr) return ''
  return new Date(timeStr).toLocaleString('zh-CN')
}

function getMapLink() {
  if (!treeStore.currentRecord) return '#'
  const lat = parseCoordinate(treeStore.currentRecord.latitude)
  const lng = parseCoordinate(treeStore.currentRecord.longitude)
  if (lat === null || lng === null) return '#'
  return `https://www.openstreetmap.org/?mlat=${lat}&mlon=${lng}#map=18/${lat}/${lng}`
}

function initMap() {
  if (!treeStore.currentRecord || !mapRef.value) return

  const lat = parseCoordinate(treeStore.currentRecord.latitude)
  const lng = parseCoordinate(treeStore.currentRecord.longitude)

  if (!isValidCoordinate(lat, lng)) {
    console.warn('Invalid coordinates for map')
    return
  }

  map = L.map(mapRef.value, {
    center: [lat, lng],
    zoom: 18,
    zoomControl: true,
    attributionControl: false
  })

  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
    maxZoom: 19
  }).addTo(map)

  const icon = L.divIcon({
    className: 'tree-marker',
    html: '<div style="width:24px;height:24px;background:#D62828;border-radius:50%;border:3px solid white;box-shadow:0 0 10px #D62828;"></div>',
    iconSize: [24, 24],
    iconAnchor: [12, 12]
  })

  marker = L.marker([lat, lng], { icon }).addTo(map)

  setTimeout(() => {
    if (map) {
      map.invalidateSize()
    }
  }, 100)
}

async function handleUpdateStatus() {
  if (!newStatus.value) {
    ElMessage.warning('请选择状态')
    return
  }

  try {
    await treeStore.updateTreeRecord(route.params.id, {
      status: newStatus.value
    })
    ElMessage.success('状态更新成功')
    newStatus.value = ''
  } catch (error) {
    ElMessage.error('更新失败')
  }
}

async function handleDelete() {
  try {
    await ElMessageBox.confirm('确定要删除这条记录吗？', '删除确认', {
      type: 'warning'
    })
    await treeStore.deleteTreeRecord(route.params.id)
    ElMessage.success('删除成功')
    router.push('/trees')
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

function goBack() {
  router.back()
}

watch(() => treeStore.currentRecord, () => {
  if (treeStore.currentRecord && map) {
    map.remove()
    initMap()
  }
})

onMounted(async () => {
  await treeStore.fetchTreeRecord(route.params.id)
  initMap()
})

onUnmounted(() => {
  if (map) {
    map.remove()
    map = null
  }
})
</script>

<style lang="scss" scoped>
.tree-detail {
  padding: 24px;
  height: calc(100vh - 60px);
  overflow-y: auto;
}

.detail-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 20px;

  h2 {
    font-size: 22px;
    font-weight: 600;
    color: var(--text-primary);
  }
}

.detail-content {
  display: flex;
  gap: 24px;
  align-items: flex-start;
}

.detail-left {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.image-container {
  width: 100%;
  height: 400px;
  background: var(--bg-card);
  border-radius: 12px;
  border: 1px solid var(--border-color);
  overflow: hidden;
}

.location-map {
  width: 100%;
  height: 300px;
  background: var(--bg-card);
  border-radius: 12px;
  border: 1px solid var(--border-color);
  overflow: hidden;

  #detail-map {
    width: 100%;
    height: 100%;
  }
}

.detail-right {
  width: 400px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.info-card, .location-card, .action-card {
  border-radius: 12px;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  color: var(--text-primary);
}

.info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;

  &.full-width {
    grid-column: 1 / -1;
  }

  .label {
    font-size: 12px;
    color: var(--text-muted);
  }

  .value {
    font-size: 14px;
    color: var(--text-primary);
    word-break: break-all;
  }
}

.map-link {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--primary-color);
  text-decoration: none;
  font-size: 14px;

  &:hover {
    text-decoration: underline;
  }
}

.action-buttons {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

:deep(.tree-marker) {
  background: transparent !important;
  border: none !important;
}
</style>
