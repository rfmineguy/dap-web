<script setup lang="ts">
  import { computed } from 'vue'
  import { useFilesStore } from '@/stores/files'
  const props = defineProps<{ params: { fileId: string } }>()
  const store = useFilesStore()

  const file = computed(() => {
    return store.files[props.params.params.fileId]
  })

  function updateContent(e: Event) {
    store.setContent(
      props.params.fileId,
      (e.target as HTMLTextAreaElement).value
    )
  }
</script>

<template>
  <span>{{ file.filename }}</span>
</template>

<style scoped>

</style>
