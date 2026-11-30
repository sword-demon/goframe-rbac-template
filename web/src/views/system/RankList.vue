<template>
  <ReferenceTable title="职级" permission="rank" :api="rankApi" />
</template>

<script setup lang="ts">
import ReferenceTable from '../../components/ReferenceTable.vue'
import { rankApi } from '../../api/rbac'
</script>
