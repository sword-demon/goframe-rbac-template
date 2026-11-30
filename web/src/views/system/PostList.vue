<template>
  <ReferenceTable title="岗位" permission="post" :api="postApi" />
</template>

<script setup lang="ts">
import ReferenceTable from '../../components/ReferenceTable.vue'
import { postApi } from '../../api/rbac'
</script>
