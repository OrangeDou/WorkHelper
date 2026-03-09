<script setup lang="ts">
import { ref } from 'vue'

const meetings = ref([])
</script>

<template>
  <div class="meeting-page">
    <div class="card">
      <div class="card-header">
        <h3 class="card-title">会议列表</h3>
        <el-button type="primary" :icon="Plus">新建会议</el-button>
      </div>

      <el-empty description="暂无会议记录" />
    </div>
  </div>
</template>

<style scoped>
.meeting-page {
  max-width: 1200px;
  margin: 0 auto;
}
</style>
