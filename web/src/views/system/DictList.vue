<template>
  <div class="dict-layout">
    <el-card class="types">
      <div class="toolbar">
        <el-input
          v-model="keyword"
          placeholder="编码或名称"
          clearable
          class="search"
          @keyup.enter="loadTypes"
        />
        <el-button @click="loadTypes">查询</el-button>
        <el-button
          v-permission="'dict:create'"
          type="primary"
          @click="openCreateType"
          >新增类型</el-button
        >
      </div>
      <el-table
        v-loading="loadingTypes"
        :data="types"
        highlight-current-row
        @current-change="selectType"
      >
        <el-table-column prop="code" label="编码" width="150" />
        <el-table-column prop="name" label="名称" min-width="110" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'">{{
              row.status === 1 ? '启用' : '禁用'
            }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120">
          <template #default="{ row }">
            <el-button
              v-permission="'dict:update'"
              link
              type="primary"
              @click.stop="openEditType(row)"
              >编辑</el-button
            >
            <el-button
              v-permission="'dict:delete'"
              link
              type="danger"
              @click.stop="removeType(row)"
              >删除</el-button
            >
          </template>
        </el-table-column>
      </el-table>
      <el-pagination
        v-model:current-page="typePage"
        v-model:page-size="typePageSize"
        class="pager"
        :total="typeTotal"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, prev, pager, next"
        @current-change="loadTypes"
        @size-change="loadTypes"
      />
    </el-card>

    <el-card class="items">
      <div class="toolbar">
        <span class="title">
          {{
            selectedType
              ? `${selectedType.name}（${selectedType.code}）`
              : '请选择字典类型'
          }}
        </span>
        <el-button
          v-permission="'dict:create'"
          type="primary"
          :disabled="!selectedType"
          @click="openCreateItem"
          >新增字典项</el-button
        >
      </div>
      <el-table v-loading="loadingItems" :data="items" stripe>
        <el-table-column prop="label" label="标签" min-width="120" />
        <el-table-column prop="value" label="值" min-width="120" />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="标签色" width="100">
          <template #default="{ row }">
            <el-tag
              v-if="row.tagColor"
              :color="row.tagColor"
              class="color-tag"
              >{{ row.tagColor }}</el-tag
            >
          </template>
        </el-table-column>
        <el-table-column label="默认" width="70">
          <template #default="{ row }">{{
            row.isDefault ? '是' : '否'
          }}</template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'">{{
              row.status === 1 ? '启用' : '禁用'
            }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="130" fixed="right">
          <template #default="{ row }">
            <el-button
              v-permission="'dict:update'"
              link
              type="primary"
              @click="openEditItem(row)"
              >编辑</el-button
            >
            <el-button
              v-permission="'dict:delete'"
              link
              type="danger"
              @click="removeItem(row)"
              >删除</el-button
            >
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog
      v-model="typeDialog"
      :title="editingTypeId ? '编辑字典类型' : '新增字典类型'"
      width="520px"
    >
      <el-form :model="typeForm" label-width="90px">
        <el-form-item label="编码">
          <el-input
            v-model="typeForm.code"
            :disabled="Boolean(editingTypeId)"
          />
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="typeForm.name" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch
            v-model="typeForm.status"
            :active-value="1"
            :inactive-value="0"
          />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="typeForm.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="typeDialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveType"
          >保存</el-button
        >
      </template>
    </el-dialog>

    <el-dialog
      v-model="itemDialog"
      :title="editingItemId ? '编辑字典项' : '新增字典项'"
      width="520px"
    >
      <el-form :model="itemForm" label-width="90px">
        <el-form-item label="标签">
          <el-input v-model="itemForm.label" />
        </el-form-item>
        <el-form-item label="值">
          <el-input
            v-model="itemForm.value"
            :disabled="Boolean(editingItemId)"
          />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="itemForm.sort" :min="0" />
        </el-form-item>
        <el-form-item label="标签色">
          <el-input v-model="itemForm.tagColor" placeholder="#67C23A" />
        </el-form-item>
        <el-form-item label="默认项">
          <el-switch v-model="itemForm.isDefault" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch
            v-model="itemForm.status"
            :active-value="1"
            :inactive-value="0"
          />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="itemForm.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="itemDialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveItem"
          >保存</el-button
        >
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { dictApi } from '../../api/rbac'
import type { DictItem, DictTypeItem } from '../../api/types'

const loadingTypes = ref(false)
const loadingItems = ref(false)
const saving = ref(false)
const types = ref<DictTypeItem[]>([])
const items = ref<DictItem[]>([])
const typeTotal = ref(0)
const typePage = ref(1)
const typePageSize = ref(20)
const keyword = ref('')
const selectedType = ref<DictTypeItem | null>(null)

const typeDialog = ref(false)
const editingTypeId = ref<number | null>(null)
const typeForm = reactive({ code: '', name: '', status: 1, remark: '' })

