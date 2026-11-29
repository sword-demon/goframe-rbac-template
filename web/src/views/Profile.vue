<template>
  <div>
    <el-card class="profile-card">
      <h2>个人中心</h2>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="用户名">{{
          profile?.username
        }}</el-descriptions-item>
        <el-descriptions-item label="昵称">{{
          profile?.nickname
        }}</el-descriptions-item>
        <el-descriptions-item label="邮箱">{{
          profile?.email || '-'
        }}</el-descriptions-item>
        <el-descriptions-item label="手机号">{{
          profile?.phone || '-'
        }}</el-descriptions-item>
      </el-descriptions>
    </el-card>

    <el-card class="profile-card">
      <h3>修改密码</h3>
      <el-alert
        v-if="route.query.change === '1'"
        title="首次登录或密码已被重置，请先修改密码"
        type="warning"
        :closable="false"
        class="alert"
      />
      <el-form :model="form" label-width="100px" class="form">
        <el-form-item label="原密码">
          <el-input v-model="form.oldPassword" type="password" show-password />
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="form.newPassword" type="password" show-password />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="loading" @click="changePassword"
            >保存并重新登录</el-button
          >
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { authApi } from '../api/auth'
import type { UserInfo } from '../api/types'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const profile = ref<UserInfo | null>(null)
const loading = ref(false)
const form = reactive({ oldPassword: '', newPassword: '' })

onMounted(async () => {
  const data = await authApi.profile()
  profile.value = data.user
})

async function changePassword() {
  if (form.newPassword.length < 12) {
    ElMessage.warning('新密码至少 12 位')
    return
  }
  loading.value = true
  try {
    await authApi.changePassword(form.oldPassword, form.newPassword)
    ElMessage.success('密码已修改，请重新登录')
    await auth.logout()
    await router.push('/login')
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '修改失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.profile-card {
  max-width: 760px;
  margin-bottom: 16px;
}
.alert {
  margin-bottom: 16px;
}
.form {
  max-width: 460px;
}
h2,
h3 {
  margin-top: 0;
}
</style>
