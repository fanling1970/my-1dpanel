<!--
  路线 A：DPanel 侧车内嵌页
  落位：frontend/src/views/dpanel/index.vue

  设计要点：
  1. 用 iframe 内嵌独立运行的 dpanel:lite，1Panel 自身零业务代码改动；
  2. dpanel 与 1Panel 账号体系独立，首次需在 iframe 内登录一次（浏览器会记住会话）；
  3. 地址默认取「当前访问主机的 8807 端口」，可用 localStorage.dpanelUrl 覆盖，
     便于后续把 dpanel 放到反代/子域名/别的机器上。
-->
<template>
  <div class="dpanel-wrap">
    <div class="dpanel-toolbar">
      <span class="dpanel-tip">
        DPanel（容器管理）
        <em v-if="!loaded">加载中…</em>
      </span>
      <span class="dpanel-actions">
        <button type="button" @click="reload">刷新</button>
        <button type="button" @click="openBlank">新窗口打开</button>
      </span>
    </div>
    <iframe
      ref="frameRef"
      class="dpanel-frame"
      :src="url"
      referrerpolicy="no-referrer"
      allow="clipboard-read; clipboard-write"
      @load="loaded = true"
    ></iframe>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';

const loaded = ref(false);
const frameRef = ref<HTMLIFrameElement | null>(null);
const nonce = ref(0);

const url = computed(() => {
  const override = localStorage.getItem('dpanelUrl');
  if (override) {
    return override;
  }
  // 默认：同主机的 8807 端口（与 deploy/docker-compose.dpanel.yml 的映射保持一致）
  const { protocol, hostname } = window.location;
  return `${protocol}//${hostname}:8807/`;
});

const reload = () => {
  loaded.value = false;
  nonce.value += 1;
  if (frameRef.value) {
    // 加时间戳强制重载，避免浏览器缓存整个 iframe
    frameRef.value.src = `${url.value}${url.value.includes('?') ? '&' : '?'}_t=${Date.now()}`;
  }
};

const openBlank = () => {
  window.open(url.value, '_blank', 'noopener');
};
</script>

<style scoped>
.dpanel-wrap {
  display: flex;
  flex-direction: column;
  height: calc(100vh - 40px);
  background: var(--el-bg-color, #fff);
}
.dpanel-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 12px;
  border-bottom: 1px solid var(--el-border-color-lighter, #ebeef5);
  font-size: 12px;
  color: var(--el-text-color-regular, #606266);
}
.dpanel-tip em {
  color: var(--el-color-warning, #e6a23c);
  font-style: normal;
  margin-left: 6px;
}
.dpanel-actions button {
  margin-left: 8px;
  padding: 3px 10px;
  font-size: 12px;
  cursor: pointer;
  border: 1px solid var(--el-border-color, #dcdfe6);
  border-radius: 3px;
  background: transparent;
  color: inherit;
}
.dpanel-actions button:hover {
  border-color: var(--el-color-primary, #409eff);
  color: var(--el-color-primary, #409eff);
}
.dpanel-frame {
  flex: 1;
  width: 100%;
  border: 0;
}
</style>
