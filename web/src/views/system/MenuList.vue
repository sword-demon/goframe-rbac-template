<template>
  <div>
    <el-card>
      <div class="toolbar">
        <el-button
          v-if="canManage"
          v-permission="'permission:create'"
          type="primary"
          @click="openCreate"
          >新增权限</el-button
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
        <el-table-column prop="name" label="名称" min-width="180" />
        <el-table-column label="类型" width="90">
          <template #default="{ row }">
            <el-tag :type="typeTag(row.type)">{{ row.type }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="code" label="权限码" min-width="200" />
        <el-table-column prop="path" label="路由" min-width="160" />
        <el-table-column prop="component" label="组件" min-width="200" />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="可见" width="80">
          <template #default="{ row }">{{
            row.visible === 1 ? '是' : '否'
          }}</template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">{{
            row.status === 1 ? '启用' : '禁用'
          }}</template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="canManage"
              v-permission="'permission:update'"
              link
              type="primary"
              @click="openEdit(row)"
              >编辑</el-button
            >
            <el-button
              v-if="canManage"
              v-permission="'permission:delete'"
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
      :title="editingId ? '编辑权限' : '新增权限'"
      width="620px"
    >
      <el-form :model="form" label-width="90px">
        <el-form-item label="父权限">
          <el-select v-model="form.parentId" class="full">
            <el-option label="根节点" :value="0" />
            <el-option
              v-for="node in parentOptions"
              :key="node.id"
              :label="node.label"
              :value="node.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="form.type" class="full">
            <el-option label="菜单" value="menu" />
            <el-option label="按钮" value="button" />
            <el-option label="接口" value="api" />
          </el-select>
        </el-form-item>
        <el-form-item label="权限码">
          <el-input v-model="form.code" :disabled="Boolean(editingId)" />
        </el-form-item>
        <el-form-item label="名称"
          ><el-input v-model="form.name"
        /></el-form-item>
        <el-form-item label="路由"
          ><el-input v-model="form.path"
        /></el-form-item>
        <el-form-item label="组件"
          ><el-input v-model="form.component"
        /></el-form-item>
        <el-form-item label="图标"
          ><el-input v-model="form.icon"
        /></el-form-item>
        <el-form-item label="排序"
          ><el-input-number v-model="form.sort" :min="0"
        /></el-form-item>
        <el-form-item label="可见">
          <el-switch
            v-model="form.visible"
            :active-value="1"
            :inactive-value="0"
          />
        </el-form-item>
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
import { permissionApi } from '../../api/rbac'
import type { PermissionNode } from '../../api/types'
import { flattenPermissions } from '../../utils/tree'
import { useAuthStore } from '../../stores/auth'

const loading = ref(false)
const saving = ref(false)
const tree = ref<PermissionNode[]>([])
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const auth = useAuthStore()
const canManage = computed(() => auth.roles.includes('super_admin'))

const form = reactive({
  parentId: 0,
  type: 'menu',
  code: '',
  name: '',
  path: '',
  component: '',
  icon: '',
  sort: 0,
  visible: 1,
  status: 1,
})

const parentOptions = computed(() =>
  flattenPermissions(tree.value).filter((node) => node.id !== editingId.value)
)

onMounted(load)

async function load() {
  loading.value = true
  try {
    const data = await permissionApi.tree()
    tree.value = data.list
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.parentId = 0
  form.type = 'menu'
  form.code = ''
  form.name = ''
  form.path = ''
  form.component = ''
  form.icon = ''
  form.sort = 0
  form.visible = 1
  form.status = 1
  editingId.value = null
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
}

function openEdit(row: PermissionNode) {
  resetForm()
  editingId.value = row.id
  form.parentId = row.parentId
  form.type = row.type
  form.code = row.code
  form.name = row.name
  form.path = row.path
  form.component = row.component
  form.icon = row.icon
  form.sort = row.sort
  form.visible = row.visible
  form.status = row.status
  dialogVisible.value = true
}

async function save() {
  if (!form.code || !form.name) {
    ElMessage.warning('请填写权限码和名称')
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await permissionApi.update(editingId.value, { ...form })
    } else {
      await permissionApi.create({ ...form })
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

async function remove(row: PermissionNode) {
  try {
    await ElMessageBox.confirm(`确认删除权限 ${row.name}？`, '删除权限', {
      type: 'warning',
    })
    await permissionApi.remove(row.id)
    ElMessage.success('已删除')
    await load()
  } catch (e) {
    if (e instanceof Error) {
      ElMessage.error(e.message)
    }
  }
}

function typeTag(type: string) {
  if (type === 'menu') return 'primary'
  if (type === 'button') return 'success'
  return 'warning'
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
