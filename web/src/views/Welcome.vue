<template>
  <div>
    <el-card>
      <h2>欢迎，{{ auth.user?.nickname || auth.user?.username }}</h2>
      <p>当前角色：{{ auth.roles.join(', ') || '无' }}</p>
      <p>权限数量：{{ auth.permissions.length }}</p>
    </el-card>
    <el-row :gutter="16" class="cards">
      <el-col :span="8">
        <el-card
          ><h3>用户管理</h3>
          <p>维护用户、角色与部门归属。</p></el-card
        >
      </el-col>
      <el-col :span="8">
        <el-card
          ><h3>权限控制</h3>
          <p>菜单、按钮与接口权限统一授权。</p></el-card
        >
      </el-col>
      <el-col :span="8">
        <el-card
          ><h3>审计日志</h3>
          <p>追踪登录、授权与敏感数据访问。</p></el-card
        >
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
</script>

<style scoped>
.cards {
  margin-top: 16px;
}
h2 {
  margin-top: 0;
}
</style>
