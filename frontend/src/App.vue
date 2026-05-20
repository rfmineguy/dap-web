<script setup lang="ts">

import {DockviewReadyEvent, DockviewVue, themeVisualStudio} from "dockview-vue";
import { useFilesStore } from '@/stores/files'

useFilesStore().openFile({
  id: "hello",
  filename: "main.ts",
  content: "",
})

const onReady = (event: DockviewReadyEvent) => {
  let timeout
  event.api.onDidLayoutChange(() => {
    clearTimeout(timeout)
    timeout = setTimeout(() => {
      const layout = event.api.toJSON()
      localStorage.setItem("my_layout", JSON.stringify(layout))
    }, 200)
  })

  const saved = localStorage.getItem("my_layout")
  if (saved) {
    event.api.fromJSON(JSON.parse(saved))
    return
  }

  event.api.addPanel({
    id: "panel_1",
    component: "defaultPanel",
    tabComponent: "codeTab",
    params: {
      fileId: 'hello'
    }
  });

  event.api.addPanel({
    id: "panel_2",
    component: "defaultPanel",
    tabComponent: "codeTab",
    params: {
      fileId: 'hello'
    }
  });

  event.api.addPanel({
    id: "panel_3",
    component: "breakpoints_panel",
    tabComponent: "defaultTab",
    params: {
      title: 'Breakpoints'
    }
  })

  event.api.addPanel({
    id: "panel_4",
    component: "file_view_panel",
    tabComponent: "defaultTab",
    params: {
      title: 'File View'
    }
  })

  event.api.addPanel({
    id: "panel_5",
    component: "watch_panel",
    tabComponent: "defaultTab",
    params: {
      title: 'Watch'
    }
  })

  event.api.addPanel({
    id: "panel_6",
    component: "console_panel",
    tabComponent: "defaultTab",
    params: {
      title: 'Console'
    }
  })

  event.api.addPanel({
    id: "panel_7",
    component: "controls_panel",
    tabComponent: "defaultTab",
    params: {
      title: 'Controls'
    }
  })
};


</script>

<template>
  <DockviewVue
      style="width:100%;height:100vh"
      :theme="themeVisualStudio"
      @ready="onReady"
  >
  </DockviewVue>
</template>

<style scoped>

</style>
