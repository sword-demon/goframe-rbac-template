<template>
  <div>
    <el-card>
      <div class="toolbar">
        <el-input
          v-model="keyword"
          placeholder="用户名/昵称/邮箱/手机号"
          clearable
          class="search"
          @keyup.enter="load"
        />
        <el-select
          v-model="statusFilter"
          placeholder="状态"
          clearable
          class="status"
        >
          <el-option label="启用" :value="1" />
          <el-option label="禁用" :value="0" />
        </el-select>
        <el-button @click="load">查询</el-button>
        <el-button
          v-permission="'user:create'"
          type="primary"
          @click="openCreate"
          >新增用户</el-button
        >
      </div>

      <el-table v-loading="loading" :data="users" stripe>
        <el-table-column prop="username" label="用户名" width="140" />
        <el-table-column prop="nickname" label="昵称" width="140" />
        <el-table-column prop="email" label="邮箱" min-width="180" />
        <el-table-column prop="phone" label="手机号" width="140" />
        <el-table-column label="角色" min-width="180">
          <template #default="{ row }">
            <el-tag v-for="role in row.roles" :key="role" class="tag">{{
              role
            }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="部门" width="140">
          <template #default="{ row }">{{ deptNames(row.deptIds) }}</template>
        </el-table-column>
        <el-table-column prop="rankName" label="职级" width="110" />
        <el-table-column label="岗位" min-width="150">
          <template #default="{ row }">{{ postNames(row) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-switch
              :model-value="row.status === 1"
              :disabled="!auth.hasPermission('user:update')"
              @change="(value: boolean) => toggleStatus(row, value)"
            />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button
              v-permission="'user:update'"
              link
              type="primary"
              @click="openEdit(row)"
              >编辑</el-button
            >
            <el-button
              v-permission="'user:update'"
              link
              type="warning"
              @click="resetPassword(row)"
              >重置密码</el-button
            >
            <el-button
              v-permission="'user:delete'"
              link
              type="danger"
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
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next"
        @current-change="load"
        @size-change="load"
      />
    </el-card>

    <el-dialog
      v-model="dialogVisible"
      :title="editingId ? '编辑用户' : '新增用户'"
      width="560px"
    >
      <el-form :model="form" label-width="90px">
        <el-form-item label="用户名">
          <el-input v-model="form.username" :disabled="Boolean(editingId)" />
        </el-form-item>
        <el-form-item v-if="!editingId" label="初始密码">
          <el-input v-model="form.password" type="password" show-password />
        </el-form-item>
        <el-form-item label="昵称"
          ><el-input v-model="form.nickname"
        /></el-form-item>
        <el-form-item label="邮箱"
          ><el-input v-model="form.email"
        /></el-form-item>
        <el-form-item label="手机号"
          ><el-input v-model="form.phone"
        /></el-form-item>
        <el-form-item label="角色">
          <el-select
            v-model="form.roles"
            multiple
            class="full"
            :disabled="!canAssignRoles"
          >
            <el-option
              v-for="role in roles"
              :key="role.code"
              :label="role.name"
              :value="role.code"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="部门">
          <el-select v-model="form.deptIds" multiple class="full">
            <el-option
              v-for="dept in flatDepts"
              :key="dept.id"
              :label="dept.label"
              :value="dept.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="职级">
          <el-select v-model="form.rankId" clearable class="full">
            <el-option
              v-for="rank in rankChoices"
              :key="rank.id"
              :label="rank.label"
              :value="rank.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="岗位">
          <el-select v-model="form.postIds" multiple class="full">
            <el-option
              v-for="post in postChoices"
              :key="post.id"
              :label="post.label"
              :value="post.id"
            />
          </el-select>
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
import { deptApi, postApi, rankApi, roleApi, userApi } from '../../api/rbac'
import type {
  DeptNode,
  ReferenceOption,
  RoleItem,
  UserItem,
} from '../../api/types'
import { useAuthStore } from '../../stores/auth'
import { withDisabledChoices } from '../../utils/reference'
import { flattenDepts } from '../../utils/tree'

const auth = useAuthStore()
const loading = ref(false)
const saving = ref(false)
const users = ref<UserItem[]>([])
const roles = ref<RoleItem[]>([])
const depts = ref<DeptNode[]>([])
const rankOptions = ref<ReferenceOption[]>([])
const postOptions = ref<ReferenceOption[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const statusFilter = ref<number | undefined>()
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)

const form = reactive({
  username: '',
  password: '',
  nickname: '',
  email: '',
  phone: '',
  roles: [] as string[],
  deptIds: [] as number[],
  rankId: undefined as number | undefined,
  postIds: [] as number[],
})

const flatDepts = computed(() => flattenDepts(depts.value))

const rankChoices = computed(() => {
  const choices = rankOptions.value.map((rank) => ({
    id: rank.id,
    label: `${rank.name}（${rank.code}）`,
  }))
  const current = users.value.find((user) => user.id === editingId.value)
  const held = current?.rankId
    ? [
        {
          id: current.rankId,
          label: current.rankName || String(current.rankId),
        },
      ]
    : []
  return withDisabledChoices(choices, held)
})

const postChoices = computed(() => {
  const choices = postOptions.value.map((post) => ({
    id: post.id,
    label: `${post.name}（${post.code}）`,
  }))
  const current = users.value.find((user) => user.id === editingId.value)
  const held = (current?.posts ?? []).map((post) => ({
    id: post.id,
    label: post.name,
  }))
  return withDisabledChoices(choices, held)
})
const canAssignRoles = computed(() => auth.roles.includes('super_admin'))

onMounted(async () => {
  await Promise.all([loadOptions(), load()])
})

async function loadOptions() {
  const tasks: Promise<void>[] = []
  if (auth.hasPermission('role:list')) {
    tasks.push(
      roleApi.list({ page: 1, pageSize: 100 }).then((data) => {
        roles.value = data.list
      })
    )
  }
  if (auth.hasPermission('dept:list')) {
    tasks.push(
      deptApi.tree().then((data) => {
        depts.value = data.list
      })
    )
  }
  tasks.push(
    rankApi.options().then((data) => {
      rankOptions.value = data.list
    })
  )
  tasks.push(
    postApi.options().then((data) => {
      postOptions.value = data.list
    })
  )
  await Promise.all(tasks)
}

async function load() {
  loading.value = true
  try {
    const data = await userApi.list({
      keyword: keyword.value,
      status: statusFilter.value,
      page: page.value,
      pageSize: pageSize.value,
    })
    users.value = data.list
    total.value = data.total
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function deptNames(ids: number[]) {
  const map = new Map(
    flatDepts.value.map((dept) => [dept.id, dept.label.trim()])
  )
  return ids.map((id) => map.get(id) ?? id).join('、')
}

function postNames(row: UserItem) {
  return row.posts?.map((post) => post.name).join('、') ?? ''
}

function resetForm() {
  form.username = ''
  form.password = ''
  form.nickname = ''
  form.email = ''
  form.phone = ''
  form.roles = []
  form.deptIds = []
  form.rankId = undefined
  form.postIds = []
  editingId.value = null
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
}

function openEdit(row: UserItem) {
  resetForm()
  editingId.value = row.id
  form.username = row.username
  form.nickname = row.nickname
  form.email = row.email
  form.phone = row.phone
  form.roles = [...row.roles]
  form.deptIds = [...row.deptIds]
  form.rankId = row.rankId || undefined
  form.postIds = [...row.postIds]
  dialogVisible.value = true
}

async function save() {
  saving.value = true
  try {
    if (editingId.value) {
      await userApi.update(editingId.value, {
        nickname: form.nickname,
        email: form.email,
        phone: form.phone,
        rankId: form.rankId ?? 0,
        postIds: form.postIds,
      })
      if (canAssignRoles.value) {
        await userApi.setRoles(editingId.value, form.roles)
      }
      await userApi.setDepts(editingId.value, form.deptIds)
    } else {
      await userApi.create({
        username: form.username,
        password: form.password,
        nickname: form.nickname,
        email: form.email,
        phone: form.phone,
        roles: canAssignRoles.value ? form.roles : [],
        deptIds: form.deptIds,
        rankId: form.rankId ?? 0,
        postIds: form.postIds,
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

async function toggleStatus(row: UserItem, value: boolean) {
  try {
    await userApi.setStatus(row.id, value ? 1 : 0)
    row.status = value ? 1 : 0
    ElMessage.success('状态已更新')
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '更新失败')
  }
}

async function resetPassword(row: UserItem) {
  try {
    const { value } = await ElMessageBox.prompt(
      '请输入新的临时密码（至少 12 位）',
      '重置密码',
      {
        inputType: 'password',
        inputValidator: (input) => (input?.length ?? 0) >= 12 || '至少 12 位',
      }
    )
    await userApi.resetPassword(row.id, value)
    ElMessage.success('密码已重置，用户下次登录需改密')
  } catch (e) {
    if (e instanceof Error) {
      ElMessage.error(e.message)
    }
  }
}

async function remove(row: UserItem) {
  try {
    await ElMessageBox.confirm(`确认删除用户 ${row.username}？`, '删除用户', {
      type: 'warning',
    })
    await userApi.remove(row.id)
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
.status {
  width: 120px;
}
.tag {
  margin-right: 4px;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
.full {
  width: 100%;
}
</style>
