<template>
  <div>
    <el-card>
      <el-tabs v-model="tab">
        <el-tab-pane label="任务列表" name="jobs">
          <div class="toolbar">
            <el-button :loading="loading" @click="load">刷新</el-button>
            <span class="hint"
              >定时任务由 job 进程执行，此处只展示配置与结果（时间为 UTC）</span
            >
          </div>

          <!-- row-key keeps each row's 立即执行 state attached to the task, not to
               the position it happens to occupy after a refresh. -->
          <el-table v-loading="loading" :data="jobs" row-key="id" stripe>
            <el-table-column prop="code" label="任务编码" min-width="200" />
            <el-table-column prop="name" label="名称" min-width="130" />
            <el-table-column label="cron" width="160">
              <template #default="{ row }">
                <span class="cron">{{ row.cronExpr }}</span>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="110">
              <template #default="{ row }">
                <el-tag v-if="row.orphaned" type="info">已下线</el-tag>
                <el-tag v-else-if="row.enabled" type="success">启用</el-tag>
                <el-tag v-else type="warning">停用</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="上次结果" width="110">
              <template #default="{ row }">
                <el-tag
                  v-if="row.lastStatus"
                  :type="jobStatusTagType(row.lastStatus)"
                  >{{ jobStatusLabel(row.lastStatus) }}</el-tag
                >
                <span v-else class="muted">未执行</span>
              </template>
            </el-table-column>
            <el-table-column label="上次耗时" width="110">
              <template #default="{ row }">
                <span v-if="row.lastStatus">{{
                  formatDuration(row.lastDurationMs)
                }}</span>
                <span v-else class="muted">-</span>
              </template>
            </el-table-column>
            <el-table-column prop="lastRunAt" label="上次执行时间" width="180">
              <template #default="{ row }">
                <span v-if="row.lastRunAt">{{ row.lastRunAt }}</span>
                <span v-else class="muted">-</span>
              </template>
            </el-table-column>
            <el-table-column label="下次触发（UTC）" min-width="180">
              <template #default="{ row }">
                <div v-if="row.nextRuns.length" class="next-runs">
                  <div v-for="run in row.nextRuns" :key="run">{{ run }}</div>
                </div>
                <span v-else class="muted">{{ nextRunHint(row) }}</span>
              </template>
            </el-table-column>
            <!-- Both row actions live here: 立即执行 queues a run, 编辑 opens the
                 schedule editor. Either is hidden without its own permission. -->
            <el-table-column label="操作" width="200" fixed="right">
              <template #default="{ row }">
                <JobRunAction :job="row" @finished="refreshAfterRun" />
                <el-button
                  v-permission="'job:update'"
                  link
                  type="primary"
                  @click="openEdit(row)"
                  >编辑</el-button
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
        </el-tab-pane>

        <el-tab-pane label="执行记录" name="runs" lazy>
          <JobRuns :jobs="jobs" />
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <JobEditDialog v-model="editing" :job="editingJob" @saved="load" />
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { jobApi } from '../../api/rbac'
import type { JobItem } from '../../api/types'
import {
  formatDuration,
  jobStatusLabel,
  jobStatusTagType,
} from '../../utils/jobrun'
import JobEditDialog from './JobEditDialog.vue'
import JobRunAction from './JobRunAction.vue'
import JobRuns from './JobRuns.vue'

const tab = ref('jobs')
const loading = ref(false)
const jobs = ref<JobItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const editing = ref(false)
const editingJob = ref<JobItem | null>(null)

onMounted(load)

/** Opens the editor on one row; the dialog reloads the list when it saves. */
function openEdit(row: JobItem) {
  editingJob.value = row
  editing.value = true
}

async function load() {
  await fetchJobs(true)
}

/**
 * Refreshes the rows after a manual run without putting a spinner over the table:
 * the operator may be triggering the next task while this one reports back.
 */
async function refreshAfterRun() {
  await fetchJobs(false)
}

async function fetchJobs(spinner: boolean) {
  loading.value = spinner
  try {
    const data = await jobApi.list({
      page: page.value,
      pageSize: pageSize.value,
    })
    jobs.value = data.list
    total.value = data.total
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

/** Explains an empty preview instead of leaving a blank cell. */
function nextRunHint(row: JobItem): string {
  if (row.orphaned) {
    return '已下线，不再调度'
  }
  if (!row.enabled) {
    return '任务已停用'
  }
  return 'cron 表达式非法'
}
</script>

<style scoped>
.toolbar {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-bottom: 16px;
}
.hint {
  color: #909399;
  font-size: 12px;
}
.cron {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}
.next-runs {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
  line-height: 1.6;
}
.muted {
  color: #c0c4cc;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
