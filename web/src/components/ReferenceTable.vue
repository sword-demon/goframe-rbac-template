<template>
  <div>
    <el-card>
      <div class="toolbar">
        <el-input
          v-model="keyword"
          :placeholder="`${title}编码或名称`"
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
          v-permission="`${permission}:create`"
          type="primary"
          @click="openCreate"
          >新增{{ title }}</el-button
        >
      </div>

      <el-table v-loading="loading" :data="rows" stripe>
        <el-table-column prop="code" label="编码" width="180" />
        <el-table-column prop="name" label="名称" min-width="160" />
        <el-table-column prop="sort" label="排序" width="90" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'">{{
              row.status === 1 ? '启用' : '禁用'
            }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="180" />
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button
              v-permission="`${permission}:update`"
              link
              type="primary"
              @click="openEdit(row)"
              >编辑</el-button
            >
            <el-button
              v-permission="`${permission}:delete`"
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
      :title="editingId ? `编辑${title}` : `新增${title}`"
      width="520px"
    >
      <el-form :model="form" label-width="90px">
        <el-form-item label="编码">
          <el-input v-model="form.code" :disabled="Boolean(editingId)" />
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch
            v-model="form.status"
            :active-value="1"
            :inactive-value="0"
          />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" :rows="2" />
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
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { ReferenceApi, ReferenceRow } from './reference-types'

const props = defineProps<{
  title: string
  permission: string
  api: ReferenceApi
}>()

const loading = ref(false)
const saving = ref(false)
const rows = ref<ReferenceRow[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const statusFilter = ref<number | undefined>()
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)

const form = reactive({
  code: '',
  name: '',
  sort: 0,
  status: 1,
  remark: '',
})

onMounted(load)

async function load() {
  loading.value = true
  try {
    const data = await props.api.list({
      keyword: keyword.value,
      status: statusFilter.value,
      page: page.value,
      pageSize: pageSize.value,
    })
    rows.value = data.list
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
  form.sort = 0
  form.status = 1
  form.remark = ''
  editingId.value = null
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
}

function openEdit(row: ReferenceRow) {
  resetForm()
  editingId.value = row.id
  form.code = row.code
  form.name = row.name
  form.sort = row.sort
  form.status = row.status
  form.remark = row.remark
  dialogVisible.value = true
}

async function save() {
  if (!form.name || (!editingId.value && !form.code)) {
    ElMessage.warning('请填写编码和名称')
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await props.api.update(editingId.value, {
        name: form.name,
        sort: form.sort,
        status: form.status,
        remark: form.remark,
      })
    } else {
      await props.api.create({ ...form })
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

async function remove(row: ReferenceRow) {
  try {
    await ElMessageBox.confirm(`确认删除${props.title} ${row.name}？`, '删除', {
      type: 'warning',
    })
    await props.api.remove(row.id)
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
  width: 120px;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
