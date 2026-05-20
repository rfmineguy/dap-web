import {createApp} from "vue";
import {createPinia} from "pinia"
import App from "./App.vue";
import Tab from "./Tab.vue";
import CodeTab from "./CodeTab.vue";
import DefaultPanel from "./DefaultPanel.vue";
import BreakpointsPanel from "./BreakpointsPanel.vue";
import WatchPanel from "./WatchPanel.vue";
import FileViewer from "./FileViewer.vue";
import ConsolePanel from "./ConsolePanel.vue";
import ControlsPanel from "./ControlsPanel.vue";
import 'dockview-core/dist/styles/dockview.css'

const vueApp = createApp(App);
vueApp.use(createPinia())
vueApp.component("defaultTab", Tab);
vueApp.component("codeTab", CodeTab);
vueApp.component("defaultPanel", DefaultPanel);
vueApp.component("breakpoints_panel", BreakpointsPanel);
vueApp.component("watch_panel", WatchPanel);
vueApp.component("file_view_panel", FileViewer);
vueApp.component("console_panel", ConsolePanel);
vueApp.component("controls_panel", ControlsPanel);
vueApp.mount("body");
