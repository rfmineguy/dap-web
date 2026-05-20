<script setup lang="ts">
  import { computed } from 'vue'
  import { useFilesStore } from '@/stores/files'
  const props = defineProps<{ params: { fileId: string } }>()

  function updateContent(e: Event) {
    store.setContent(
      props.params.fileId,
      (e.target as HTMLTextAreaElement).value
    )
  }
</script>

<template>
  <span>{{ props.params.params.title }}</span>
</template>

<style scoped>

</style>
