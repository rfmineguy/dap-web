import {createApp} from "vue";
import App from "./App.vue";
import Tab from "./Tab.vue";
import Panel from "./Panel.vue";
import 'dockview-core/dist/styles/dockview.css'

const vueApp = createApp(App);
vueApp.component("defaultTab", Tab);
vueApp.component("defaultPanel", Panel);
vueApp.mount("body");
