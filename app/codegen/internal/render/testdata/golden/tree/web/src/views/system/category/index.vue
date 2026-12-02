<template>
  <div>
    <el-card>
      <div class="toolbar">
        <el-input v-model="filters.name" placeholder="名称" clearable class="search" @keyup.enter="load" />
        <el-select v-model="filters.status" placeholder="状态" clearable class="status">
          <el-option label="启用" :value="1" />
          <el-option label="禁用" :value="0" />
        </el-select>
        <el-button @click="load">查询</el-button>
        <el-button v-permission="'category:create'" type="primary" @click="openCreate">新增分类</el-button>
      </div>

      <el-table v-loading="loading" :data="rows" stripe row-key="id" :tree-props="{ children: 'children' }" default-expand-all>
        <el-table-column prop="name" label="名称" min-width="140" />
        <el-table-column prop="sort" label="排序" min-width="140" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" v-text="row.status === 1 ? '启用' : '禁用'" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'category:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'category:delete'" link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editingId ? `编辑分类` : `新增分类`" width="520px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item label="名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="上级" prop="parentId">
          <el-tree-select v-model="form.parentId" :data="parentOptions" check-strictly :render-after-expand="false" placeholder="上级" />
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input-number v-model="form.sort" :min="0" />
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
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { categoryApi, type CategoryItem } from '../../../api/generated/category'

interface FormModel {
  name: string
  parentId: number
  sort: number
  status: number
}

interface Filters {
  name: string
  status?: number
}

const loading = ref(false)
const saving = ref(false)
const rows = ref<CategoryItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const formRef = ref<FormInstance>()

const filters = reactive<Filters>({
  name: '',
  status: undefined,
})

interface TreeOption {
  value: number | null
  label: string
  children?: TreeOption[]
}

// The edited node and its subtree are left out, so a node cannot be picked as
// its own ancestor; the API rejects anything this misses.
function toTreeOptions(items: CategoryItem[]): TreeOption[] {
  return items
    .filter((item) => item.id !== editingId.value)
    .map((item) => ({
      value: item.id,
      label: String(item.name),
      children: item.children ? toTreeOptions(item.children) : undefined,
    }))
}

const parentOptions = computed<TreeOption[]>(() => [
  { value: 0, label: '顶级', children: toTreeOptions(rows.value) },
])

function defaultForm(): FormModel {
  return {
    name: '',
    parentId: 0,
    sort: 0,
    status: 1,
  }
}

const form = reactive<FormModel>(defaultForm())
const rules: FormRules = {
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
}
onMounted(async () => {
  await load()
})

async function load() {
  loading.value = true
  try {
    const data = await categoryApi.tree()
    rows.value = data.list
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

function openEdit(row: CategoryItem) {
  resetForm()
  editingId.value = row.id
  form.name = row.name
  form.parentId = row.parentId
  form.sort = row.sort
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
      await categoryApi.update(editingId.value, { ...form })
    } else {
      await categoryApi.create({ ...form })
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

async function remove(row: CategoryItem) {
  try {
    await ElMessageBox.confirm(`确认删除该分类？`, '删除', { type: 'warning' })
    await categoryApi.remove(row.id)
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