const itemDialog = ref(false)
const editingItemId = ref<number | null>(null)
const itemForm = reactive({
  label: '',
  value: '',
  sort: 0,
  tagColor: '',
  isDefault: false,
  status: 1,
  remark: '',
})

onMounted(loadTypes)

async function loadTypes() {
  loadingTypes.value = true
  try {
    const data = await dictApi.list({
      keyword: keyword.value,
      page: typePage.value,
      pageSize: typePageSize.value,
    })
    types.value = data.list
    typeTotal.value = data.total
    if (!selectedType.value && types.value.length) {
      await selectType(types.value[0])
    } else if (selectedType.value) {
      const current = types.value.find(
        (item) => item.id === selectedType.value?.id
      )
      if (current) {
        selectedType.value = current
      }
    }
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loadingTypes.value = false
  }
}

async function selectType(row: DictTypeItem | null) {
  selectedType.value = row
  items.value = []
  if (!row) {
    return
  }
  loadingItems.value = true
  try {
    const data = await dictApi.items(row.id)
    items.value = data.list
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '加载字典项失败')
  } finally {
    loadingItems.value = false
  }
}

function openCreateType() {
  editingTypeId.value = null
  typeForm.code = ''
  typeForm.name = ''
  typeForm.status = 1
  typeForm.remark = ''
  typeDialog.value = true
}

function openEditType(row: DictTypeItem) {
  editingTypeId.value = row.id
  typeForm.code = row.code
  typeForm.name = row.name
  typeForm.status = row.status
  typeForm.remark = row.remark
  typeDialog.value = true
}

async function saveType() {
  if (!typeForm.name || (!editingTypeId.value && !typeForm.code)) {
    ElMessage.warning('请填写编码和名称')
    return
  }
  saving.value = true
  try {
    if (editingTypeId.value) {
      await dictApi.update(editingTypeId.value, {
        name: typeForm.name,
        status: typeForm.status,
        remark: typeForm.remark,
      })
    } else {
      const created = await dictApi.create({ ...typeForm })
      typePage.value = 1
      await loadTypes()
      const target = types.value.find((item) => item.id === created.id)
      if (target) {
        await selectType(target)
      }
    }
    ElMessage.success('保存成功')
    typeDialog.value = false
    await loadTypes()
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    saving.value = false
  }
}

async function removeType(row: DictTypeItem) {
  try {
    await ElMessageBox.confirm(`确认删除字典类型 ${row.name}？`, '删除类型', {
      type: 'warning',
    })
    await dictApi.remove(row.id)
    if (selectedType.value?.id === row.id) {
      selectedType.value = null
      items.value = []
    }
    ElMessage.success('已删除')
    await loadTypes()
  } catch (e) {
    if (e instanceof Error) {
      ElMessage.error(e.message)
    }
  }
}

function openCreateItem() {
  editingItemId.value = null
  itemForm.label = ''
  itemForm.value = ''
  itemForm.sort = 0
  itemForm.tagColor = ''
  itemForm.isDefault = false
  itemForm.status = 1
  itemForm.remark = ''
  itemDialog.value = true
}

function openEditItem(row: DictItem) {
  editingItemId.value = row.id
  itemForm.label = row.label
  itemForm.value = row.value
  itemForm.sort = row.sort
  itemForm.tagColor = row.tagColor
  itemForm.isDefault = row.isDefault
  itemForm.status = row.status
  itemForm.remark = row.remark
  itemDialog.value = true
}

async function saveItem() {
  if (!selectedType.value || !itemForm.label || !itemForm.value) {
    ElMessage.warning('请填写标签和值')
    return
  }
  saving.value = true
  try {
    if (editingItemId.value) {
      await dictApi.updateItem(editingItemId.value, { ...itemForm })
    } else {
      await dictApi.createItem(selectedType.value.id, { ...itemForm })
    }
    ElMessage.success('保存成功')
    itemDialog.value = false
    await selectType(selectedType.value)
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    saving.value = false
  }
}

async function removeItem(row: DictItem) {
  try {
    await ElMessageBox.confirm(`确认删除字典项 ${row.label}？`, '删除字典项', {
      type: 'warning',
    })
    await dictApi.removeItem(row.id)
    ElMessage.success('已删除')
    if (selectedType.value) {
      await selectType(selectedType.value)
    }
  } catch (e) {
    if (e instanceof Error) {
      ElMessage.error(e.message)
    }
  }
}
</script>

<style scoped>
.dict-layout {
  display: grid;
  grid-template-columns: 520px 1fr;
  gap: 16px;
  align-items: start;
}
.toolbar {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
  align-items: center;
}
.search {
  width: 150px;
}
.title {
  flex: 1;
  font-weight: 600;
}
.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
.color-tag {
  color: #fff;
}
</style>
