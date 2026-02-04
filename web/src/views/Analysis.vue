<template>
  <div class="analysis">
    <el-row :gutter="20">
      <!-- AI对话 -->
      <el-col :span="16">
        <el-card class="chat-card">
          <template #header>
            <span>AI投资顾问</span>
          </template>

          <div class="chat-messages" ref="messagesRef">
            <div
              v-for="(msg, index) in messages"
              :key="index"
              :class="['message', msg.role === 'user' ? 'user-message' : 'ai-message']"
            >
              <div class="message-content">{{ msg.content }}</div>
            </div>
            <div v-if="loading" class="message ai-message">
              <div class="message-content">
                <el-icon class="is-loading"><Loading /></el-icon>
                正在思考...
              </div>
            </div>
          </div>

          <div class="chat-input">
            <el-input
              v-model="inputMessage"
              placeholder="请输入您的问题..."
              @keyup.enter="sendMessage"
              :disabled="loading"
            >
              <template #append>
                <el-button @click="sendMessage" :loading="loading">发送</el-button>
              </template>
            </el-input>
          </div>
        </el-card>
      </el-col>

      <!-- 快捷问题 -->
      <el-col :span="8">
        <el-card>
          <template #header>
            <span>快捷提问</span>
          </template>

          <div class="quick-questions">
            <el-button
              v-for="(q, i) in quickQuestions"
              :key="i"
              @click="inputMessage = q"
              class="question-btn"
            >
              {{ q }}
            </el-button>
          </div>
        </el-card>

        <!-- 投资建议 -->
        <el-card style="margin-top: 20px;">
          <template #header>
            <span>最新建议</span>
          </template>

          <div v-if="advice">
            <el-descriptions :column="1" border size="small">
              <el-descriptions-item label="风险等级">
                <el-tag :type="getRiskType(advice.risk_assessment)">
                  {{ advice.risk_assessment }}
                </el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="建议摘要">
                {{ advice.summary }}
              </el-descriptions-item>
            </el-descriptions>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted, nextTick } from 'vue'
import { dashboardApi } from '@/api/dashboard'
import { ElMessage } from 'element-plus'

const messages = ref([
  { role: 'ai', content: '您好！我是您的AI投资顾问。我可以帮您分析投资组合、提供投资建议。请问有什么可以帮您的吗？' }
])
const inputMessage = ref('')
const loading = ref(false)
const messagesRef = ref(null)
const advice = ref(null)

const quickQuestions = [
  '我的投资组合风险如何？',
  '应该如何调整持仓配置？',
  '当前市场环境下应该注意什么？',
  '我的收益情况怎么样？'
]

const sendMessage = async () => {
  if (!inputMessage.value.trim()) {
    return
  }

  messages.value.push({ role: 'user', content: inputMessage.value })
  const userMessage = inputMessage.value
  inputMessage.value = ''

  await nextTick()
  scrollToBottom()

  loading.value = true
  try {
    const response = await dashboardApi.chat(userMessage, true)
    messages.value.push({ role: 'ai', content: response.response })
  } catch (error) {
    messages.value.push({ role: 'ai', content: '抱歉，我暂时无法回答这个问题，请稍后再试。' })
  } finally {
    loading.value = false
    await nextTick()
    scrollToBottom()
  }
}

const scrollToBottom = () => {
  if (messagesRef.value) {
    messagesRef.value.scrollTop = messagesRef.value.scrollHeight
  }
}

const fetchAdvice = async () => {
  try {
    advice.value = await dashboardApi.getAdvice()
  } catch (error) {
    console.error('获取建议失败:', error)
  }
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
  fetchAdvice()
})
</script>

<style scoped>
.analysis {
  padding: 20px;
}

.chat-card {
  height: calc(100vh - 180px);
  display: flex;
  flex-direction: column;
}

.chat-card :deep(.el-card__body) {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 0;
}

.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
  background-color: #f5f7fa;
}

.message {
  margin-bottom: 15px;
}

.message-content {
  display: inline-block;
  max-width: 80%;
  padding: 10px 15px;
  border-radius: 8px;
  word-break: break-word;
}

.user-message {
  text-align: right;
}

.user-message .message-content {
  background-color: #409EFF;
  color: white;
}

.ai-message {
  text-align: left;
}

.ai-message .message-content {
  background-color: white;
  color: #303133;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.chat-input {
  padding: 15px;
  border-top: 1px solid #ebeef5;
  background-color: white;
}

.quick-questions {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.question-btn {
  width: 100%;
  text-align: left;
  white-space: normal;
  height: auto;
  padding: 12px;
}
</style>
