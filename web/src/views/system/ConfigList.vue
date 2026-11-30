<template>
  <div>
    <el-card>
      <div class="toolbar">
        <el-input
          v-model="keyword"
          placeholder="参数键或名称"
          clearable
          class="search"
          @keyup.enter="load"
        />
        <el-input
          v-model="group"
          placeholder="分组"
          clearable
          class="group"
          @keyup.enter="load"
        />
        <el-button @click="load">查询</el-button>
        <el-button
          v-permission="'config:create'"
          type="primary"
          @click="openCreate"
          >新增参数</el-button
        >
      </div>

      <el-table v-loading="loading" :data="rows" stripe>
        <el-table-column prop="key" label="参数键" width="220" />
        <el-table-column prop="name" label="名称" min-width="160" />
        <el-table-column
          prop="value"
          label="值"
          min-width="200"
          show-overflow-tooltip
        />
        <el-table-column label="类型" width="90">
          <template #default="{ row }">
            <el-tag>{{ typeLabel(row.valueType) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="group" label="分组" width="120" />
        <el-table-column label="标记" width="140">
          <template #default="{ row }">
            <el-tag v-if="row.builtin" type="warning" class="tag">内置</el-tag>
            <el-tag v-if="row.public" type="success" class="tag">公开</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button
              v-permission="'config:update'"
              link
              type="primary"
              @click="openEdit(row)"
              >编辑</el-button
            >
            <el-button
              v-if="!row.builtin"
              v-permission="'config:delete'"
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
      :title="editingId ? '编辑参数' : '新增参数'"
      width="560px"
    >
      <el-form :model="form" label-width="90px">
        <el-form-item label="参数键">
          <el-input v-model="form.key" :disabled="Boolean(editingId)" />
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="类型">
          <el-select
            v-model="form.valueType"
            :disabled="Boolean(editingId)"
            class="full"
          >
            <el-option label="字符串" value="string" />
            <el-option label="整数" value="int" />
            <el-option label="布尔" value="bool" />
            <el-option label="JSON" value="json" />
          </el-select>
        </el-form-item>
        <el-form-item label="值">
          <el-select
            v-if="form.valueType === 'bool'"
            v-model="form.value"
            class="full"
          >
            <el-option label="true" value="true" />
            <el-option label="false" value="false" />
          </el-select>
          <el-input
            v-else-if="form.valueType === 'json'"
            v-model="form.value"
            type="textarea"
            :rows="4"
          />
          <el-input v-else v-model="form.value" />
        </el-form-item>
        <el-form-item label="分组">
          <el-input v-model="form.group" />
        </el-form-item>
        <el-form-item label="公开">
          <el-switch v-model="form.public" />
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
import { configApi } from '../../api/rbac'
import type { ConfigItem } from '../../api/types'

const types: Record<string, string> = {
  string: '字符串',
  int: '整数',
  bool: '布尔',
  json: 'JSON',
}

const loading = ref(false)
const saving = ref(false)
const rows = ref<ConfigItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const group = ref('')
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)

const form = reactive({
  key: '',
  name: '',
  value: '',
  valueType: 'string',
  group: 'default',
  remark: '',
  public: false,
})

onMounted(load)

function typeLabel(type: string) {
  return types[type] ?? type
}

async function load() {
  loading.value = true
  try {
    const data = await configApi.list({
      keyword: keyword.value,
      group: group.value,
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
  form.key = ''
  form.name = ''
  form.value = ''
  form.valueType = 'string'
  form.group = 'default'
  form.remark = ''
  form.public = false
  editingId.value = null
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
}

function openEdit(row: ConfigItem) {
  resetForm()
  editingId.value = row.id
  form.key = row.key
  form.name = row.name
  form.value = row.value
  form.valueType = row.valueType
  form.group = row.group
  form.remark = row.remark
  form.public = row.public
  dialogVisible.value = true
}

async function save() {
  if (!form.name || (!editingId.value && !form.key)) {
    ElMessage.warning('请填写参数键和名称')
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await configApi.update(editingId.value, {
        name: form.name,
        value: form.value,
        group: form.group,
        remark: form.remark,
        public: form.public,
      })
    } else {
      await configApi.create({ ...form })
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

async function remove(row: ConfigItem) {
  try {
    await ElMessageBox.confirm(`确认删除参数 ${row.key}？`, '删除参数', {
      type: 'warning',
    })
    await configApi.remove(row.id)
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
.group {
  width: 140px;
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
