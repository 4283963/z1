<template>
  <div id="app-container">
    <AppHeader />
    <main class="main-content">
      <router-view />
    </main>
    <WebSocketService />
  </div>
</template>

<script setup>
import AppHeader from '@/components/AppHeader.vue'
import WebSocketService from '@/components/WebSocketService.vue'
</script>

<style lang="scss">
#app-container {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.main-content {
  flex: 1;
  overflow: hidden;
}
</style>
