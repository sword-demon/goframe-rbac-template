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
        <el-button v-permission="'contact:create'" type="primary" @click="openCreate">新增联系人</el-button>
        <el-button v-permission="'contact:import'" type="success" plain @click="importVisible = true">导入联系人</el-button>
        <el-button v-permission="'contact:export'" type="warning" plain @click="exportRows">导出联系人</el-button>
        <el-button v-permission="'contact:delete'" type="danger" plain :disabled="selected.length === 0" @click="batchRemove">批量删除</el-button>
        <el-button v-permission="'contact:batch'" type="primary" plain :disabled="selected.length === 0" @click="openBatchUpdate">批量更新</el-button>
      </div>

      <el-table v-loading="loading" :data="rows" stripe @selection-change="onSelectionChange">
        <el-table-column type="selection" width="48" />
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
        <el-table-column prop="sort" label="排序" min-width="140" />
        <el-table-column label="部门" min-width="140">
          <template #default="{ row }">
            <span v-text="deptNames[row.deptId] ?? row.deptId" />
          </template>
        </el-table-column>
        <el-table-column prop="publishedAt" label="published_at" min-width="140" />
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'contact:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'contact:delete'" link type="danger" @click="remove(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="editingId ? `编辑联系人` : `新增联系人`" width="520px">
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
        <el-form-item label="排序" prop="sort">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item label="部门" prop="deptId">
          <el-select v-model="form.deptId" filterable placeholder="部门">
            <el-option v-for="dept in flatDepts" :key="dept.id" :label="dept.label" :value="dept.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="published_at" prop="publishedAt">
          <el-input v-model="form.publishedAt" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="importVisible" title="导入联系人" width="520px">
      <p class="hint">导入只新增记录，不更新已有记录；任意一行不合法都会整批回滚。</p>
      <div class="import-actions">
        <el-link type="primary" @click="downloadTemplate">下载导入模板</el-link>
        <el-upload
          ref="uploadRef"
          :auto-upload="false"
          :show-file-list="false"
          accept=".xlsx"
          :on-change="handleImportFile"
        >
          <el-button type="primary" :loading="importing">选择文件并导入</el-button>
        </el-upload>
      </div>
    </el-dialog>

    <el-dialog v-model="errorVisible" title="导入失败" width="720px">
      <el-table :data="importErrors" size="small" max-height="360">
        <el-table-column prop="row" label="行号" width="90" />
        <el-table-column prop="column" label="列" width="160" />
        <el-table-column prop="message" label="问题" />
      </el-table>
      <p class="hint">共 <span v-text="importTotalErrors" /> 处问题，最多展示前 100 条。</p>
    </el-dialog>

    <el-dialog v-model="batchVisible" title="批量更新状态" width="420px">
      <el-form label-width="80px">
        <el-form-item label="状态">
          <el-select v-model="batchValue" placeholder="状态">
            <el-option label="启用" :value="1" />
            <el-option label="禁用" :value="0" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="batchVisible = false">取消</el-button>
        <el-button type="primary" :loading="batchSaving" @click="confirmBatchUpdate">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules, UploadFile, UploadInstance } from 'element-plus'
import type { ApiError } from '../../../api/errors'
import type { ImportErrorData, ImportRowError, DeptNode } from '../../../api/types'
import { downloadBlob, fileTimestamp } from '../../../utils/file'
import { dictionary } from '../../../packages/dictionary'
import { deptApi } from '../../../api/rbac'
import { flattenDepts } from '../../../utils/tree'
import { contactApi, type ContactItem } from '../../../api/generated/contact'

interface FormModel {
  name: string
  code: string
  phone: string
  level: string
  status: number
  sort: number
  deptId: number
  publishedAt: string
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
const selected = ref<ContactItem[]>([])
const batchVisible = ref(false)
const batchSaving = ref(false)
const batchValue = ref<number>(1)

function onSelectionChange(rows: ContactItem[]) {
  selected.value = rows
}
const rows = ref<ContactItem[]>([])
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

const depts = ref<DeptNode[]>([])
const flatDepts = computed(() => flattenDepts(depts.value))
const deptNames = computed(() =>
  Object.fromEntries(flatDepts.value.map((dept) => [dept.id, dept.label.trim()]))
)

async function loadDepts() {
  try {
    const data = await deptApi.tree()
    depts.value = data.list
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '部门加载失败')
  }
}

