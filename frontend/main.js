import Vue from "vue";
import App from "./App.vue";

// Vue2 模式（Uni-app 默认）
// 如果你后续明确用 Vue3 + Vite，我们再把入口与依赖调整为 Vue3 版本，并引入 uview-plus

const app = new Vue({
  ...App
});
app.$mount();
