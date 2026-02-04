import api from './index'

export const positionApi = {
  // 获取持仓列表
  list() {
    return api.get('/positions')
  },

  // 获取持仓详情
  getDetail(code) {
    return api.get(`/positions/${code}`)
  }
}
