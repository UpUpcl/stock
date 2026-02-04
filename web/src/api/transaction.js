import api from './index'

export const transactionApi = {
  // 获取交易列表
  list(params) {
    return api.get('/transactions', { params })
  },

  // 创建交易
  create(data) {
    return api.post('/transactions', data)
  },

  // 获取交易详情
  getDetail(id) {
    return api.get(`/transactions/${id}`)
  },

  // 删除交易
  delete(id) {
    return api.delete(`/transactions/${id}`)
  }
}
