<script setup lang="ts">

import {DockviewReadyEvent, DockviewVue, themeVisualStudio} from "dockview-vue";

const onReady = (event: DockviewReadyEvent) => {

  event.api.addPanel({
    id: "panel_1",
    component: "defaultPanel",
    tabComponent: "defaultTab",
  });

  event.api.addPanel({
    id: "panel_2",
    component: "defaultPanel",
    tabComponent: "defaultTab",
  });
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
