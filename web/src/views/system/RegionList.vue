<template>
  <el-card>
    <div class="toolbar">
      <span class="hint">省、市、区县三级数据随模板内置，本页只读。</span>
      <el-button @click="reload">刷新</el-button>
    </div>
    <el-tree
      :key="treeKey"
      lazy
      node-key="code"
      :props="{ label: 'name', isLeaf: 'isLeaf' }"
      :load="loadNode"
      default-expand-all
    >
      <template #default="{ data }">
        <span class="node">
          <span class="name">{{ data.name }}</span>
          <el-tag size="small" type="info">{{ data.code }}</el-tag>
          <el-tag size="small">L{{ data.level }}</el-tag>
        </span>
      </template>
    </el-tree>
  </el-card>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { regionApi } from '../../api/rbac'
import type { RegionItem } from '../../api/types'
import { regionNode, type RegionNode } from '../../utils/reference'

interface TreeNode {
  level: number
  data: RegionItem
}

const treeKey = ref(0)

function reload() {
  treeKey.value += 1
}

async function loadNode(node: TreeNode, resolve: (data: RegionNode[]) => void) {
  try {
    if (node.level > 0 && node.data.level >= 3) {
      resolve([])
      return
    }
    const parentCode = node.level === 0 ? undefined : node.data.code
    const data = await regionApi.children(parentCode)
    resolve(data.list.map(regionNode))
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载区划失败')
    resolve([])
  }
}
</script>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.hint {
  color: var(--el-text-color-secondary);
  font-size: 13px;
}
.node {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.name {
  min-width: 120px;
}
</style>
