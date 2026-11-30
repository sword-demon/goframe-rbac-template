<template>
  <el-container class="layout">
    <el-aside width="220px" class="aside">
      <div class="brand">{{ systemName }}</div>
      <el-menu :default-active="route.path" router unique-opened>
        <el-menu-item index="/welcome">
          <el-icon><HomeFilled /></el-icon>
          <span>欢迎页</span>
        </el-menu-item>
        <MenuTree :items="menus" />
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <div class="header-title">{{ route.meta.title ?? '管理后台' }}</div>
        <el-dropdown @command="onCommand">
          <span class="user">
            {{ auth.user?.nickname || auth.user?.username }}
            <el-icon><ArrowDown /></el-icon>
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="profile">个人中心</el-dropdown-item>
              <el-dropdown-item divided command="logout"
                >退出登录</el-dropdown-item
              >
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-header>
      <el-main>
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { ArrowDown, HomeFilled } from '@element-plus/icons-vue'
import { computed, ref, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { configApi } from '../api/rbac'
import { filterVisibleMenus } from '../router/menu'
import { logoutAndReset } from '../router/logout'
import { useAuthStore } from '../stores/auth'
import MenuTree from './MenuTree.vue'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const menus = computed(() => filterVisibleMenus(auth.menus))
const systemName = ref('RBAC Admin')

async function loadSystemName() {
  try {
    const data = await configApi.publicValues()
    const name = data.list.find((item) => item.key === 'system.name')
    if (typeof name?.value === 'string' && name.value !== '') {
      systemName.value = name.value
    }
  } catch {
    // Public parameters are cosmetic here; keep the default on failure.
  }
}

watchEffect(() => {
  if (auth.loggedIn) {
    void loadSystemName()
  }
})

async function onCommand(command: string) {
  if (command === 'profile') {
    await router.push('/profile')
    return
  }
  if (command === 'logout') {
    await logoutAndReset(router)
  }
}
</script>

<style scoped>
.layout {
  min-height: 100vh;
}
.aside {
  background: #1f2937;
  color: #fff;
}
.brand {
  height: 56px;
  display: flex;
  align-items: center;
  padding: 0 20px;
  font-weight: 600;
  letter-spacing: 0.04em;
}
.aside :deep(.el-menu) {
  border-right: none;
  background: transparent;
}
.aside :deep(.el-menu-item),
.aside :deep(.el-sub-menu__title) {
  color: #d1d5db;
}
.aside :deep(.el-menu-item.is-active) {
  color: #fff;
  background: #374151;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  border-bottom: 1px solid #e5e7eb;
}
.header-title {
  font-weight: 600;
}
.user {
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
</style>
