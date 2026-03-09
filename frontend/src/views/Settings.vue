<script setup lang="ts">
import { ref } from 'vue'

const theme = ref('light')
const density = ref('comfortable')
</script>

<template>
  <div class="settings-page">
    <div class="card">
      <div class="card-header">
        <h3 class="card-title">界面设置</h3>
      </div>

      <el-form label-width="120px">
        <el-form-item label="主题">
          <el-radio-group v-model="theme">
            <el-radio value="light">浅色</el-radio>
            <el-radio value="dark">深色</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="布局密度">
          <el-radio-group v-model="density">
            <el-radio value="compact">紧凑</el-radio>
            <el-radio value="comfortable">舒适</el-radio>
            <el-radio value="spacious">宽松</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
    </div>

    <div class="card">
      <div class="card-header">
        <h3 class="card-title">关于</h3>
      </div>

      <div class="about-info">
        <p><strong>Workhelper</strong> - 个人工作效率工具</p>
        <p>版本：v1.0.0</p>
        <p>技术栈：Vue 3 + TypeScript + Vite + Element Plus</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings-page {
  max-width: 800px;
  margin: 0 auto;
}

.about-info {
  color: var(--color-text-secondary);
  line-height: 1.8;
}

.about-info strong {
  color: var(--color-text);
}
</style>
