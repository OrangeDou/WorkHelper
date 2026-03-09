<script setup lang="ts">
import { ref } from 'vue'

const bookmarks = ref([])
const categories = ref([
  { id: 1, name: '常用工具', color: '#4F46E5' },
  { id: 2, name: '开发文档', color: '#10B981' },
  { id: 3, name: '团队协作', color: '#F59E0B' },
])
</script>

<template>
  <div class="bookmark-page">
    <div class="card">
      <div class="card-header">
        <h3 class="card-title">书签分类</h3>
        <el-button type="primary" :icon="Plus">新建分类</el-button>
      </div>

      <div class="category-grid">
        <div
          v-for="category in categories"
          :key="category.id"
          class="category-card"
          :style="{ borderColor: category.color }"
        >
          <div class="category-icon" :style="{ backgroundColor: category.color }">
            <el-icon><Folder /></el-icon>
          </div>
          <div class="category-name">{{ category.name }}</div>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-header">
        <h3 class="card-title">书签列表</h3>
        <el-button type="primary" :icon="Plus">添加书签</el-button>
      </div>

      <el-empty description="暂无书签" />
    </div>
  </div>
</template>

<style scoped>
.bookmark-page {
  max-width: 1200px;
  margin: 0 auto;
}

.category-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
}

.category-card {
  border: 2px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.category-card:hover {
  box-shadow: var(--shadow-md);
  transform: translateY(-2px);
}

.category-icon {
  width: 48px;
  height: 48px;
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 24px;
}

.category-name {
  font-size: 16px;
  font-weight: 500;
  color: var(--color-text);
}
</style>
