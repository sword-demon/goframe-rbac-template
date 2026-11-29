<template>
  <div>
    <el-card>
      <div class="toolbar">
        <el-input
          v-model="keyword"
          placeholder="角色编码/名称"
          clearable
          class="search"
          @keyup.enter="load"
        />
        <el-button @click="load">查询</el-button>
        <el-button
          v-if="canManage"
          v-permission="'role:create'"
          type="primary"
          @click="openCreate"
          >新增角色</el-button
        >
      </div>

      <el-table v-loading="loading" :data="roles" stripe>
        <el-table-column prop="code" label="角色编码" width="160" />
        <el-table-column prop="name" label="角色名称" width="160" />
        <el-table-column prop="description" label="描述" min-width="220" />
        <el-table-column prop="dataScopeType" label="数据范围" width="160" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'">{{
              row.status === 1 ? '启用' : '禁用'
            }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="canManage"
              v-permission="'role:update'"
              link
              type="primary"
              :disabled="row.code === 'super_admin'"
              @click="openEdit(row)"
              >编辑</el-button
            >
            <el-button
              v-if="canManage"
              v-permission="'role:delete'"
              link
              type="danger"
              :disabled="row.code === 'super_admin'"
              @click="remove(row)"
              >删除</el-button
            >
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        class="pager"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="load"
      />
    </el-card>

    <el-dialog
      v-model="dialogVisible"
      :title="editingId ? '编辑角色' : '新增角色'"
      width="720px"
    >
      <el-form :model="form" label-width="100px">
        <el-form-item label="角色编码">
          <el-input v-model="form.code" :disabled="Boolean(editingId)" />
        </el-form-item>
        <el-form-item label="角色名称"
          ><el-input v-model="form.name"
        /></el-form-item>
        <el-form-item label="描述"
          ><el-input v-model="form.description" type="textarea"
        /></el-form-item>
        <el-form-item label="状态">
          <el-switch
            v-model="form.status"
            :active-value="1"
            :inactive-value="0"
          />
        </el-form-item>
        <el-form-item label="数据范围">
          <el-select v-model="form.dataScopeType" class="full">
            <el-option
              v-for="item in dataScopes"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item
          v-if="form.dataScopeType === 'CUSTOM_DEPTS'"
          label="自定义部门"
        >
          <el-select v-model="form.deptIds" multiple class="full">
            <el-option
              v-for="dept in flatDepts"
              :key="dept.id"
              :label="dept.label"
              :value="dept.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="权限">
          <el-tree
            ref="treeRef"
            :data="permissionTree"
            node-key="code"
            show-checkbox
            default-expand-all
            :props="{ label: 'name', children: 'children' }"
            class="permission-tree"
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
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { deptApi, permissionApi, roleApi } from '../../api/rbac'
import type { DeptNode, PermissionNode, RoleItem } from '../../api/types'
import { flattenDepts } from '../../utils/tree'
import { useAuthStore } from '../../stores/auth'

const loading = ref(false)
const saving = ref(false)
const roles = ref<RoleItem[]>([])
const permissionTree = ref<PermissionNode[]>([])
const depts = ref<DeptNode[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const treeRef = ref<any>()
const auth = useAuthStore()
const canManage = computed(() => auth.roles.includes('super_admin'))

const dataScopes = [
  { label: '全部数据', value: 'ALL' },
  { label: '仅本人', value: 'SELF' },
  { label: '本部门', value: 'DEPT' },
  { label: '本部门及下级', value: 'DEPT_AND_CHILDREN' },
  { label: '自定义部门', value: 'CUSTOM_DEPTS' },
]

const form = reactive({
  code: '',
  name: '',
  description: '',
  status: 1,
  dataScopeType: 'SELF',
  deptIds: [] as number[],
})

const flatDepts = computed(() => flattenDepts(depts.value))

onMounted(async () => {
  await Promise.all([loadOptions(), load()])
})

async function loadOptions() {
  if (!canManage.value) {
    return
  }
  const [permissionData, deptData] = await Promise.all([
    permissionApi.tree(),
    deptApi.tree(),
  ])
  permissionTree.value = permissionData.list
  depts.value = deptData.list
}

async function load() {
  loading.value = true
  try {
    const data = await roleApi.list({
      keyword: keyword.value,
      page: page.value,
      pageSize: pageSize.value,
    })
    roles.value = data.list
    total.value = data.total
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.code = ''
  form.name = ''
  form.description = ''
  form.status = 1
  form.dataScopeType = 'SELF'
  form.deptIds = []
  editingId.value = null
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
  nextTick(() => treeRef.value?.setCheckedKeys([]))
}

async function openEdit(row: RoleItem) {
  resetForm()
  const data = await roleApi.get(row.id)
  const role = data.role
  editingId.value = role.id
  form.code = role.code
  form.name = role.name
  form.description = role.description
  form.status = role.status
  form.dataScopeType = role.dataScopeType
  form.deptIds = role.deptIds ?? []
  dialogVisible.value = true
  nextTick(() => treeRef.value?.setCheckedKeys(role.permissionCodes ?? []))
}

async function save() {
  if (!form.code || !form.name) {
    ElMessage.warning('请填写角色编码和名称')
    return
  }
  saving.value = true
  try {
    const checked = [
      ...(treeRef.value?.getCheckedKeys(false) ?? []),
      ...(treeRef.value?.getHalfCheckedKeys() ?? []),
    ].map(String)
    if (editingId.value) {
      await roleApi.update(editingId.value, {
        name: form.name,
        description: form.description,
        status: form.status,
      })
      await roleApi.setPermissions(
        editingId.value,
        Array.from(new Set(checked))
      )
      await roleApi.setDataScope(
        editingId.value,
        form.dataScopeType,
        form.dataScopeType === 'CUSTOM_DEPTS' ? form.deptIds : []
      )
    } else {
      await roleApi.create({
        code: form.code,
        name: form.name,
        description: form.description,
        status: form.status,
        dataScopeType: form.dataScopeType,
        deptIds: form.dataScopeType === 'CUSTOM_DEPTS' ? form.deptIds : [],
        permissionCodes: Array.from(new Set(checked)),
      })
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

async function remove(row: RoleItem) {
  try {
    await ElMessageBox.confirm(`确认删除角色 ${row.name}？`, '删除角色', {
      type: 'warning',
    })
    await roleApi.remove(row.id)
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
  width: 260px;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
.full {
  width: 100%;
}
.permission-tree {
  width: 100%;
  max-height: 320px;
  overflow: auto;
  border: 1px solid #e5e7eb;
  border-radius: 6px;
  padding: 8px;
}
</style>
