<template>
  <div class="tree-list">
    <div class="list-header">
      <div class="header-left">
        <h2>病树列表</h2>
        <span class="total-count">共 {{ treeStore.pagination.total }} 条记录</span>
      </div>
      <div class="header-right">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索坐标或病害类型"
          clearable
          style="width: 240px"
          @keyup.enter="handleSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-select
          v-model="filterDiseaseType"
          placeholder="病害类型"
          clearable
          style="width: 140px"
          @change="fetchData"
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
          style="width: 120px"
          @change="fetchData"
        >
          <el-option label="待处理" value="pending" />
          <el-option label="处理中" value="processing" />
          <el-option label="已处理" value="treated" />
          <el-option label="已移除" value="removed" />
        </el-select>
      </div>
    </div>

    <div class="list-content">
      <el-table
        :data="treeStore.treeRecords"
        v-loading="treeStore.loading"
        stripe
        style="width: 100%"
        @row-click="goToDetail"
      >
        <el-table-column label="照片" width="80" align="center">
          <template #default="{ row }">
            <el-image
              :src="getImageUrl(row.image_url)"
              :preview-src-list="[getImageUrl(row.image_url)]"
              fit="cover"
              style="width: 50px; height: 50px; border-radius: 4px"
            />
          </template>
        </el-table-column>
        <el-table-column label="病害类型" width="140">
          <template #default="{ row }">
            <span class="disease-type">{{ getDiseaseLabel(row.disease_type) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="严重程度" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getSeverityTagType(row.severity)" size="small">
              {{ getSeverityLabel(row.severity) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="getStatusTagType(row.status)" size="small">
              {{ getStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="latitude" label="纬度" width="120">
          <template #default="{ row }">
            {{ formatLatitude(row.latitude) }}
          </template>
        </el-table-column>
        <el-table-column prop="longitude" label="经度" width="120">
          <template #default="{ row }">
            {{ formatLongitude(row.longitude) }}
          </template>
        </el-table-column>
        <el-table-column prop="drone_id" label="无人机编号" width="120" />
        <el-table-column prop="created_at" label="上报时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click.stop="goToDetail(row)">
              查看
            </el-button>
            <el-button
              v-if="row.status === 'pending'"
              type="success"
              link
              size="small"
              @click.stop="quickDispatch(row)"
            >
              派单
            </el-button>
            <el-button type="warning" link size="small" @click.stop="openEditDialog(row)">
              编辑
            </el-button>
            <el-button type="danger" link size="small" @click.stop="handleDelete(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-wrapper">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="treeStore.pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="fetchData"
        />
      </div>
    </div>

    <el-dialog v-model="editDialogVisible" title="编辑病树信息" width="500px">
      <el-form :model="editForm" label-width="100px">
        <el-form-item label="病害类型">
          <el-select v-model="editForm.disease_type">
            <el-option label="松材线虫病" value="pine_wood_nematode" />
            <el-option label="松树小蠹虫" value="pine_bark_beetle" />
            <el-option label="松树枯萎病" value="pine_wilt" />
            <el-option label="其他" value="other" />
          </el-select>
        </el-form-item>
        <el-form-item label="严重程度">
          <el-select v-model="editForm.severity">
            <el-option label="轻微" :value="1" />
            <el-option label="轻度" :value="2" />
            <el-option label="中度" :value="3" />
            <el-option label="重度" :value="4" />
            <el-option label="严重" :value="5" />
          </el-select>
        </el-form-item>
        <el-form-item label="处理状态">
          <el-select v-model="editForm.status">
            <el-option label="待处理" value="pending" />
            <el-option label="处理中" value="processing" />
            <el-option label="已处理" value="treated" />
            <el-option label="已移除" value="removed" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleUpdate">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTreeStore } from '@/stores/tree'
import { ElMessage, ElMessageBox } from 'element-plus'
import { dispatchApi } from '@/api'
import { DISEASE_TYPE_LABELS, STATUS_LABELS } from '@/types'
import { formatLatitude, formatLongitude } from '@/utils/coordinates'

const router = useRouter()
const treeStore = useTreeStore()

const currentPage = ref(1)
const pageSize = ref(20)
const searchKeyword = ref('')
const filterDiseaseType = ref('')
const filterStatus = ref('')

const editDialogVisible = ref(false)
const editingId = ref('')
const editForm = ref({
  disease_type: '',
  severity: 1,
  status: ''
})

function getImageUrl(path) {
  if (!path) return ''
  return `/uploads/${path}`
}

function getDiseaseLabel(type) {
  return DISEASE_TYPE_LABELS[type] || type
}

function getStatusLabel(status) {
  return STATUS_LABELS[status] || status
}

function getSeverityLabel(severity) {
  const labels = { 1: '轻微', 2: '轻度', 3: '中度', 4: '重度', 5: '严重' }
  return labels[severity] || severity
}

function getSeverityTagType(severity) {
  const types = { 1: 'success', 2: '', 3: 'warning', 4: 'danger', 5: 'danger' }
  return types[severity] || ''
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
  if (!timeStr) return ''
  return new Date(timeStr).toLocaleString('zh-CN')
}

async function fetchData() {
  treeStore.setFilters({
    diseaseType: filterDiseaseType.value,
    status: filterStatus.value
  })
  await treeStore.fetchTreeRecords(currentPage.value)
}

function handleSizeChange(size) {
  pageSize.value = size
  currentPage.value = 1
  fetchData()
}

function handleSearch() {
  currentPage.value = 1
  fetchData()
}

function goToDetail(row) {
  router.push(`/trees/${row.id}`)
}

function openEditDialog(row) {
  editingId.value = row.id
  editForm.value = {
    disease_type: row.disease_type,
    severity: row.severity,
    status: row.status
  }
  editDialogVisible.value = true
}

async function handleUpdate() {
  try {
    await treeStore.updateTreeRecord(editingId.value, editForm.value)
    ElMessage.success('更新成功')
    editDialogVisible.value = false
    fetchData()
  } catch (error) {
    ElMessage.error('更新失败')
  }
}

async function handleDelete(row) {
  try {
    await ElMessageBox.confirm('确定要删除这条记录吗？', '删除确认', {
      type: 'warning'
    })
    await treeStore.deleteTreeRecord(row.id)
    ElMessage.success('删除成功')
    fetchData()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

async function quickDispatch(row) {
  try {
    await ElMessageBox.confirm(
      `确认派单处理该病树？\n病害类型: ${getDiseaseLabel(row.disease_type)}\n坐标: ${formatLatitude(row.latitude)}, ${formatLongitude(row.longitude)}`,
      '一键派单',
      {
        confirmButtonText: '确认派单',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    const result = await dispatchApi.dispatchToRanger({
      tree_id: row.id
    })

    if (result.success) {
      ElMessage.success(result.message)
      if (result.ranger_name) {
        ElMessage.info(`已通知护林员: ${result.ranger_name} (${result.ranger_phone})`)
      }
      fetchData()
    } else {
      ElMessage.error(result.message || '派单失败')
    }
  } catch (error) {
    if (error !== 'cancel') {
      console.error('派单失败:', error)
      ElMessage.error('派单失败，请重试')
    }
  }
}

onMounted(() => {
  fetchData()
})
</script>

<style lang="scss" scoped>
.tree-list {
  padding: 24px;
  height: calc(100vh - 60px);
  display: flex;
  flex-direction: column;
}

.list-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;

  .header-left {
    display: flex;
    align-items: baseline;
    gap: 16px;

    h2 {
      font-size: 22px;
      font-weight: 600;
      color: var(--text-primary);
    }

    .total-count {
      font-size: 14px;
      color: var(--text-muted);
    }
  }

  .header-right {
    display: flex;
    gap: 12px;
  }
}

.list-content {
  flex: 1;
  background: var(--bg-card);
  border-radius: 12px;
  border: 1px solid var(--border-color);
  padding: 20px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.disease-type {
  color: var(--text-primary);
}
</style>
