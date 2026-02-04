<template>
  <div class="transaction">
    <el-card>
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center;">
          <span>交易记录</span>
          <el-button type="primary" @click="showBuyDialog = true">
            <el-icon><Plus /></el-icon>
            买入
          </el-button>
        </div>
      </template>

      <el-table :data="transactions" v-loading="loading" stripe>
        <el-table-column prop="fund_code" label="基金代码" width="100" />
        <el-table-column label="基金名称" width="200">
          <template #default="{ row }">
            {{ row.fund?.fund_name || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="类型" width="80">
          <template #default="{ row }">
            <el-tag :type="row.transaction_type === 'buy' ? 'success' : 'danger'">
              {{ row.transaction_type === 'buy' ? '买入' : '卖出' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="净值" width="100" align="right">
          <template #default="{ row }">
            ¥{{ row.nav?.toFixed(4) }}
          </template>
        </el-table-column>
        <el-table-column label="份额" width="120" align="right">
          <template #default="{ row }">
            {{ row.units?.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column label="金额" width="120" align="right">
          <template #default="{ row }">
            ¥{{ formatMoney(row.amount) }}
          </template>
        </el-table-column>
        <el-table-column label="手续费" width="100" align="right">
          <template #default="{ row }">
            ¥{{ formatMoney(row.fee) }}
          </template>
        </el-table-column>
        <el-table-column prop="transaction_date" label="交易日期" width="120" />
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-if="!loading && transactions.length === 0" description="暂无交易记录" />
    </el-card>

    <!-- 买入对话框 -->
    <el-dialog v-model="showBuyDialog" title="买入基金" width="500px">
      <el-form :model="buyForm" :rules="buyRules" ref="buyFormRef" label-width="100px">
        <el-form-item label="基金代码" prop="fund_code">
          <el-input v-model="buyForm.fund_code" placeholder="请输入基金代码" />
        </el-form-item>
        <el-form-item label="净值" prop="nav">
          <el-input-number v-model="buyForm.nav" :precision="4" :min="0.0001" />
        </el-form-item>
        <el-form-item label="份额" prop="units">
          <el-input-number v-model="buyForm.units" :precision="2" :min="0.01" />
        </el-form-item>
        <el-form-item label="金额">
          <el-input :value="'¥' + formatMoney(buyForm.nav * buyForm.units)" disabled />
        </el-form-item>
        <el-form-item label="交易日期">
          <el-date-picker v-model="buyForm.transaction_date" type="date" placeholder="选择日期" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="showBuyDialog = false">取消</el-button>
        <el-button type="primary" @click="handleBuy" :loading="submitLoading">确认买入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { transactionApi } from '@/api/transaction'
import { ElMessage, ElMessageBox } from 'element-plus'

const transactions = ref([])
const loading = ref(false)
const submitLoading = ref(false)
const showBuyDialog = ref(false)
const buyFormRef = ref(null)

const buyForm = reactive({
  fund_code: '',
  nav: 1,
  units: 0,
  transaction_date: null
})

const buyRules = {
  fund_code: [{ required: true, message: '请输入基金代码', trigger: 'blur' }],
  nav: [{ required: true, message: '请输入净值', trigger: 'blur' }],
  units: [{ required: true, message: '请输入份额', trigger: 'blur' }]
}

const fetchTransactions = async () => {
  loading.value = true
  try {
    const result = await transactionApi.list({ page: 1, page_size: 100 })
    transactions.value = result.items || []
  } catch (error) {
    console.error('获取交易记录失败:', error)
  } finally {
    loading.value = false
  }
}

const handleBuy = async () => {
  await buyFormRef.value.validate()
  submitLoading.value = true
  try {
    await transactionApi.create({
      fund_code: buyForm.fund_code,
      transaction_type: 'buy',
      nav: buyForm.nav,
      units: buyForm.units,
      amount: buyForm.nav * buyForm.units,
      transaction_date: buyForm.transaction_date
    })
    ElMessage.success('买入成功')
    showBuyDialog.value = false
    // 重置表单
    buyForm.fund_code = ''
    buyForm.nav = 1
    buyForm.units = 0
    buyForm.transaction_date = null
    fetchTransactions()
  } catch (error) {
    console.error('买入失败:', error)
  } finally {
    submitLoading.value = false
  }
}

const handleDelete = (row) => {
  ElMessageBox.confirm('确定要删除这条交易记录吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      await transactionApi.delete(row.id)
      ElMessage.success('删除成功')
      fetchTransactions()
    } catch (error) {
      console.error('删除失败:', error)
    }
  }).catch(() => {})
}

const formatMoney = (value) => {
  return Number(value || 0).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2
  })
}

onMounted(() => {
  fetchTransactions()
})
</script>

<style scoped>
.transaction {
  padding: 20px;
}
</style>
