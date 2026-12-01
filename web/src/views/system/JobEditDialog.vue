<template>
  <el-dialog
    :model-value="modelValue"
    title="编辑任务调度"
    width="640px"
    :close-on-click-modal="false"
    @update:model-value="emit('update:modelValue', $event)"
    @open="reset"
  >
    <el-alert
      v-if="job?.orphaned"
      class="warning"
      type="warning"
      show-icon
      :closable="false"
      title="该任务的代码已不在调度注册表中"
      description="配置可以保存，但调度进程不会执行它；等代码重新注册这个任务后，配置才会生效。"
    />

    <el-form :model="form" label-width="110px">
      <el-form-item label="任务">
        <span class="name">{{ job?.name }}</span>
        <span class="code">{{ job?.code }}</span>
      </el-form-item>

      <el-form-item label="cron">
        <el-input
          v-model="form.cronExpr"
          class="mono"
          placeholder="分 时 日 月 周，例如 */5 * * * *"
          @input="schedulePreview"
        />
        <div class="preview">
          <div v-if="previewError" class="error">{{ previewError }}</div>
          <template v-else-if="nextRuns.length">
            <div class="preview-title">下次 3 次触发（UTC）</div>
            <div v-for="run in nextRuns" :key="run" class="mono run">
              {{ run }}
            </div>
          </template>
          <div v-else-if="previewing" class="muted">计算中…</div>
        </div>
        <div class="hint">
          5 段标准表达式（分 时 日 月 周），按 UTC 求值，最小粒度 1 分钟。常用：<code
            >* * * * *</code
          >
          每分钟、<code>*/5 * * * *</code> 每五分钟、<code>0 3 * * *</code> 每天
          03:00。
        </div>
      </el-form-item>

      <el-form-item label="启用">
        <el-switch v-model="form.enabled" />
        <span class="hint inline">停用后调度进程不再产生新的执行记录</span>
      </el-form-item>

      <el-form-item label="超时（秒）">
        <el-input-number
          v-model="form.timeoutSeconds"
          :min="minTimeout"
          :max="maxTimeout"
          :step="10"
        />
        <span class="hint inline">{{ minTimeout }}–{{ maxTimeout }} 秒</span>
      </el-form-item>

      <el-form-item label="重叠策略">
        <el-select v-model="form.overlapPolicy" class="full">
          <el-option label="跳过（上次未结束则跳过本次）" value="skip" />
          <el-option label="允许并发" value="allow" />
        </el-select>
      </el-form-item>

      <el-form-item label="备注">
        <el-input
          v-model="form.remark"
          type="textarea"
          :rows="2"
          maxlength="255"
          show-word-limit
        />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="emit('update:modelValue', false)">取消</el-button>
      <el-button type="primary" :loading="saving" @click="save">保存</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { jobApi } from '../../api/rbac'
import type { JobItem } from '../../api/types'

const props = defineProps<{ modelValue: boolean; job: JobItem | null }>()
const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  saved: []
}>()

/** Timeout bounds of sys_job.timeout_seconds, mirrored from the API. */
const minTimeout = 10
const maxTimeout = 3600

/**
 * debounceMs is how long the editor waits after the last keystroke before asking
 * the API for the trigger times: long enough that typing an expression does not
 * fire one request per character, short enough that the answer feels immediate.
 */
const debounceMs = 300

const saving = ref(false)
const previewing = ref(false)
const previewError = ref('')
const nextRuns = ref<string[]>([])
let previewTimer: ReturnType<typeof setTimeout> | undefined
// previewSeq numbers the preview requests: a slow answer for an older expression
// must not overwrite the answer for what the operator is typing now.
let previewSeq = 0

const form = reactive({
  cronExpr: '',
  enabled: true,
  timeoutSeconds: 300,
  overlapPolicy: 'skip',
  remark: '',
})

/** Loads the row into the form and asks for the first preview. */
function reset() {
  form.cronExpr = props.job?.cronExpr ?? ''
  form.enabled = props.job?.enabled ?? true
  form.timeoutSeconds = props.job?.timeoutSeconds ?? 300
  form.overlapPolicy = props.job?.overlapPolicy ?? 'skip'
  form.remark = props.job?.remark ?? ''
  previewError.value = ''
  nextRuns.value = []
  schedulePreview()
}

/**
 * Schedules the "next 3 triggers" request. The answer comes from the API on
 * purpose: the cron rules live in one parser shared with the scheduler, and a
 * second implementation in JavaScript is a second set of rules to get wrong.
 */
function schedulePreview() {
  if (previewTimer) {
    clearTimeout(previewTimer)
  }
  const expr = form.cronExpr.trim()
  if (!expr) {
    previewError.value = ''
    nextRuns.value = []
    return
  }
  previewTimer = setTimeout(() => loadPreview(expr), debounceMs)
}

async function loadPreview(expr: string) {
  const seq = ++previewSeq
  previewing.value = true
  try {
    const data = await jobApi.preview(expr)
    if (seq !== previewSeq) {
      return
    }
    nextRuns.value = data.nextRuns
    previewError.value = ''
  } catch (e) {
    if (seq !== previewSeq) {
      return
    }
    nextRuns.value = []
    previewError.value = e instanceof Error ? e.message : 'cron 表达式非法'
  } finally {
    if (seq === previewSeq) {
      previewing.value = false
    }
  }
}

async function save() {
  if (!props.job) {
    return
  }
  saving.value = true
  try {
    await jobApi.update(props.job.id, {
      cronExpr: form.cronExpr.trim(),
      enabled: form.enabled,
      timeoutSeconds: form.timeoutSeconds,
      overlapPolicy: form.overlapPolicy,
      remark: form.remark,
    })
    ElMessage.success('保存成功，调度进程将在数秒内按新配置重排')
    emit('update:modelValue', false)
    emit('saved')
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.warning {
  margin-bottom: 16px;
}
.name {
  font-weight: 600;
}
.code {
  margin-left: 12px;
  color: #909399;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
}
.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}
.preview {
  margin-top: 8px;
  font-size: 12px;
  line-height: 1.6;
}
.preview-title {
  color: #909399;
}
.run {
  color: #303133;
}
.error {
  color: var(--el-color-danger);
}
.hint {
  margin-top: 8px;
  color: #909399;
  font-size: 12px;
  line-height: 1.6;
}
.hint.inline {
  margin-top: 0;
  margin-left: 12px;
}
.full {
  width: 100%;
}
.muted {
  color: #c0c4cc;
}
</style>
