import api from './index'

export const fundApi = {
  // 获取基金列表
  list(params) {
    return api.get('/funds', { params })
  },

  // 搜索基金
  search(params) {
    return api.get('/funds/search', { params })
  },

  // 获取基金详情
  getDetail(code) {
    return api.get(`/funds/${code}`)
  },

  // 获取实时估值
  getRealtime(code) {
    return api.get(`/funds/${code}/realtime`)
  },

  // 获取历史净值
  getHistory(code, params) {
    return api.get(`/funds/${code}/history`, { params })
  }
}
