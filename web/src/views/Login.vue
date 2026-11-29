<template>
  <div class="login-page">
    <el-card class="login-card">
      <h1>RBAC Admin</h1>
      <p class="subtitle">GoFrame + Vue 3 权限管理后台</p>
      <el-form :model="form" label-position="top" @submit.prevent="submit">
        <el-form-item label="用户名">
          <el-input v-model="form.username" autocomplete="username" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input
            v-model="form.password"
            type="password"
            show-password
            autocomplete="current-password"
          />
        </el-form-item>
        <el-alert
          v-if="error"
          :title="error"
          type="error"
          :closable="false"
          class="error"
        />
        <el-button
          type="primary"
          native-type="submit"
          :loading="loading"
          class="submit"
          >登录</el-button
        >
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const loading = ref(false)
const error = ref('')
const form = reactive({ username: '', password: '' })

async function submit() {
  if (!form.username || !form.password) {
    error.value = '请输入用户名和密码'
    return
  }
  loading.value = true
  error.value = ''
  try {
    const data = await auth.login(form.username, form.password)
    ElMessage.success('登录成功')
    if (data.mustChangePassword) {
      await router.push('/profile?change=1')
      return
    }
    const redirect =
      typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await router.push(redirect)
  } catch (e) {
    error.value = e instanceof Error ? e.message : '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #111827, #374151);
}
.login-card {
  width: 380px;
  padding: 12px 8px;
}
h1 {
  margin: 0 0 4px;
  font-size: 26px;
}
.subtitle {
  color: #6b7280;
  margin: 0 0 24px;
}
.error {
  margin-bottom: 12px;
}
.submit {
  width: 100%;
}
</style>
