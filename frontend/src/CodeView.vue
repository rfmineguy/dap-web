<script setup lang="ts">
const props = defineProps<{
  params: {
    filename: string
    content: string
  }
}>()
</script>

<template>
  <div class="editor">
    <h3>{{ props.params.filename }}</h3>
    <textarea v-model="props.params.content" />
  </div>
</template>
