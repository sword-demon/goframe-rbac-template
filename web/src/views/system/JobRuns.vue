<template>
  <div>
    <div class="toolbar">
      <el-select
        v-model="jobCode"
        placeholder="任务"
        clearable
        filterable
        class="medium"
      >
        <el-option
          v-for="job in jobs"
          :key="job.code"
          :label="`${job.name}（${job.code}）`"
          :value="job.code"
        />
      </el-select>
      <el-select v-model="status" placeholder="状态" clearable class="small">
        <el-option
          v-for="option in statusOptions"
          :key="option.value"
          :label="option.label"
          :value="option.value"
        />
      </el-select>
      <el-date-picker
        v-model="dateRange"
        type="datetimerange"
        value-format="YYYY-MM-DD HH:mm:ss"
        start-placeholder="入队开始时间"
        end-placeholder="入队结束时间"
        class="date-range"
      />
      <el-button @click="search">查询</el-button>
    </div>

    <el-table v-loading="loading" :data="runs" stripe>
      <el-table-column prop="id" label="ID" width="90" />
      <el-table-column prop="jobCode" label="任务编码" min-width="190" />
      <el-table-column label="触发方式" width="100">
        <template #default="{ row }">
          {{ triggerTypeLabel(row.triggerType) }}
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="jobStatusTagType(row.status)">{{
            jobStatusLabel(row.status)
          }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="queuedAt" label="入队时间" width="170" />
      <el-table-column prop="startedAt" label="开始时间" width="170">
        <template #default="{ row }">
          <span v-if="row.startedAt">{{ row.startedAt }}</span>
          <span v-else class="muted">-</span>
        </template>
      </el-table-column>
      <el-table-column label="耗时" width="100">
        <template #default="{ row }">
          <span v-if="row.finishedAt">{{
            formatDuration(row.durationMs)
          }}</span>
          <span v-else class="muted">-</span>
        </template>
      </el-table-column>
      <el-table-column label="结果" min-width="200" show-overflow-tooltip>
        <template #default="{ row }">
          <span v-if="row.errorMessage">{{ row.errorMessage }}</span>
          <span v-else-if="row.resultSummary">{{ row.resultSummary }}</span>
          <span v-else class="muted">-</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="90" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="showDetail(row.id)"
            >详情</el-button
          >
        </template>
      </el-table-column>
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

    <el-dialog v-model="detailVisible" title="执行记录详情" width="640px">
      <el-descriptions v-if="detail" :column="2" border>
        <el-descriptions-item label="记录 ID">{{
          detail.id
        }}</el-descriptions-item>
        <el-descriptions-item label="任务编码">{{
          detail.jobCode
        }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{
          jobStatusLabel(detail.status)
        }}</el-descriptions-item>
        <el-descriptions-item label="触发方式">{{
          triggerTypeLabel(detail.triggerType)
        }}</el-descriptions-item>
        <el-descriptions-item label="操作者 ID">{{
          detail.operatorId || '-'
        }}</el-descriptions-item>
        <el-descriptions-item label="尝试次数">{{
          detail.attempt
        }}</el-descriptions-item>
        <el-descriptions-item label="入队时间">{{
          detail.queuedAt || '-'
        }}</el-descriptions-item>
        <el-descriptions-item label="开始时间">{{
          detail.startedAt || '-'
        }}</el-descriptions-item>
        <el-descriptions-item label="结束时间">{{
          detail.finishedAt || '-'
        }}</el-descriptions-item>
        <el-descriptions-item label="耗时">{{
          detail.finishedAt ? formatDuration(detail.durationMs) : '-'
        }}</el-descriptions-item>
        <el-descriptions-item label="执行实例" :span="2">{{
          detail.claimedBy || '-'
        }}</el-descriptions-item>
        <el-descriptions-item label="失败原因" :span="2">
          <span :class="{ muted: !detail.errorMessage }">{{
            detail.errorMessage || '无'
          }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="结果摘要" :span="2">
          <span :class="{ muted: !detail.resultSummary }">{{
            detail.resultSummary || '无'
          }}</span>
        </el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { jobApi } from '../../api/rbac'
import type { JobItem, JobRunItem } from '../../api/types'
import {
  formatDuration,
  jobStatusLabel,
  jobStatusTagType,
  triggerTypeLabel,
} from '../../utils/jobrun'

defineProps<{ jobs: JobItem[] }>()

const statusOptions = [
  { label: '排队中', value: 'queued' },
  { label: '执行中', value: 'running' },
  { label: '成功', value: 'success' },
  { label: '失败', value: 'failure' },
  { label: '跳过', value: 'skipped' },
  { label: '超时', value: 'timeout' },
]

const loading = ref(false)
const runs = ref<JobRunItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const jobCode = ref('')
const status = ref('')
const dateRange = ref<string[]>([])
const detailVisible = ref(false)
const detail = ref<JobRunItem | null>(null)

onMounted(load)

async function load() {
  loading.value = true
  try {
    const data = await jobApi.runs({
      jobCode: jobCode.value,
      status: status.value,
      from: dateRange.value?.[0] ?? '',
      to: dateRange.value?.[1] ?? '',
      page: page.value,
      pageSize: pageSize.value,
    })
    runs.value = data.list
    total.value = data.total
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function search() {
  page.value = 1
  void load()
}

async function showDetail(id: number) {
  try {
    const data = await jobApi.run(id)
    detail.value = data.run
    detailVisible.value = true
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载失败')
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
  width: 240px;
}
.date-range {
  width: 360px;
}
.muted {
  color: #c0c4cc;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
