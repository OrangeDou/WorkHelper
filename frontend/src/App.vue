<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'

const route = useRoute()
const appStore = useAppStore()

const menuItems = [
  { path: '/', name: 'Dashboard', icon: 'Odometer', label: '工作台' },
  { path: '/todo', name: 'Todo', icon: 'List', label: 'TODO' },
  { path: '/meetings', name: 'Meetings', icon: 'Calendar', label: '会议' },
  { path: '/bookmarks', name: 'Bookmarks', icon: 'Collection', label: '书签' },
  { path: '/settings', name: 'Settings', icon: 'Setting', label: '设置' },
]

const isActive = (path: string) => {
  return route.path === path
}
</script>

<template>
  <div class="app-container">
    <!-- 侧边栏 -->
    <aside class="sidebar" :class="{ collapsed: appStore.isSidebarCollapsed }">
      <div class="sidebar-header">
        <h2 v-if="!appStore.isSidebarCollapsed">Workhelper</h2>
        <el-icon v-else size="24"><Odometer /></el-icon>
      </div>
      <nav class="sidebar-nav">
        <router-link
          v-for="item in menuItems"
          :key="item.path"
          :to="item.path"
          class="nav-item"
          :class="{ active: isActive(item.path) }"
        >
          <el-icon>
            <component :is="item.icon" />
          </el-icon>
          <span v-if="!appStore.isSidebarCollapsed">{{ item.label }}</span>
        </router-link>
      </nav>
      <div class="sidebar-footer">
        <el-button
          :icon="appStore.isSidebarCollapsed ? 'Expand' : 'Fold'"
          circle
          size="small"
          @click="appStore.toggleSidebar"
        />
      </div>
    </aside>

    <!-- 主内容区 -->
    <main class="main-content">
      <div class="content-header">
        <h1>{{ menuItems.find(m => m.path === route.path)?.label || 'Workhelper' }}</h1>
      </div>
      <div class="content-body">
        <router-view />
      </div>
    </main>
  </div>
</template>

<style scoped>
.app-container {
  display: flex;
  width: 100%;
  height: 100vh;
  overflow: hidden;
}

.sidebar-footer {
  padding: 16px;
  border-top: 1px solid var(--color-border);
  display: flex;
  justify-content: center;
}
</style>
