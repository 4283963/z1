<template>
  <div class="ws-service"></div>
</template>

<script setup>
import { onMounted, onUnmounted } from 'vue'
import { useTreeStore } from '@/stores/tree'
import { ElNotification } from 'element-plus'

const treeStore = useTreeStore()
let ws = null
let reconnectTimer = null
let reconnectAttempts = 0
const MAX_RECONNECT_ATTEMPTS = 10
const RECONNECT_DELAY = 3000

function connectWebSocket() {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = `${protocol}//${window.location.host}/api/v1/trees/realtime`

  try {
    ws = new WebSocket(wsUrl)

    ws.onopen = () => {
      console.log('WebSocket 连接成功')
      treeStore.setWsConnected(true)
      reconnectAttempts = 0
    }

    ws.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data)
        handleMessage(message)
      } catch (error) {
        console.error('解析WebSocket消息失败:', error)
      }
    }

    ws.onclose = () => {
      console.log('WebSocket 连接关闭')
      treeStore.setWsConnected(false)
      scheduleReconnect()
    }

    ws.onerror = (error) => {
      console.error('WebSocket 错误:', error)
    }
  } catch (error) {
    console.error('创建WebSocket连接失败:', error)
    scheduleReconnect()
  }
}

function handleMessage(message) {
  const { type, data } = message

  switch (type) {
    case 'new_tree':
      treeStore.addNewTree(data)
      ElNotification({
        title: '新病树告警',
        message: `检测到新的病树记录: ${data.disease_type || '未知病害'}`,
        type: 'warning',
        duration: 5000
      })
      break
    case 'update_tree':
      treeStore.updateTree(data)
      break
    case 'delete_tree':
      treeStore.removeTree(data.id)
      break
    case 'new_dispatch':
      ElNotification({
        title: '派单成功',
        message: `已派单给护林员: ${data.ranger || '未知'}`,
        type: 'success',
        duration: 3000
      })
      break
  }
}

function scheduleReconnect() {
  if (reconnectAttempts >= MAX_RECONNECT_ATTEMPTS) {
    console.error('达到最大重连次数，停止重连')
    return
  }

  reconnectAttempts++
  console.log(`尝试重连 (${reconnectAttempts}/${MAX_RECONNECT_ATTEMPTS})...`)

  reconnectTimer = setTimeout(() => {
    connectWebSocket()
  }, RECONNECT_DELAY)
}

onMounted(() => {
  connectWebSocket()
})

onUnmounted(() => {
  if (ws) {
    ws.close()
  }
  if (reconnectTimer) {
    clearTimeout(reconnectTimer)
  }
})
</script>

<style lang="scss" scoped>
.ws-service {
  display: none;
}
</style>
