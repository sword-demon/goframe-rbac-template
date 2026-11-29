<template>
  <div>
    <el-card>
      <div class="toolbar">
        <el-input-number
          v-model="actorId"
          :min="0"
          placeholder="操作者 ID"
          controls-position="right"
          class="small"
        />
        <el-input
          v-model="action"
          placeholder="动作，如 auth.login"
          clearable
          class="medium"
        />
        <el-select v-model="result" placeholder="结果" clearable class="small">
          <el-option label="成功" value="success" />
          <el-option label="失败" value="failure" />
        </el-select>
        <el-date-picker
          v-model="dateRange"
          type="datetimerange"
          value-format="YYYY-MM-DD HH:mm:ss"
          start-placeholder="开始时间"
          end-placeholder="结束时间"
          class="date-range"
        />
        <el-button @click="load">查询</el-button>
      </div>

      <el-table v-loading="loading" :data="logs" stripe>
        <el-table-column prop="createdAt" label="时间" width="170" />
        <el-table-column prop="actorUsername" label="操作者" width="130" />
        <el-table-column prop="action" label="动作" width="180" />
        <el-table-column prop="resource" label="资源" width="140" />
        <el-table-column prop="resourceId" label="资源 ID" width="110" />
        <el-table-column prop="result" label="结果" width="90">
          <template #default="{ row }">
            <el-tag :type="row.result === 'success' ? 'success' : 'danger'">{{
              row.result
            }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="ip" label="IP" width="140" />
        <el-table-column prop="requestId" label="请求 ID" min-width="200" />
        <el-table-column
          prop="detail"
          label="详情"
          min-width="220"
          show-overflow-tooltip
        />
      </el-table>

      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        class="pager"
        :total="total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next"
        @current-change="load"
        @size-change="load"
      />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { auditApi } from '../../api/rbac'
import type { AuditItem } from '../../api/types'

const loading = ref(false)
const logs = ref<AuditItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const actorId = ref<number | undefined>()
const action = ref('')
const result = ref('')
const dateRange = ref<string[]>([])

onMounted(load)

async function load() {
  loading.value = true
  try {
    const data = await auditApi.list({
      actorId: actorId.value,
      action: action.value,
      result: result.value,
      startTime: dateRange.value?.[0] ?? '',
      endTime: dateRange.value?.[1] ?? '',
      page: page.value,
      pageSize: pageSize.value,
    })
    logs.value = data.list
    total.value = data.total
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.toolbar {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}
.small {
  width: 130px;
}
.medium {
  width: 200px;
}
.date-range {
  width: 360px;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
