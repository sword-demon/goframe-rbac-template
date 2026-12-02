<template>
  <div>
    <el-card>
      <div class="toolbar">
        <el-input v-model="filters.name" placeholder="合同名称" clearable class="search" @keyup.enter="load" />
        <el-select v-model="filters.status" placeholder="状态" clearable class="status">
          <el-option label="启用" :value="1" />
          <el-option label="禁用" :value="0" />
        </el-select>
        <el-button @click="load">查询</el-button>
        <el-button v-permission="'contract:create'" type="primary" @click="openCreate">新增合同</el-button>
      </div>

      <el-table v-loading="loading" :data="rows" stripe>
        <el-table-column prop="name" label="合同名称" min-width="140" />
        <el-table-column prop="counterparty" label="对方单位" min-width="140" />
        <el-table-column prop="amount" label="金额" min-width="140" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" v-text="row.status === 1 ? '启用' : '禁用'" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'contract:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'contract:delete'" link type="danger" @click="remove(row)">删除</el-button>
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

    <el-dialog v-model="dialogVisible" :title="editingId ? `编辑合同` : `新增合同`" width="900px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item label="合同名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="对方单位" prop="counterparty">
          <el-input v-model="form.counterparty" />
        </el-form-item>
        <el-form-item label="金额" prop="amount">
          <el-input-number v-model="form.amount" :min="0" />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
        <el-tabs class="details">
          <el-tab-pane label="合同明细">
            <el-button size="small" @click="addContractItem">添加合同明细</el-button>
            <el-table :data="form.contractItem" size="small" class="detail-table">
              <el-table-column label="名称" min-width="150">
                <template #default="{ row }">
                  <el-input v-model="row.name" />
                </template>
              </el-table-column>
              <el-table-column label="数量" min-width="120">
                <template #default="{ row }">
                  <el-input-number v-model="row.qty" :min="0" />
                </template>
              </el-table-column>
              <el-table-column label="单价" min-width="120">
                <template #default="{ row }">
                  <el-input-number v-model="row.price" :min="0" />
                </template>
              </el-table-column>
              <el-table-column label="排序" min-width="120">
                <template #default="{ row }">
                  <el-input-number v-model="row.sort" :min="0" />
                </template>
              </el-table-column>
              <el-table-column label="操作" width="80" fixed="right">
                <template #default="{ $index }">
                  <el-button link type="danger" @click="removeContractItem($index)">移除</el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-tab-pane>
          <el-tab-pane label="合同附件">
            <el-button size="small" @click="addContractAttachment">添加合同附件</el-button>
            <el-table :data="form.contractAttachment" size="small" class="detail-table">
              <el-table-column label="文件名" min-width="150">
                <template #default="{ row }">
                  <el-input v-model="row.fileName" />
                </template>
              </el-table-column>
              <el-table-column label="联系电话" min-width="150">
                <template #default="{ row }">
                  <el-input v-model="row.phone" placeholder="留空保持不变" />
                </template>
              </el-table-column>
              <el-table-column label="操作" width="80" fixed="right">
                <template #default="{ $index }">
                  <el-button link type="danger" @click="removeContractAttachment($index)">移除</el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-tab-pane>
        </el-tabs>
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
import { contractApi, type ContractItem, type ContractItemItem, type ContractAttachmentItem } from '../../../api/generated/contract'

interface FormModel {
  name: string
  counterparty: string
  amount: number
  status: number
  contractItem: ContractItemItem[]
  contractAttachment: ContractAttachmentItem[]
}

interface Filters {
  name: string
  status?: number
}

const loading = ref(false)
const saving = ref(false)
const rows = ref<ContractItem[]>([])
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

function defaultForm(): FormModel {
  return {
    name: '',
    counterparty: '',
    amount: 0,
    status: 1,
    contractItem: [],
    contractAttachment: [],
  }
}

const form = reactive<FormModel>(defaultForm())
const rules: FormRules = {
  name: [{ required: true, message: '请输入合同名称', trigger: 'blur' }],
  counterparty: [{ max: 64, message: '对方单位最多64个字符', trigger: 'blur' }],
}
onMounted(load)

async function load() {
  loading.value = true
  try {
    const data = await contractApi.list({ ...filters, page: page.value, pageSize: pageSize.value })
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

function openEdit(row: ContractItem) {
  resetForm()
  editingId.value = row.id
  form.name = row.name
  form.counterparty = row.counterparty
  form.amount = row.amount
  form.status = row.status
  form.contractItem = (row.contractItem ?? []).map((item) => ({ ...item }))
  form.contractAttachment = (row.contractAttachment ?? []).map((item) => ({ ...item }))
  dialogVisible.value = true
}
function addContractItem() {
  form.contractItem.push({
    id: 0,
    name: '',
    qty: 1,
    price: 0,
    sort: 0,
  })
}

function removeContractItem(index: number) {
  form.contractItem.splice(index, 1)
}
function addContractAttachment() {
  form.contractAttachment.push({
    id: 0,
    fileName: '',
    phone: '',
  })
}

function removeContractAttachment(index: number) {
  form.contractAttachment.splice(index, 1)
}

async function save() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) {
    return
  }
  saving.value = true
  try {
    if (editingId.value) {
      await contractApi.update(editingId.value, { ...form })
    } else {
      await contractApi.create({ ...form })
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

async function remove(row: ContractItem) {
  try {
    await ElMessageBox.confirm(`确认删除该合同？`, '删除', { type: 'warning' })
    await contractApi.remove(row.id)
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
.details {
  margin-top: 16px;
}
.detail-table {
  margin-top: 8px;
}
</style>
