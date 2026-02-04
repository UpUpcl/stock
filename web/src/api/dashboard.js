import api from './index'

export const dashboardApi = {
  // 获取看板总览
  getOverview() {
    return api.get('/dashboard/overview')
  },

  // 获取收益汇总
  getProfit() {
    return api.get('/dashboard/profit')
  },

  // 获取AI投资建议
  getAdvice() {
    return api.get('/dashboard/advice')
  },

  // AI对话
  chat(message, includeContext = false) {
    return api.post('/dashboard/chat', { message, include_context: includeContext })
  },

  // 重新计算持仓
  recalculate() {
    return api.post('/dashboard/recalculate')
  }
}
