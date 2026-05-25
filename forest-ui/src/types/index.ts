export interface TreeRecord {
  id: string
  image_url: string
  latitude: number
  longitude: number
  disease_type: DiseaseType
  severity: number
  status: TreeStatus
  drone_id: string
  ranger_id?: string
  dispatched_at?: string
  created_at: string
}

export type DiseaseType = 'pine_wood_nematode' | 'pine_bark_beetle' | 'pine_wilt' | 'other'

export type TreeStatus = 'pending' | 'processing' | 'treated' | 'removed'

export interface Ranger {
  id: string
  name: string
  phone: string
  area: string
  status: string
  distance?: number
}

export interface DispatchRequest {
  tree_id: string
  ranger_id?: string
  message?: string
}

export interface DispatchResponse {
  success: boolean
  message: string
  order_id?: string
  ranger_name?: string
  ranger_phone?: string
}

export interface PaginatedResponse<T> {
  data: T[]
  total: number
  page: number
  page_size: number
}

export interface WebSocketMessage {
  type: 'new_tree' | 'update_tree' | 'delete_tree'
  data: TreeRecord
  timestamp: string
}

export interface StatsOverview {
  total_trees: number
  today_new: number
  by_severity: Record<number, number>
  by_disease: Record<string, number>
}

export interface TrendPoint {
  date: string
  count: number
}

export const DISEASE_TYPE_LABELS: Record<DiseaseType, string> = {
  pine_wood_nematode: '松材线虫病',
  pine_bark_beetle: '松树小蠹虫',
  pine_wilt: '松树枯萎病',
  other: '其他'
}

export const STATUS_LABELS: Record<TreeStatus, string> = {
  pending: '待处理',
  processing: '处理中',
  treated: '已处理',
  removed: '已移除'
}

export const SEVERITY_LABELS: Record<number, string> = {
  1: '轻微',
  2: '轻度',
  3: '中度',
  4: '重度',
  5: '严重'
}
