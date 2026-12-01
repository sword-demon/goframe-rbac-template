<template>
  <div>
    <el-card>
      <div class="toolbar">
        <el-input v-model="filters.name" placeholder="名称" clearable class="search" @keyup.enter="load" />
        <el-input v-model="filters.code" placeholder="编码" clearable class="search" @keyup.enter="load" />
        <el-select v-model="filters.level" placeholder="级别" clearable class="status">
          <el-option v-for="option in dictOptions['level']" :key="option.value" :label="option.label" :value="option.value" />
        </el-select>
        <el-select v-model="filters.status" placeholder="状态" clearable class="status">
          <el-option label="启用" :value="1" />
          <el-option label="禁用" :value="0" />
        </el-select>
        <el-date-picker
          v-model="filters.publishedAtStart"
          type="datetime"
          value-format="YYYY-MM-DD HH:mm:ss"
          placeholder="published_at开始"
          class="status"
        />
        <el-date-picker
          v-model="filters.publishedAtEnd"
          type="datetime"
          value-format="YYYY-MM-DD HH:mm:ss"
          placeholder="published_at结束"
          class="status"
        />
        <el-button @click="load">查询</el-button>
        <el-button v-permission="'notice_type:create'" type="primary" @click="openCreate">新增通知类型</el-button>
      </div>

      <el-table v-loading="loading" :data="rows" stripe>
        <el-table-column prop="name" label="名称" min-width="140" />
        <el-table-column prop="code" label="编码" min-width="140" />
        <el-table-column prop="phone" label="联系电话" min-width="140" />
        <el-table-column label="级别" min-width="140">
          <template #default="{ row }">
            <span v-text="dictLabels['level']?.[String(row.level)] ?? row.level" />
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" v-text="row.status === 1 ? '启用' : '禁用'" />
          </template>
        </el-table-column>
        <el-table-column prop="publishedAt" label="published_at" min-width="140" />
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'notice_type:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'notice_type:delete'" link type="danger" @click="remove(row)">删除</el-button>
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
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editingId ? `编辑通知类型` : `新增通知类型`" width="520px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item label="名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="编码" prop="code">
          <el-input v-model="form.code" />
        </el-form-item>
        <el-form-item label="联系电话" prop="phone">
          <el-input v-model="form.phone" placeholder="留空保持不变" />
        </el-form-item>
        <el-form-item label="级别" prop="level">
          <el-select v-model="form.level" placeholder="级别" clearable>
            <el-option v-for="option in dictOptions['level']" :key="option.value" :label="option.label" :value="option.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { dictionary } from '../../../packages/dictionary'
import { noticeTypeApi, type NoticeTypeItem } from '../../../api/generated/noticetype'

interface FormModel {
  name: string
  code: string
  phone: string
  level: string
  status: number
}

interface Filters {
  name: string
  code: string
  level: string
  status?: number
  publishedAtStart: string
  publishedAtEnd: string
}

const loading = ref(false)
const saving = ref(false)
const rows = ref<NoticeTypeItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const formRef = ref<FormInstance>()

const filters = reactive<Filters>({
  name: '',
  code: '',
  level: '',
  status: undefined,
  publishedAtStart: '',
  publishedAtEnd: '',
})

interface DictOption {
  label: string
  value: string | number
}

const dictFields: Record<string, string> = {
  level: 'notice_level',
}
const dictNumeric: Record<string, boolean> = {
  level: false,
}
const dictOptions = reactive<Record<string, DictOption[]>>({})
const dictLabels = reactive<Record<string, Record<string, string>>>({})

async function loadDictionaries() {
  await Promise.all(
    Object.entries(dictFields).map(async ([field, code]) => {
      try {
        const items = await dictionary.items(code)
        dictOptions[field] = items.map((item) => ({
          label: item.label,
          value: dictNumeric[field] ? Number(item.value) : item.value,
        }))
        dictLabels[field] = Object.fromEntries(
          items.map((item) => [String(item.value), item.label])
        )
      } catch (error) {
        ElMessage.error(error instanceof Error ? error.message : '字典加载失败')
      }
    })
  )
}

function defaultForm(): FormModel {
  return {
    name: '',
    code: '',
    phone: '',
    level: '',
    status: 1,
  }
}

const form = reactive<FormModel>(defaultForm())
const rules: FormRules = {
  name: [{ max: 32, message: '名称最多32个字符', trigger: 'blur' }],
  code: [{ required: true, message: '请输入编码', trigger: 'blur' }],
  phone: [{ max: 32, message: '联系电话最多32个字符', trigger: 'blur' }],
  level: [{ max: 16, message: '级别最多16个字符', trigger: 'blur' }],
}
onMounted(async () => {
  await loadDictionaries()
  await load()
})

async function load() {
  loading.value = true
  try {
    const data = await noticeTypeApi.list({ ...filters, page: page.value, pageSize: pageSize.value })
    rows.value = data.list
    total.value = data.total
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function resetForm() {
  Object.assign(form, defaultForm())
  editingId.value = null
  formRef.value?.clearValidate()
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
}

function openEdit(row: NoticeTypeItem) {
  resetForm()
  editingId.value = row.id
  form.name = row.name
  form.code = row.code
  form.level = row.level
  form.status = row.status
  dialogVisible.value = true
}

async function save() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) {
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await noticeTypeApi.update(editingId.value, { ...form })
    } else {
      await noticeTypeApi.create({ ...form })
    }
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    saving.value = false
  }
}

async function remove(row: NoticeTypeItem) {
  try {
    await ElMessageBox.confirm(`确认删除该通知类型？`, '删除', { type: 'warning' })
    await noticeTypeApi.remove(row.id)
    ElMessage.success('已删除')
    await load()
  } catch (e) {
    if (e instanceof Error) {
      ElMessage.error(e.message)
    }
  }
}
</script>

<style scoped>
.toolbar {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}
.search {
  width: 240px;
}
.status {
  width: 180px;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
