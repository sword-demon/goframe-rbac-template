<template>
  <span class="run-action">
    <el-button
      v-permission="'job:run'"
      link
      type="primary"
      :loading="pending"
      :disabled="job.orphaned"
      @click="trigger"
      >立即执行</el-button
    >
    <el-tag v-if="pending" type="primary" size="small" class="run-tag">{{
      pendingLabel
    }}</el-tag>
  </span>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { jobApi } from '../../api/rbac'
import type { JobItem, JobRunItem } from '../../api/types'
import { jobStatusLabel } from '../../utils/jobrun'
import { pollRun, runOutcome } from '../../utils/jobpoll'

const props = defineProps<{ job: JobItem }>()
// Emitted as soon as this trigger has an answer, so the parent can refresh the
// row's last-run summary without touching the state of the other rows.
const emit = defineEmits<{ (event: 'finished'): void }>()

const pending = ref(false)
const pendingLabel = ref('排队中')

/**
 * Queues one execution and follows it to its end. Nothing else in the row is
 * blocked: the state lives in this button, and the parent's reload after the answer
 * does not put a spinner over the table.
 */
async function trigger() {
  if (pending.value) {
    return
  }
  pending.value = true
  pendingLabel.value = '排队中'
  try {
    const { run: queued, note } = await jobApi.trigger(props.job.id)
    if (note) {
      ElMessage.info(note)
    }
    pendingLabel.value = jobStatusLabel(queued.status)
    const { run, pending: unfinished } = await pollRun(queued.id, fetchRun, {
      // The scheduler claims every 2 seconds, so a short interval is enough to
      // see `running`, and 30 attempts is a bound instead of a spinner forever.
      onPoll: (current) => {
        pendingLabel.value = jobStatusLabel(current.status)
      },
    })
    if (unfinished) {
      ElMessage.warning(
        `执行 #${run.id} 仍在进行（${jobStatusLabel(run.status)}），可在执行记录中查看结果`
      )
    } else {
      const outcome = runOutcome(run)
      ElMessage({ type: outcome.kind, message: `#${run.id} ${outcome.text}` })
    }
    emit('finished')
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '触发执行失败')
  } finally {
    pending.value = false
  }
}

async function fetchRun(id: number): Promise<JobRunItem> {
  const data = await jobApi.run(id)
  return data.run
}
</script>

<style scoped>
.run-action {
  display: inline-flex;
  gap: 8px;
  align-items: center;
}
.run-tag {
  font-weight: 400;
}
</style>
