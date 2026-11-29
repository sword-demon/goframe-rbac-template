<template>
  <div>
    <el-card>
      <div class="toolbar">
        <el-button
          v-permission="'dept:create'"
          type="primary"
          @click="openCreate"
          >新增部门</el-button
        >
        <el-button @click="load">刷新</el-button>
      </div>

      <el-table
        v-loading="loading"
        :data="tree"
        row-key="id"
        :tree-props="{ children: 'children' }"
        default-expand-all
      >
        <el-table-column prop="name" label="部门名称" min-width="220" />
        <el-table-column prop="code" label="编码" width="160" />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'">{{
              row.status === 1 ? '启用' : '禁用'
            }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button
              v-permission="'dept:update'"
              link
              type="primary"
              @click="openEdit(row)"
              >编辑</el-button
            >
            <el-button
              v-permission="'dept:delete'"
              link
              type="danger"
              @click="remove(row)"
              >删除</el-button
            >
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog
      v-model="dialogVisible"
      :title="editingId ? '编辑部门' : '新增部门'"
      width="520px"
    >
      <el-form :model="form" label-width="90px">
        <el-form-item label="上级部门">
          <el-select v-model="form.parentId" class="full">
            <el-option label="根部门" :value="0" />
            <el-option
              v-for="dept in parentOptions"
              :key="dept.id"
              :label="dept.label"
              :value="dept.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="部门名称"
          ><el-input v-model="form.name"
        /></el-form-item>
        <el-form-item label="部门编码">
          <el-input v-model="form.code" :disabled="Boolean(editingId)" />
        </el-form-item>
        <el-form-item label="排序"
          ><el-input-number v-model="form.sort" :min="0"
        /></el-form-item>
        <el-form-item label="状态">
          <el-switch
            v-model="form.status"
            :active-value="1"
            :inactive-value="0"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save"
          >保存</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { deptApi } from '../../api/rbac'
import type { DeptNode } from '../../api/types'
import { flattenDepts } from '../../utils/tree'

const loading = ref(false)
const saving = ref(false)
const tree = ref<DeptNode[]>([])
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const originalParentId = ref(0)

const form = reactive({
  parentId: 0,
  name: '',
  code: '',
  sort: 0,
  status: 1,
})

const parentOptions = computed(() =>
  flattenDepts(tree.value).filter((dept) => dept.id !== editingId.value)
)

onMounted(load)

async function load() {
  loading.value = true
  try {
    const data = await deptApi.tree()
    tree.value = data.list
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.parentId = 0
  form.name = ''
  form.code = ''
  form.sort = 0
  form.status = 1
  editingId.value = null
  originalParentId.value = 0
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
}

function openEdit(row: DeptNode) {
  resetForm()
  editingId.value = row.id
  originalParentId.value = row.parentId
  form.parentId = row.parentId
  form.name = row.name
  form.code = row.code
  form.sort = row.sort
  form.status = row.status
  dialogVisible.value = true
}

async function save() {
  if (!form.name || !form.code) {
    ElMessage.warning('请填写部门名称和编码')
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await deptApi.update(editingId.value, {
        name: form.name,
        sort: form.sort,
        status: form.status,
      })
      if (form.parentId !== originalParentId.value) {
        await deptApi.move(editingId.value, form.parentId)
      }
    } else {
      await deptApi.create({ ...form })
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

async function remove(row: DeptNode) {
  try {
    await ElMessageBox.confirm(`确认删除部门 ${row.name}？`, '删除部门', {
      type: 'warning',
    })
    await deptApi.remove(row.id)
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
.full {
  width: 100%;
}
</style>
