<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <!-- 总资产卡片 -->
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(overview.total_assets) }}</div>
            <div class="stat-label">总资产</div>
          </div>
        </el-card>
      </el-col>

      <!-- 今日盈亏卡片 -->
      <el-col :span="6">
        <el-card class="stat-card" :class="getProfitClass(overview.today_profit)">
          <div class="stat-content">
            <div class="stat-value">
              {{ overview.today_profit >= 0 ? '+' : '' }}{{ formatMoney(overview.today_profit) }}
            </div>
            <div class="stat-label">今日盈亏</div>
            <div class="stat-rate" :class="getProfitClass(overview.today_profit)">
              {{ overview.today_profit_rate >= 0 ? '+' : '' }}{{ overview.today_profit_rate.toFixed(2) }}%
            </div>
          </div>
        </el-card>
      </el-col>

      <!-- 累计盈亏卡片 -->
      <el-col :span="6">
        <el-card class="stat-card" :class="getProfitClass(overview.total_profit)">
          <div class="stat-content">
            <div class="stat-value">
              {{ overview.total_profit >= 0 ? '+' : '' }}{{ formatMoney(overview.total_profit) }}
            </div>
            <div class="stat-label">累计盈亏</div>
            <div class="stat-rate" :class="getProfitClass(overview.total_profit)">
              {{ overview.total_profit_rate >= 0 ? '+' : '' }}{{ overview.total_profit_rate.toFixed(2) }}%
            </div>
          </div>
        </el-card>
      </el-col>

      <!-- 持仓市值卡片 -->
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-value">¥{{ formatMoney(overview.position_value) }}</div>
            <div class="stat-label">持仓市值</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- AI建议区域 -->
    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="24">
        <el-card>
          <template #header>
            <div style="display: flex; justify-content: space-between; align-items: center;">
              <span>AI投资建议</span>
              <el-button type="primary" size="small" @click="fetchAdvice" :loading="adviceLoading">
                <el-icon><Refresh /></el-icon>
                刷新建议
              </el-button>
            </div>
          </template>
          <div v-if="advice" class="advice-content">
            <el-descriptions :column="1" border>
              <el-descriptions-item label="总结">{{ advice.summary }}</el-descriptions-item>
              <el-descriptions-item label="风险评估">
                <el-tag :type="getRiskType(advice.risk_assessment)">{{ advice.risk_assessment }}</el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="具体建议">
                <ul class="suggestions-list">
                  <li v-for="(s, i) in advice.suggestions" :key="i">{{ s }}</li>
                </ul>
              </el-descriptions-item>
            </el-descriptions>
          </div>
          <el-empty v-else description="暂无AI建议" />
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { dashboardApi } from '@/api/dashboard'
import { ElMessage } from 'element-plus'

const overview = ref({
  total_assets: 0,
  today_profit: 0,
  today_profit_rate: 0,
  total_profit: 0,
  total_profit_rate: 0,
  position_value: 0
})

const advice = ref(null)
const adviceLoading = ref(false)

const fetchOverview = async () => {
  try {
    overview.value = await dashboardApi.getOverview()
  } catch (error) {
    console.error('获取看板数据失败:', error)
  }
}

const fetchAdvice = async () => {
  adviceLoading.value = true
  try {
    advice.value = await dashboardApi.getAdvice()
  } catch (error) {
    console.error('获取AI建议失败:', error)
  } finally {
    adviceLoading.value = false
  }
}

const formatMoney = (value) => {
  return Number(value || 0).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2
  })
}

const getProfitClass = (value) => {
  return value > 0 ? 'profit' : value < 0 ? 'loss' : ''
}

const getRiskType = (risk) => {
  const map = {
    '高风险': 'danger',
    '中等风险': 'warning',
    '低风险': 'success'
  }
  return map[risk] || 'info'
}

onMounted(() => {
  fetchOverview()
  fetchAdvice()
})
</script>

<style scoped>
.dashboard {
  padding: 20px;
}

.stat-card {
  border-radius: 8px;
}

.stat-content {
  text-align: center;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 10px;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-bottom: 5px;
}

.stat-rate {
  font-size: 14px;
  margin-top: 10px;
}

.stat-card.profit .stat-value,
.stat-card.profit .stat-rate {
  color: #f56c6c;
}

.stat-card.loss .stat-value,
.stat-card.loss .stat-rate {
  color: #67c23a;
}

.advice-content {
  padding: 10px 0;
}

.suggestions-list {
  margin: 0;
  padding-left: 20px;
}

.suggestions-list li {
  margin: 5px 0;
}
</style>
