<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { todoApi } from '@/api/todo'

const loading = ref(false)
const summary = ref({
  total: 0,
  done: 0,
  in_progress: 0,
  todo: 0,
  done_rate: 0,
})

const fetchSummary = async () => {
  loading.value = true
  try {
    summary.value = await todoApi.getSummary('week')
  } catch (error) {
    console.error('Failed to fetch summary:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchSummary()
})
</script>

<template>
  <div class="dashboard">
    <div class="stats-grid">
      <div class="card">
        <div class="stat-card">
          <div class="stat-icon" style="background-color: #dbeafe; color: #1e40af;">
            <el-icon size="24"><List /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-label">本周任务</div>
            <div class="stat-value">{{ summary.total }}</div>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="stat-card">
          <div class="stat-icon" style="background-color: #dcfce7; color: #166534;">
            <el-icon size="24"><CircleCheck /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-label">已完成</div>
            <div class="stat-value">{{ summary.done }}</div>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="stat-card">
          <div class="stat-icon" style="background-color: #fef9c3; color: #854d0e;">
            <el-icon size="24"><Loading /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-label">进行中</div>
            <div class="stat-value">{{ summary.in_progress }}</div>
          </div>
        </div>
      </div>

      <div class="card">
        <div class="stat-card">
          <div class="stat-icon" style="background-color: #fee2e2; color: #991b1b;">
            <el-icon size="24"><CircleClose /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-label">待处理</div>
            <div class="stat-value">{{ summary.todo }}</div>
          </div>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-header">
        <h3 class="card-title">完成率</h3>
        <span class="stat-value">{{ summary.done_rate.toFixed(1) }}%</span>
      </div>
      <el-progress
        :percentage="summary.done_rate"
        :color="'#2383e2'"
        :stroke-width="20"
        :text-inside="true"
      />
    </div>

    <div class="card">
      <div class="card-header">
        <h3 class="card-title">快捷操作</h3>
      </div>
      <div class="quick-actions">
        <el-button type="primary" :icon="Plus">新建任务</el-button>
        <el-button :icon="Calendar">新建会议</el-button>
        <el-button :icon="Collection">添加书签</el-button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.dashboard {
  max-width: 1200px;
  margin: 0 auto;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 16px;
  margin-bottom: 24px;
}

.stat-card {
  display: flex;
  align-items: center;
  gap: 16px;
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.stat-content {
  flex: 1;
}

.stat-label {
  font-size: 14px;
  color: var(--color-text-secondary);
  margin-bottom: 4px;
}

.stat-value {
  font-size: 24px;
  font-weight: 600;
  color: var(--color-text);
}

.quick-actions {
  display: flex;
  gap: 12px;
}
</style>
