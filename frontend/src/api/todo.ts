import request from './request'

export interface TodoPlan {
  id: number
  plan_type: string
  title: string
  description?: string
  status: string
  priority: number
  due_at?: string
  tags?: string[]
  start_date: string
  end_date?: string
  created_at: string
  updated_at: string
}

export interface TodoCheckin {
  id: number
  plan_id: number
  checkin_date: string
  completion_rate: number
  summary?: string
  created_at: string
}

export interface TodoSummary {
  total: number
  done: number
  in_progress: number
  todo: number
  done_rate: number
}

export const todoApi = {
  // 获取 TODO 列表
  getList(params?: {
    plan_type?: string
    status?: string
    start_date?: string
    end_date?: string
  }) {
    return request.get<any, TodoPlan[]>('/todos', { params })
  },

  // 创建 TODO
  create(data: Partial<TodoPlan>) {
    return request.post<any, TodoPlan>('/todos', data)
  },

  // 获取单个 TODO
  getById(id: number) {
    return request.get<any, TodoPlan>(`/todos/${id}`)
  },

  // 更新 TODO
  update(id: number, data: Partial<TodoPlan>) {
    return request.put<any, TodoPlan>(`/todos/${id}`, data)
  },

  // 删除 TODO
  delete(id: number) {
    return request.delete(`/todos/${id}`)
  },

  // 打卡
  checkin(id: number, data: {
    checkin_date: string
    completion_rate: number
    summary?: string
  }) {
    return request.post<any, TodoCheckin>(`/todos/${id}/checkin`, data)
  },

  // 获取统计
  getSummary(period: 'day' | 'week' | 'month') {
    return request.get<any, TodoSummary>('/todos/summary', { params: { period } })
  },
}
