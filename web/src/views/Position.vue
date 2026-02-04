<template>
  <div class="position">
    <el-card>
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center;">
          <span>我的持仓</span>
          <el-button type="primary" size="small" @click="fetchPositions">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <el-table :data="positions" v-loading="loading" stripe>
        <el-table-column prop="fund_code" label="基金代码" width="100" />
        <el-table-column prop="fund_name" label="基金名称" width="200" />
        <el-table-column prop="fund_type" label="类型" width="100" />
        <el-table-column label="持有份额" width="120" align="right">
          <template #default="{ row }">
            {{ row.units?.toFixed(2) || 0 }}
          </template>
        </el-table-column>
        <el-table-column label="成本金额" width="120" align="right">
          <template #default="{ row }">
            ¥{{ formatMoney(row.cost_amount) }}
          </template>
        </el-table-column>
        <el-table-column label="当前市值" width="120" align="right">
          <template #default="{ row }">
            ¥{{ formatMoney(row.current_value) }}
          </template>
        </el-table-column>
        <el-table-column label="收益" width="150" align="right">
          <template #default="{ row }">
            <span :class="getProfitClass(row.profit_loss)">
              {{ row.profit_loss >= 0 ? '+' : '' }}{{ formatMoney(row.profit_loss) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="收益率" width="120" align="right">
          <template #default="{ row }">
            <span :class="getProfitClass(row.profit_loss)">
              {{ row.profit_loss_rate >= 0 ? '+' : '' }}{{ row.profit_loss_rate?.toFixed(2) || 0 }}%
            </span>
          </template>
        </el-table-column>
        <el-table-column label="今日涨跌" width="100" align="right">
          <template #default="{ row }">
            <span :class="getProfitClass(row.day_growth)">
              {{ row.day_growth >= 0 ? '+' : '' }}{{ row.day_growth?.toFixed(2) || 0 }}%
            </span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="handleSell(row)">卖出</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-if="!loading && positions.length === 0" description="暂无持仓数据" />
    </el-card>

    <!-- 卖出对话框 -->
    <el-dialog v-model="sellDialogVisible" title="卖出基金" width="500px">
      <el-form :model="sellForm" label-width="100px">
        <el-form-item label="基金名称">
          <el-input v-model="currentPosition.fund_name" disabled />
        </el-form-item>
        <el-form-item label="可卖份额">
          <el-input :value="currentPosition.units?.toFixed(2)" disabled />
        </el-form-item>
        <el-form-item label="卖出份额" required>
          <el-input-number v-model="sellForm.units" :min="0.01" :max="currentPosition.units" :precision="2" />
        </el-form-item>
        <el-form-item label="当前净值">
          <el-input :value="currentPosition.current_nav?.toFixed(4)" disabled />
        </el-form-item>
        <el-form-item label="预估金额">
          <el-input :value="'¥' + formatMoney(sellForm.units * currentPosition.current_nav)" disabled />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="sellDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleConfirmSell" :loading="sellLoading">确认卖出</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { positionApi } from '@/api/position'
import { transactionApi } from '@/api/transaction'
import { ElMessage } from 'element-plus'

const positions = ref([])
const loading = ref(false)
const sellDialogVisible = ref(false)
const sellLoading = ref(false)
const currentPosition = ref({})
const sellForm = ref({
  units: 0
})

const fetchPositions = async () => {
  loading.value = true
  try {
    positions.value = await positionApi.list()
  } catch (error) {
    console.error('获取持仓失败:', error)
  } finally {
    loading.value = false
  }
}

const handleSell = (row) => {
  currentPosition.value = row
  sellForm.value.units = 0
  sellDialogVisible.value = true
}

const handleConfirmSell = async () => {
  if (sellForm.value.units <= 0) {
    ElMessage.warning('请输入卖出份额')
    return
  }

  sellLoading.value = true
  try {
    await transactionApi.create({
      fund_code: currentPosition.value.fund_code,
      transaction_type: 'sell',
      amount: sellForm.value.units * currentPosition.value.current_nav,
      units: sellForm.value.units,
      nav: currentPosition.value.current_nav
    })
    ElMessage.success('卖出成功')
    sellDialogVisible.value = false
    fetchPositions()
  } catch (error) {
    console.error('卖出失败:', error)
  } finally {
    sellLoading.value = false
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

onMounted(() => {
  fetchPositions()
})
</script>

<style scoped>
.position {
  padding: 20px;
}

.profit {
  color: #f56c6c;
}

.loss {
  color: #67c23a;
}
</style>
