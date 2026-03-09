<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { todoApi, type TodoPlan } from '@/api/todo'

const loading = ref(false)
const todos = ref<TodoPlan[]>([])

const fetchTodos = async () => {
  loading.value = true
  try {
    todos.value = await todoApi.getList()
  } catch (error) {
    console.error('Failed to fetch todos:', error)
  } finally {
    loading.value = false
  }
}

const handleStatusChange = async (todo: TodoPlan) => {
  try {
    await todoApi.update(todo.id, todo)
  } catch (error) {
    console.error('Failed to update todo:', error)
  }
}

onMounted(() => {
  fetchTodos()
})
</script>

<template>
  <div class="todo-page">
    <div class="card">
      <div class="card-header">
        <h3 class="card-title">任务列表</h3>
        <el-button type="primary" :icon="Plus">新建任务</el-button>
      </div>

      <el-table v-loading="loading" :data="todos" style="width: 100%">
        <el-table-column prop="title" label="标题" />
        <el-table-column prop="status" label="状态" width="120">
          <template #default="{ row }">
            <el-select v-model="row.status" size="small" @change="handleStatusChange(row)">
              <el-option label="待办" value="todo" />
              <el-option label="进行中" value="doing" />
              <el-option label="已完成" value="done" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column prop="priority" label="优先级" width="100">
          <template #default="{ row }">
            <el-rate v-model="row.priority" disabled />
          </template>
        </el-table-column>
        <el-table-column prop="start_date" label="开始日期" width="120" />
        <el-table-column prop="due_at" label="截止时间" width="180" />
        <el-table-column label="操作" width="150">
          <template #default="{ row }">
            <el-button link type="primary" size="small">编辑</el-button>
            <el-button link type="danger" size="small">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<style scoped>
.todo-page {
  max-width: 1200px;
  margin: 0 auto;
}
</style>
