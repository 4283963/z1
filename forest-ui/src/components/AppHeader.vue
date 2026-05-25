<template>
  <header class="app-header">
    <div class="header-left">
      <div class="logo">
        <el-icon :size="28"><Tree /></el-icon>
        <span class="logo-text">林业松树病害监控系统</span>
      </div>
    </div>
    <nav class="header-nav">
      <router-link to="/" class="nav-item">
        <el-icon><Location /></el-icon>
        <span>地图监控</span>
      </router-link>
      <router-link to="/trees" class="nav-item">
        <el-icon><List /></el-icon>
        <span>病树列表</span>
      </router-link>
      <router-link to="/stats" class="nav-item">
        <el-icon><DataAnalysis /></el-icon>
        <span>数据统计</span>
      </router-link>
    </nav>
    <div class="header-right">
      <div class="ws-status" :class="{ connected: wsConnected }">
        <span class="status-dot"></span>
        <span>{{ wsConnected ? '实时连接' : '连接断开' }}</span>
      </div>
      <div class="user-info">
        <el-icon :size="20"><User /></el-icon>
        <span>管理员</span>
      </div>
    </div>
  </header>
</template>

<script setup>
import { computed } from 'vue'
import { useTreeStore } from '@/stores/tree'

const treeStore = useTreeStore()
const wsConnected = computed(() => treeStore.wsConnected)
</script>

<style lang="scss" scoped>
.app-header {
  height: 60px;
  background: rgba(26, 35, 50, 0.95);
  backdrop-filter: blur(10px);
  border-bottom: 1px solid var(--border-color);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  position: relative;
  z-index: 1000;
}

.header-left {
  display: flex;
  align-items: center;
}

.logo {
  display: flex;
  align-items: center;
  gap: 12px;
  color: var(--success-color);

  .logo-text {
    font-size: 18px;
    font-weight: 600;
    color: var(--text-primary);
    letter-spacing: 1px;
  }
}

.header-nav {
  display: flex;
  gap: 8px;

  .nav-item {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 8px 16px;
    border-radius: var(--border-radius);
    color: var(--text-secondary);
    text-decoration: none;
    transition: all 0.2s ease;
    font-size: 14px;

    &:hover {
      color: var(--text-primary);
      background: rgba(255, 255, 255, 0.05);
    }

    &.router-link-active {
      color: var(--success-color);
      background: rgba(82, 183, 136, 0.1);
    }
  }
}

.header-right {
  display: flex;
  align-items: center;
  gap: 24px;
}

.ws-status {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--text-muted);

  .status-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--danger-color);
    transition: all 0.3s ease;
  }

  &.connected {
    color: var(--success-color);

    .status-dot {
      background: var(--success-color);
      box-shadow: 0 0 8px var(--success-color);
    }
  }
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: var(--text-secondary);
}
</style>