interface DictOption {
  label: string
  value: string | number
}

const dictFields: Record<string, string> = {
  level: 'contact_level',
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
    sort: 0,
    deptId: 0,
    publishedAt: '',
  }
}

const form = reactive<FormModel>(defaultForm())
const rules: FormRules = {
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
  code: [{ required: true, message: '请输入编码', trigger: 'blur' }],
  phone: [{ max: 32, message: '联系电话最多32个字符', trigger: 'blur' }],
  level: [{ max: 16, message: '级别最多16个字符', trigger: 'blur' }],
}
onMounted(async () => {
  await loadDictionaries()
  await loadDepts()
  await load()
})

async function load() {
  loading.value = true
  try {
    const data = await contactApi.list({ ...filters, page: page.value, pageSize: pageSize.value })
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

function openEdit(row: ContactItem) {
  resetForm()
  editingId.value = row.id
  form.name = row.name
  form.code = row.code
  form.level = row.level
  form.status = row.status
  form.sort = row.sort
  form.deptId = row.deptId
  form.publishedAt = row.publishedAt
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
      await contactApi.update(editingId.value, { ...form })
    } else {
      await contactApi.create({ ...form })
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

async function remove(row: ContactItem) {
  try {
    await ElMessageBox.confirm(`确认删除该联系人？`, '删除', { type: 'warning' })
    await contactApi.remove(row.id)
    ElMessage.success('已删除')
    await load()
  } catch (e) {
    if (e instanceof Error) {
      ElMessage.error(e.message)
    }
  }
}

async function batchRemove() {
  try {
    await ElMessageBox.confirm(`确认删除选中的 ${selected.value.length} 条联系人？`, '批量删除', { type: 'warning' })
    await contactApi.batchDelete(selected.value.map((row) => row.id))
    ElMessage.success('已删除')
    selected.value = []
    await load()
  } catch (e) {
    if (e instanceof Error) {
      ElMessage.error(e.message)
    }
  }
}

function openBatchUpdate() {
  batchValue.value = 1
  batchVisible.value = true
}

async function confirmBatchUpdate() {
  batchSaving.value = true
  try {
    await contactApi.batchUpdate(selected.value.map((row) => row.id), batchValue.value)
    ElMessage.success('已更新')
    batchVisible.value = false
    selected.value = []
    await load()
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '更新失败')
  } finally {
    batchSaving.value = false
  }
}

const importVisible = ref(false)
const importing = ref(false)
const errorVisible = ref(false)
const importErrors = ref<ImportRowError[]>([])
const importTotalErrors = ref(0)
const uploadRef = ref<UploadInstance>()

async function downloadTemplate() {
  try {
    const blob = await contactApi.importTemplate()
    downloadBlob(blob, `contact_import_template.xlsx`)
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '模板下载失败')
  }
}

async function handleImportFile(file: UploadFile) {
  if (!file.raw) {
    return
  }
  importing.value = true
  try {
    const data = await contactApi.import(file.raw)
    ElMessage.success(`导入成功 ${data.imported} 条`)
    importVisible.value = false
    await load()
  } catch (e) {
    showImportErrors(e)
  } finally {
    importing.value = false
    uploadRef.value?.clearFiles()
  }
}

// A rejected import reports the rows it refused; they are shown in a table
// instead of a single message.
function showImportErrors(error: unknown) {
  const data = (error as ApiError | undefined)?.data as ImportErrorData | undefined
  if (data?.errors?.length) {
    importErrors.value = data.errors
    importTotalErrors.value = data.totalErrors
    errorVisible.value = true
    return
  }
  ElMessage.error(error instanceof Error ? error.message : '导入失败')
}

async function exportRows() {
  try {
    const blob = await contactApi.exportData({ ...filters })
    downloadBlob(blob, `contact_${fileTimestamp()}.xlsx`)
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '导出失败')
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
.import-actions {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-top: 12px;
}
.hint {
  color: var(--el-text-color-secondary);
  font-size: 13px;
  margin: 0 0 8px;
}
</style>
