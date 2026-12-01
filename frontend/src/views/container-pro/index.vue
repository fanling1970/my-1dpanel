<!--
  路线 B（阶段1 原型）：容器列表 UX 重写
  落位：frontend/src/views/container-pro/index.vue

  目标：把你在 dpanel 里习惯的「一屏看到全部关键信息 + 快捷操作」搬到 1Panel 上。
  复用 1Panel 现成的后端接口，只重做前端呈现，不碰 agent 的容器 handler。

  字段已按 1Panel 真实类型定义对齐（frontend/src/api/interface/container.ts）：
    ContainerInfo   { name, state, imageName, ports: string[], cpuPercent, memoryPercent, hasLoad, ... }
    ContainerStatus { running, paused, restarting, exited, dead, containerCount, ... }
    ContainerSearch { page, pageSize, name, state, filters, orderBy, order }
    ContainerOperate{ taskID, names: string[], operation }
-->
<template>
  <div class="cp-wrap">
    <div class="cp-stat">
      <div class="cp-stat-item">
        <span class="cp-num cp-num--on">{{ status.running }}</span>
        <span class="cp-label">{{ t('containerPro.running') }}</span>
      </div>
      <div class="cp-stat-item">
        <span class="cp-num cp-num--off">{{ status.exited }}</span>
        <span class="cp-label">{{ t('containerPro.stopped') }}</span>
      </div>
      <div class="cp-stat-item">
        <span class="cp-num">{{ status.containerCount }}</span>
        <span class="cp-label">{{ t('containerPro.total') }}</span>
      </div>
      <div class="cp-spacer"></div>
      <el-input
        v-model="keyword"
        class="cp-search"
        :placeholder="t('containerPro.searchPlaceholder')"
        clearable
        @keyup.enter="onSearch"
        @clear="onSearch"
      />
      <el-select v-model="stateFilter" class="cp-filter" @change="onSearch">
        <el-option :label="t('containerPro.allState')" value="" />
        <el-option label="running" value="running" />
        <el-option label="exited" value="exited" />
        <el-option label="paused" value="paused" />
        <el-option label="restarting" value="restarting" />
        <el-option label="dead" value="dead" />
      </el-select>
      <el-button :loading="loading" @click="onSearch">{{ t('commons.button.refresh') }}</el-button>
    </div>

    <el-table
      v-loading="loading"
      :data="rows"
      height="calc(100vh - 230px)"
      size="small"
      border
      row-key="containerID"
    >
      <el-table-column prop="name" :label="t('containerPro.name')" min-width="200" show-overflow-tooltip />
      <el-table-column :label="t('containerPro.state')" width="115">
        <template #default="{ row }">
          <span class="cp-dot" :class="'cp-dot--' + row.state"></span>
          {{ row.state }}
        </template>
      </el-table-column>
      <el-table-column prop="imageName" :label="t('containerPro.image')" min-width="230" show-overflow-tooltip />
      <el-table-column :label="t('containerPro.ports')" min-width="160" show-overflow-tooltip>
        <template #default="{ row }">
          {{ (row.ports || []).join(', ') || '-' }}
        </template>
      </el-table-column>
      <el-table-column :label="t('containerPro.cpu')" width="100">
        <template #default="{ row }">
          {{ row.hasLoad ? row.cpuPercent + '%' : '-' }}
        </template>
      </el-table-column>
      <el-table-column :label="t('containerPro.memory')" width="100">
        <template #default="{ row }">
          {{ row.hasLoad ? row.memoryPercent + '%' : '-' }}
        </template>
      </el-table-column>
      <el-table-column :label="t('containerPro.actions')" width="200" fixed="right">
        <template #default="{ row }">
          <el-button
            size="small"
            :disabled="row.state === 'running'"
            @click="operate(row, 'start')"
          >
            {{ t('containerPro.start') }}
          </el-button>
          <el-button
            size="small"
            :disabled="row.state !== 'running'"
            @click="operate(row, 'stop')"
          >
            {{ t('containerPro.stop') }}
          </el-button>
          <el-button size="small" @click="operate(row, 'restart')">
            {{ t('containerPro.restart') }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { Container } from '@/api/interface/container';
import { searchContainer, loadContainerStatus, containerOperator } from '@/api/modules/container';
import { MsgSuccess } from '@/utils/message';

const { t } = useI18n();

const loading = ref(false);
const keyword = ref('');
const stateFilter = ref('');

const rows = ref<Container.ContainerInfo[]>([]);
const status = ref<Container.ContainerStatus>({
  created: 0,
  running: 0,
  paused: 0,
  restarting: 0,
  removing: 0,
  exited: 0,
  dead: 0,
  containerCount: 0,
  composeCount: 0,
  composeTemplateCount: 0,
  imageCount: 0,
  networkCount: 0,
  volumeCount: 0,
  repoCount: 0,
  containerUsage: 0,
  containerReclaimable: 0,
  imageUsage: 0,
  imageReclaimable: 0,
  volumeUsage: 0,
  volumeReclaimable: 0,
  buildCacheUsage: 0,
  buildCacheReclaimable: 0,
});

const onSearch = async () => {
  loading.value = true;
  try {
    const params: Container.ContainerSearch = {
      page: 1,
      pageSize: 100,
      name: keyword.value,
      state: stateFilter.value,
      filters: '',
      orderBy: 'name',
      order: 'ascending',
    };
    const res = await searchContainer(params);
    rows.value = res?.items ?? [];
  } finally {
    loading.value = false;
  }
};

const loadStatus = async () => {
  try {
    const s = await loadContainerStatus();
    if (s) {
      status.value = s;
    }
  } catch {
    // 状态条失败不阻塞列表
  }
};

const operate = async (row: Container.ContainerInfo, operation: string) => {
  const params: Container.ContainerOperate = {
    names: [row.name],
    operation,
    taskID: String(Date.now()),
  };
  loading.value = true;
  try {
    await containerOperator(params);
    MsgSuccess(t('commons.msg.operationSuccess'));
  } finally {
    loading.value = false;
  }
  await Promise.all([onSearch(), loadStatus()]);
};

onMounted(async () => {
  await Promise.all([onSearch(), loadStatus()]);
});
</script>

<style scoped>
.cp-wrap {
  padding: 12px;
}
.cp-stat {
  display: flex;
  align-items: center;
  gap: 20px;
  margin-bottom: 10px;
}
.cp-stat-item {
  display: flex;
  flex-direction: column;
  line-height: 1.2;
}
.cp-num {
  font-size: 20px;
  font-weight: 600;
}
.cp-num--on {
  color: #67c23a;
}
.cp-num--off {
  color: #f56c6c;
}
.cp-label {
  font-size: 12px;
  color: var(--el-text-color-secondary, #909399);
}
.cp-spacer {
  flex: 1;
}
.cp-search {
  width: 200px;
}
.cp-filter {
  width: 130px;
}
.cp-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-right: 6px;
  background: #c0c4cc;
}
.cp-dot--running {
  background: #67c23a;
}
.cp-dot--exited {
  background: #f56c6c;
}
.cp-dot--paused {
  background: #e6a23c;
}
.cp-dot--dead {
  background: #909399;
}
</style>
