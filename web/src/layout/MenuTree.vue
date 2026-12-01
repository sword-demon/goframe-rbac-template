<template>
  <template v-for="item in items" :key="item.id">
    <el-sub-menu
      v-if="item.children && item.children.length"
      :index="item.path || String(item.id)"
    >
      <template #title>
        <el-icon><component :is="iconOf(item.icon)" /></el-icon>
        <span>{{ item.name }}</span>
      </template>
      <MenuTree :items="item.children" />
    </el-sub-menu>
    <el-menu-item v-else :index="item.path">
      <el-icon><component :is="iconOf(item.icon)" /></el-icon>
      <span>{{ item.name }}</span>
    </el-menu-item>
  </template>
</template>

<script setup lang="ts">
import {
  Collection,
  Document,
  MapLocation,
  Medal,
  Menu as MenuIcon,
  OfficeBuilding,
  Postcard,
  Setting,
  Timer,
  Tools,
  User,
  UserFilled,
} from '@element-plus/icons-vue'
import type { Component } from 'vue'
import type { MenuNode } from '../api/types'

defineProps<{ items: MenuNode[] }>()

const icons: Record<string, Component> = {
  Setting,
  User,
  UserFilled,
  Menu: MenuIcon,
  OfficeBuilding,
  Document,
  Collection,
  Tools,
  Medal,
  Postcard,
  MapLocation,
}

function iconOf(name: string): Component {
  return icons[name] ?? MenuIcon
}
</script>
