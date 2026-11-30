<template>
    <div v-loading="loading">
        <docker-status v-model:isActive="isActive" v-model:isExist="isExist" @search="search" />

        <LayoutContent :title="$t('menu.container', 2)" v-if="isExist" :class="{ mask: !isActive }">
            <template #title>
                <div class="dp-page">
                    <div class="dp-breadcrumb">
                        <span>{{ $t('menu.container', 2) }}</span>
                        <span class="dp-breadcrumb-sep">/</span>
                        <span class="dp-breadcrumb-current">容器列表</span>
                    </div>
                    <div class="dp-header">
                        <div class="dp-title">容器列表</div>
                        <div class="dp-header-actions">
                            <el-button v-permission type="primary" @click="onContainerOperate('')">
                                创建容器
                            </el-button>
                            <el-button v-permission @click="onCommandCreate">通过命令创建</el-button>
                            <el-button v-permission @click="onImportCreate()">
                                {{ $t('commons.button.import') }}
                            </el-button>
                            <el-button v-permission @click="onClean()">
                                {{ $t('container.containerPrune') }}
                            </el-button>
                            <el-dropdown v-permission trigger="click" @command="onImageCheckUpdateCommand">
                                <el-button :loading="imageCheckUpdateBusy">
                                    {{ $t('container.imageCheckUpdates') }}
                                    <el-icon class="el-icon--right"><ArrowDown /></el-icon>
                                </el-button>
                                <template #dropdown>
                                    <el-dropdown-menu>
                                        <el-dropdown-item
                                            command="check"
                                            :disabled="imageCheckUpdateBusy || imageCheckUpdateStatus?.running"
                                        >
                                            {{ $t('container.imageCheckUpdateNow') }}
                                        </el-dropdown-item>
                                        <el-dropdown-item
                                            command="schedule"
                                            :disabled="imageCheckUpdateBusy || !imageCheckUpdateStatus"
                                        >
                                            {{
                                                $t(
                                                    imageCheckUpdateStatus?.enabled
                                                        ? 'container.imageCheckUpdateDisable'
                                                        : 'container.imageCheckUpdateSchedule',
                                                )
                                            }}
                                        </el-dropdown-item>
                                    </el-dropdown-menu>
                                </template>
                            </el-dropdown>
                        </div>
                    </div>
                    <div class="dp-filter" v-if="!filterCollapsed">
                        <div class="dp-filter-item">
                            <label>标识</label>
                            <el-input
                                v-model="searchName"
                                clearable
                                placeholder="请输入"
                                @keyup.enter="search()"
                                @clear="search()"
                            />
                        </div>
                        <div class="dp-filter-actions">
                            <el-button @click="onResetFilter">重置</el-button>
                            <el-button type="primary" @click="search()">查询</el-button>
                            <el-button link type="primary" @click="filterCollapsed = true">
                                收起
                                <el-icon class="dp-collapse-icon"><ArrowUp /></el-icon>
                            </el-button>
                        </div>
                    </div>
                    <div class="dp-filter-collapsed" v-else>
                        <el-button link type="primary" @click="filterCollapsed = false">
                            展开筛选
                            <el-icon class="dp-collapse-icon"><ArrowDown /></el-icon>
                        </el-button>
                    </div>
                    <div class="dp-status-row" v-show="!filterCollapsed && tags.length !== 0">
                        <span class="dp-status-label">状态</span>
                        <span
                            v-for="item in tags"
                            :key="item.key"
                            class="dp-status-chip"
                            :class="{ 'is-active': activeTag === item.key }"
                            @click="searchWithStatus(item.key)"
                        >
                            {{ item.key === 'all' ? $t('commons.table.all') : $t('commons.status.' + item.key) }}
                            <span class="dp-status-count">{{ item.count }}</span>
                        </span>
                    </div>
                    <div class="dp-batch" v-if="!filterCollapsed">
                        <div class="dp-batch-left">
                            <span class="dp-batch-count">已选 {{ selects.length }} 项</span>
                            <el-button
                                link
                                type="primary"
                                :disabled="selects.length === 0"
                                @click="onCancelSelect"
                            >
                                取消选择
                            </el-button>
                        </div>
                        <div class="dp-batch-actions">
                            <el-select class="dp-batch-select" v-model="batchOperation" placeholder="请选择操作">
                                <el-option :label="$t('commons.button.upgrade')" value="upgrade" />
                                <el-option
                                    :label="$t('container.start')"
                                    value="start"
                                    :disabled="checkStatus('start', null)"
                                />
                                <el-option
                                    :label="$t('container.stop')"
                                    value="stop"
                                    :disabled="checkStatus('stop', null)"
                                />
                                <el-option
                                    :label="$t('container.restart')"
                                    value="restart"
                                    :disabled="checkStatus('restart', null)"
                                />
                                <el-option
                                    :label="$t('container.kill')"
                                    value="kill"
                                    :disabled="checkStatus('kill', null)"
                                />
                                <el-option
                                    :label="$t('container.pause')"
                                    value="pause"
                                    :disabled="checkStatus('pause', null)"
                                />
                                <el-option
                                    :label="$t('container.unpause')"
                                    value="unpause"
                                    :disabled="checkStatus('unpause', null)"
                                />
                            </el-select>
                            <el-button
                                type="primary"
                                :disabled="
                                    selects.length === 0 || batchOperation === '' || checkStatus(batchOperation, null)
                                "
                                @click="onOperate(batchOperation, null)"
                            >
                                {{ $t('website.batchOperate') }}
                            </el-button>
                            <el-button
                                type="danger"
                                plain
                                :disabled="selects.length === 0 || checkStatus('remove', null)"
                                @click="onOperate('remove', null)"
                            >
                                批量删除
                            </el-button>
                        </div>
                    </div>
                </div>
            </template>

            <template #main>
                <ComplexTable
                    ref="containerTableRef"
                    :selection-context="() => [searchName, activeTag, includeAppStore, props.filters]"
                    :cache-pagination="false"
                    :pagination-config="paginationConfig"
                    v-model:view-mode="viewMode"
                    v-model:selects="selects"
                    :data="data"
                    row-key="containerID"
                    @sort-change="search"
                    @search="search"
                    :row-style="{ height: '52px' }"
                    style="width: 100%"
                    :columns="columns"
                    localKey="containerColumn"
                    :heightDiff="300"
                >
                    <template #toolbar>
                        <div class="dp-table-toolbar">
                            <TableViewSwitch v-model="viewMode" storage-key="container" />
                            <el-tooltip
                                :content="
                                    includeAppStore
                                        ? $t('container.includeAppstore')
                                        : $t('container.excludeAppstore')
                                "
                            >
                                <el-button
                                    :type="includeAppStore ? '' : 'primary'"
                                    @click="searchWithAppShow(!includeAppStore)"
                                    :icon="includeAppStore ? 'View' : 'Hide'"
                                />
                            </el-tooltip>
                            <TableRefresh @search="search()" />
                            <TableSetting title="container-refresh" @search="refresh()" />
                            <fu-table-column-select
                                :columns="columns"
                                trigger="hover"
                                :title="$t('commons.table.selectColumn')"
                                popper-class="popper-class"
                                :only-icon="true"
                            />
                        </div>
                    </template>
                    <el-table-column type="selection" width="32" />
                    <el-table-column
                        label="名称"
                        min-width="200"
                        prop="name"
                        sortable="custom"
                        card-type="name"
                        show-overflow-tooltip
                    >
                        <template #default="{ row }">
                            <div class="dp-name-cell">
                                <el-text type="primary" class="cursor-pointer" @click="onInspect(row)">
                                    {{ row.name }}
                                </el-text>
                                <el-tooltip
                                    :content="row.isPinned ? $t('commons.table.unpin') : $t('commons.table.pin')"
                                >
                                    <el-button
                                        class="container-pin-button"
                                        :class="{ 'is-pinned': row.isPinned }"
                                        link
                                        size="small"
                                        :type="row.isPinned ? 'warning' : 'info'"
                                        v-permission
                                        @click="changePinned(row, true)"
                                    >
                                        <svg-icon iconName="p-pushpin" className="container-pin-icon" />
                                    </el-button>
                                </el-tooltip>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column label="描述" min-width="180" prop="description" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span class="dp-desc-cell">{{ row.description || '—' }}</span>
                        </template>
                    </el-table-column>
                    <el-table-column
                        label="对外访问"
                        align="left"
                        card-type="content-full"
                        min-width="240"
                        prop="ports"
                    >
                        <template #default="{ row }">
                            <div v-if="row.ports && row.ports.length" class="dp-port-list">
                                <span
                                    v-for="item in row.ports"
                                    :key="item"
                                    class="dp-port-pill"
                                    :class="{ 'is-link': item.indexOf('->') !== -1 }"
                                    @click="item.indexOf('->') !== -1 && goDashboard(item)"
                                >
                                    <el-icon v-if="item.indexOf('->') !== -1" class="dp-port-icon">
                                        <Position />
                                    </el-icon>
                                    {{ item }}
                                </span>
                            </div>
                            <span v-else class="dp-empty">—</span>
                        </template>
                    </el-table-column>
                    <el-table-column
                        label="占用率"
                        card-type="content"
                        show-overflow-tooltip
                        prop="resource"
                        min-width="120"
                    >
                        <template #default="{ row }">
                            <span v-if="row.state !== 'running'">—</span>
                            <ContainerResource v-else-if="row.hasLoad" :stats="row">
                                <el-descriptions-item v-if="row.hasLoadSize">
                                    <template #label>
                                        {{ $t('container.sizeRw') }}
                                        <el-tooltip :content="$t('container.sizeRwHelper')">
                                            <el-icon class="icon-item"><InfoFilled /></el-icon>
                                        </el-tooltip>
                                    </template>
                                    {{ computeSize2(row.sizeRw) }}
                                </el-descriptions-item>
                                <el-descriptions-item :label="$t('container.sizeRootFs')" v-if="row.hasLoadSize">
                                    <template #label>
                                        {{ $t('container.sizeRootFs') }}
                                        <el-tooltip :content="$t('container.sizeRootFsHelper')">
                                            <el-icon class="icon-item"><InfoFilled /></el-icon>
                                        </el-tooltip>
                                    </template>
                                    {{ computeSize2(row.sizeRootFs) }}
                                </el-descriptions-item>
                                <template #footer>
                                    <el-button
                                        class="mt-2"
                                        v-if="!row.hasLoadSize"
                                        size="small"
                                        link
                                        type="primary"
                                        @click="loadSize(row)"
                                    >
                                        {{ $t('container.loadSize') }}
                                    </el-button>
                                </template>
                            </ContainerResource>
                            <div v-else>
                                <el-button link loading></el-button>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column
                        card-type="status"
                        label="运行状态"
                        min-width="150"
                        prop="state"
                    >
                        <template #default="{ row }">
                            <el-dropdown
                                placement="bottom"
                                @visible-change="
                                    (visible) => handleStatusDropdownVisibleChange(row.containerID, visible)
                                "
                            >
                                <Status v-permission :status="row.state" :operate="false" />
                                <template #dropdown>
                                    <el-dropdown-menu v-if="activeDropdownContainerId === row.containerID">
                                        <el-dropdown-item
                                            :disabled="checkStatus('start', row)"
                                            @click="onOperate('start', row)"
                                        >
                                            {{ $t('commons.operate.start') }}
                                        </el-dropdown-item>
                                        <el-dropdown-item
                                            :disabled="checkStatus('stop', row)"
                                            @click="onOperate('stop', row)"
                                        >
                                            {{ $t('commons.operate.stop') }}
                                        </el-dropdown-item>
                                        <el-dropdown-item
                                            :disabled="checkStatus('restart', row)"
                                            @click="onOperate('restart', row)"
                                        >
                                            {{ $t('commons.button.restart') }}
                                        </el-dropdown-item>
                                        <el-dropdown-item
                                            :disabled="checkStatus('kill', row)"
                                            @click="onOperate('kill', row)"
                                        >
                                            {{ $t('container.kill') }}
                                        </el-dropdown-item>
                                        <el-dropdown-item
                                            :disabled="checkStatus('pause', row)"
                                            @click="onOperate('pause', row)"
                                        >
                                            {{ $t('container.pause') }}
                                        </el-dropdown-item>
                                        <el-dropdown-item
                                            :disabled="checkStatus('unpause', row)"
                                            @click="onOperate('unpause', row)"
                                        >
                                            {{ $t('container.unpause') }}
                                        </el-dropdown-item>
                                    </el-dropdown-menu>
                                </template>
                            </el-dropdown>
                        </template>
                    </el-table-column>
                    <el-table-column
                        label="镜像名称"
                        card-type="description"
                        show-overflow-tooltip
                        min-width="180"
                        prop="imageName"
                    />
                    <!-- The API sorts by createdAt; the row field is named createTime. -->
                    <el-table-column
                        :label="$t('commons.table.createdAt')"
                        card-type="description"
                        min-width="180"
                        show-overflow-tooltip
                        prop="createdAt"
                        sortable="custom"
                        :sort-orders="['descending', 'ascending', null]"
                    >
                        <template #default="{ row }">
                            {{ row.createTime }}
                        </template>
                    </el-table-column>
                    <fu-table-operations
                        card-type="button"
                        fix
                        width="220px"
                        :ellipsis="2"
                        :buttons="buttons"
                        :label="$t('commons.table.operate')"
                        :fixed="isMobile ? false : 'right'"
                        prop="operate"
                    />
                </ComplexTable>
            </template>

        </LayoutContent>

        <OpDialog ref="opRef" @search="search" @submit="onSubmitOperate" />

        <ContainerInspectDialog ref="containerInspectRef" />
        <PruneDialog @search="search" ref="dialogPruneRef" />

        <RenameDialog @search="search" ref="dialogRenameRef" />
        <ContainerLogDialog ref="dialogContainerLogRef" :highlightDiff="210" />
        <UpgradeDialog @search="search" ref="dialogUpgradeRef" />
        <CommitDialog @search="search" ref="dialogCommitRef" />
        <MonitorDialog ref="dialogMonitorRef" />
        <TerminalDialog ref="dialogTerminalRef" />
        <ContainerFileDrawer ref="dialogFileBrowserRef" />

        <PortJumpDialog ref="dialogPortJumpRef" />
        <Backups ref="dialogBackupRef" />
        <Uploads ref="uploadRef" @close="search" />
        <TaskLog ref="taskLogRef" width="70%" @close="search" />
    </div>
</template>

<script lang="ts" setup>
import { useSearchState } from '@/utils/search-reset';
import PruneDialog from '@/views/container/container/prune/index.vue';
import RenameDialog from '@/views/container/container/rename/index.vue';
import UpgradeDialog from '@/views/container/container/upgrade/index.vue';
import CommitDialog from '@/views/container/container/commit/index.vue';
import MonitorDialog from '@/views/container/container/monitor/index.vue';
import TerminalDialog from '@/views/container/container/terminal/index.vue';
import ContainerFileDrawer from '@/views/container/container/file-browser/index.vue';
import ContainerInspectDialog from '@/views/container/container/inspect/index.vue';
import PortJumpDialog from '@/components/port-jump/index.vue';
import TaskLog from '@/components/log/task/index.vue';
import Backups from '@/components/backup/index.vue';
import Uploads from '@/components/upload/index.vue';
import DockerStatus from '@/views/container/docker-status/index.vue';
import ContainerLogDialog from '@/components/log/container-drawer/index.vue';
import Status from '@/components/status/index.vue';
import { toRef, onMounted, onActivated, onBeforeUnmount, onDeactivated, reactive, ref, watch } from 'vue';
import { showImageProxyRequired, isRuntimeProxyRequired } from '@/utils/image-remote';
import { ArrowDown, ArrowUp, Position } from '@element-plus/icons-vue';
import {
    getContainerImageCheckUpdateStatus,
    runContainerImageCheckUpdate,
    setContainerImageCheckUpdateSchedule,
    type ContainerImageCheckUpdateStatus,
    containerItemStats,
    containerListStats,
    containerOperator,
    inspect,
    loadContainerStatus,
    searchContainer,
} from '@/api/modules/container';
import { Container } from '@/api/interface/container';
import i18n from '@/lang';
import { MsgSuccess, MsgWarning } from '@/utils/message';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { routerToNameWithQuery } from '@/utils/router';
import router from '@/routers';
import { computeSize2 } from '@/utils/size';
import ContainerResource from '@/components/container-resource/index.vue';
import { newUUID } from '@/utils/id';
import { updateCommonDescription, getSettingBaseInfo } from '@/api/modules/setting';

const { currentNode, isAdminOrNodeAdmin, isMobile } = useGlobalStore();

const isActive = ref(false);
const isExist = ref(false);

const loading = ref(false);
const viewMode = ref<'table' | 'card'>('table');
const data = ref<any[]>([]);
const containerTableRef = ref();
const filterCollapsed = ref(false);
const selects = ref<any[]>([]);
const defaultSort = { prop: 'name', order: 'ascending' };
const paginationConfig = reactive({
    currentPage: 1,
    pageSize: 20,
    total: 0,
    state: 'all',
    orderBy: defaultSort.prop,
    order: defaultSort.order,
});
const searchName = ref();
const dialogUpgradeRef = ref();
const dialogCommitRef = ref();
const dialogPortJumpRef = ref();
const dialogBackupRef = ref();
const opRef = ref();
const includeAppStore = ref(localStorage.getItem('includeAppStore') !== 'false');
const columns = ref([]);

const batchNames = ref();
const batchOp = ref();
const batchOperation = ref('');
const taskLogRef = ref();

const tags = ref([]);
const activeTag = ref('all');
useSearchState(
    'container/container/index',
    {
        search: searchName,
        page: toRef(paginationConfig, 'currentPage'),
        pageSize: toRef(paginationConfig, 'pageSize'),
        state: toRef(paginationConfig, 'state'),
        activeTag,
        orderBy: toRef(paginationConfig, 'orderBy'),
        order: toRef(paginationConfig, 'order'),
    },
    { onRevisit: () => search() },
);

const activeDropdownContainerId = ref('');
const statFields = [
    'cpuTotalUsage',
    'systemUsage',
    'cpuPercent',
    'percpuUsage',
    'memoryCache',
    'memoryUsage',
    'memoryLimit',
    'memoryPercent',
] as const;

const assignFields = (target: Record<string, any>, source: Record<string, any>, skipKeys: string[] = []) => {
    const skipSet = new Set(skipKeys);
    for (const [key, value] of Object.entries(source)) {
        if (skipSet.has(key)) {
            continue;
        }
        if (target[key] !== value) {
            target[key] = value;
        }
    }
};

const syncContainerRows = (containers: Record<string, any>[]) => {
    const currentMap = new Map(data.value.map((item) => [item.containerID, item]));
    data.value = containers.map((container) => {
        const current = currentMap.get(container.containerID);
        if (!current) {
            return container;
        }
        assignFields(current, container);
        return current;
    });
};

const applyStatsToRows = (stats: Record<string, any>[]) => {
    if (stats.length === 0 || data.value.length === 0) {
        return;
    }
    const statsMap = new Map(stats.map((item) => [item.containerID, item]));
    for (const container of data.value) {
        const stat = statsMap.get(container.containerID);
        if (!stat) {
            continue;
        }
        if (!container.hasLoad) {
            container.hasLoad = true;
        }
        for (const field of statFields) {
            if (container[field] !== stat[field]) {
                container[field] = stat[field];
            }
        }
    }
};

const updateTags = (status: Record<string, any>) => {
    const nextTags = [];
    if (status.containerCount) {
        nextTags.push({ key: 'all', count: status.containerCount });
    }
    if (status.running) {
        nextTags.push({ key: 'running', count: status.running });
    }
    if (status.paused) {
        nextTags.push({ key: 'paused', count: status.paused });
    }
    if (status.restarting) {
        nextTags.push({ key: 'restarting', count: status.restarting });
    }
    if (status.removing) {
        nextTags.push({ key: 'removing', count: status.removing });
    }
    if (status.created) {
        nextTags.push({ key: 'created', count: status.created });
    }
    if (status.dead) {
        nextTags.push({ key: 'dead', count: status.dead });
    }
    if (status.exited) {
        nextTags.push({ key: 'exited', count: status.exited });
    }
    tags.value = nextTags;
};

const handleStatusDropdownVisibleChange = (containerID: string, visible: boolean) => {
    if (visible) {
        activeDropdownContainerId.value = containerID;
        return;
    }
    if (activeDropdownContainerId.value === containerID) {
        activeDropdownContainerId.value = '';
    }
};

const goDashboard = async (port: any) => {
    if (port.indexOf('127.0.0.1') !== -1) {
        MsgWarning(i18n.global.t('container.unExposedPort'));
        return;
    }
    if (port.indexOf(':') === -1) {
        MsgWarning(i18n.global.t('commons.msg.errPort'));
        return;
    }
    let portEx = port.match(/:(\d+)/)[1];

    let matches = port.match(new RegExp(':', 'g'));
    let ip = matches && matches.length > 1 ? 'ipv6' : 'ipv4';
    dialogPortJumpRef.value.acceptParams({ port: portEx, ip: ip });
};

const onResetFilter = () => {
    searchName.value = '';
    activeTag.value = 'all';
    paginationConfig.state = 'all';
    search();
};

const onCancelSelect = () => {
    containerTableRef.value?.clearSelects();
};

interface Filters {
    filters?: string;
}
const props = withDefaults(defineProps<Filters>(), {
    filters: '',
});

const containerInspectRef = ref();

const dialogContainerLogRef = ref();
const dialogRenameRef = ref();
const dialogPruneRef = ref();

let requestController: AbortController | undefined;

const cancelRequests = () => {
    requestController?.abort();
    requestController = undefined;
    loading.value = false;
};
onBeforeUnmount(cancelRequests);
onDeactivated(cancelRequests);

const loadContainers = async (background = false, column?: any) => {
    if (!isActive.value || !isExist.value || (background && requestController)) {
        return;
    }
    requestController?.abort();
    const controller = new AbortController();
    requestController = controller;
    loading.value = !background;
    localStorage.setItem('includeAppStore', includeAppStore.value ? 'true' : 'false');
    if (column) {
        paginationConfig.orderBy = column.order ? column.prop : defaultSort.prop;
        paginationConfig.order = column.order || defaultSort.order;
    }
    const params = {
        name: searchName.value,
        state: paginationConfig.state || 'all',
        page: paginationConfig.currentPage,
        pageSize: paginationConfig.pageSize,
        filters: props.filters || (router.currentRoute.value.query?.filters as string) || '',
        orderBy: paginationConfig.orderBy,
        order: paginationConfig.order,
        excludeAppStore: !includeAppStore.value,
    };
    const statusRequest = loadContainerStatus(undefined, true, controller.signal)
        .then((res) => {
            if (!controller.signal.aborted) {
                updateTags(res.data || {});
            }
        })
        .catch(() => {}); // Request errors are reported by the HTTP layer.
    try {
        const res = await searchContainer(params, undefined, controller.signal);
        if (controller.signal.aborted) {
            return;
        }
        const containers = res.data.items || [];
        syncContainerRows(containers);
        paginationConfig.total = res.data.total;
        loading.value = false;
        // Stopped containers no longer produce samples; discard their previous usage.
        for (const row of data.value) {
            if (row.state !== 'running') {
                for (const field of statFields) {
                    row[field] = 0;
                }
            }
        }
        const ids = containers.filter((item) => item.state === 'running').map((item) => item.containerID);
        if (ids.length > 0) {
            const stats = await containerListStats(undefined, ids, { signal: controller.signal });
            if (!controller.signal.aborted) {
                applyStatsToRows(stats.data || []);
            }
        }
    } catch {
        // Preserve the last successful rows; the HTTP layer reports the failure.
    } finally {
        if (!controller.signal.aborted) {
            loading.value = false;
        }
        await statusRequest;
        if (requestController === controller) {
            requestController = undefined;
        }
    }
};

const search = (column?: any) => loadContainers(false, column);

const imageCheckUpdateStatus = ref<ContainerImageCheckUpdateStatus>();
const imageCheckUpdateBusy = ref(false);
let imageCheckUpdateTimer: ReturnType<typeof setTimeout> | undefined;
let imageCheckUpdateGeneration = 0;
let imageCheckUpdateActive = false;
let imageCheckUpdateController: AbortController | undefined;
const pauseImageCheckUpdatePolling = () => {
    imageCheckUpdateGeneration++;
    clearTimeout(imageCheckUpdateTimer);
    imageCheckUpdateController?.abort();
    imageCheckUpdateController = undefined;
};
const stopImageCheckUpdatePolling = () => {
    imageCheckUpdateActive = false;
    pauseImageCheckUpdatePolling();
};
const showImageCheckUpdateResult = (status: ContainerImageCheckUpdateStatus) => {
    if (status.error) MsgWarning(status.error);
    else {
        const summary = i18n.global.t('container.imageCheckUpdateResult', { ...status });
        if (status.failed) MsgWarning(summary);
        else MsgSuccess(summary);
    }
};
const refreshImageCheckUpdateStatus = async (generation: number) => {
    if (!imageCheckUpdateActive || document.hidden || generation !== imageCheckUpdateGeneration) return;
    const node = currentNode.value;
    const controller = new AbortController();
    imageCheckUpdateController = controller;
    try {
        const res = await getContainerImageCheckUpdateStatus(node, controller.signal);
        if (generation !== imageCheckUpdateGeneration || node !== currentNode.value) return;
        const previous = imageCheckUpdateStatus.value;
        imageCheckUpdateStatus.value = res.data;
        if (previous && res.data.finishedAt && previous.finishedAt !== res.data.finishedAt) {
            await loadContainers();
            if (generation !== imageCheckUpdateGeneration || node !== currentNode.value) return;
            showImageCheckUpdateResult(res.data);
        }
    } catch {
        // The HTTP layer displays errors. Retry on the next status poll.
    } finally {
        if (imageCheckUpdateController === controller) imageCheckUpdateController = undefined;
        if (generation === imageCheckUpdateGeneration && imageCheckUpdateActive && !document.hidden) {
            const interval = imageCheckUpdateStatus.value?.running ? 10000 : 60000;
            imageCheckUpdateTimer = setTimeout(() => refreshImageCheckUpdateStatus(generation), interval);
        }
    }
};
const restartImageCheckUpdatePolling = () => {
    pauseImageCheckUpdatePolling();
    if (imageCheckUpdateActive && !document.hidden) void refreshImageCheckUpdateStatus(imageCheckUpdateGeneration);
};
const startImageCheckUpdatePolling = () => {
    if (imageCheckUpdateActive) return;
    imageCheckUpdateActive = true;
    restartImageCheckUpdatePolling();
};
const onImageCheckUpdateCommand = async (command: string) => {
    const node = currentNode.value;
    const generation = imageCheckUpdateGeneration;
    imageCheckUpdateBusy.value = true;
    try {
        const status = await getContainerImageCheckUpdateStatus(node);
        if (generation !== imageCheckUpdateGeneration || node !== currentNode.value) return;
        imageCheckUpdateStatus.value = status.data;
        // Disabling an existing schedule must remain possible without a proxy.
        const proxyStatus =
            node === 'local' && (command === 'check' || !status.data.enabled) ? await getSettingBaseInfo() : undefined;
        if (generation !== imageCheckUpdateGeneration || node !== currentNode.value) return;
        if (proxyStatus && isRuntimeProxyRequired(proxyStatus.data)) {
            await showImageProxyRequired('container.imageCheckUpdateProxyRequired', () => node === currentNode.value);
            return;
        }
        const res =
            command === 'check'
                ? await runContainerImageCheckUpdate(node)
                : await setContainerImageCheckUpdateSchedule(!imageCheckUpdateStatus.value?.enabled, node);
        if (generation !== imageCheckUpdateGeneration || node !== currentNode.value) return;
        imageCheckUpdateStatus.value = res.data;
        if (command === 'check' && res.data.taskID) openTaskLog(res.data.taskID);
        if (command === 'check' && !res.data.running) {
            showImageCheckUpdateResult(res.data);
            await loadContainers();
        } else {
            MsgSuccess(
                i18n.global.t(
                    command === 'check' ? 'container.imageCheckUpdateStarted' : 'commons.msg.operationSuccess',
                ),
            );
        }
        if (generation === imageCheckUpdateGeneration && node === currentNode.value) restartImageCheckUpdatePolling();
    } catch {
        // The HTTP layer reports failures; keep the last confirmed schedule state.
    } finally {
        if (node === currentNode.value) imageCheckUpdateBusy.value = false;
    }
};
onMounted(startImageCheckUpdatePolling);
onMounted(() => document.addEventListener('visibilitychange', restartImageCheckUpdatePolling));
onBeforeUnmount(() => document.removeEventListener('visibilitychange', restartImageCheckUpdatePolling));
onActivated(startImageCheckUpdatePolling);
onBeforeUnmount(stopImageCheckUpdatePolling);
onDeactivated(stopImageCheckUpdatePolling);
watch(currentNode, () => {
    imageCheckUpdateStatus.value = undefined;
    imageCheckUpdateBusy.value = false;
    restartImageCheckUpdatePolling();
});

const searchWithStatus = (item: string) => {
    activeTag.value = item;
    paginationConfig.state = activeTag.value;
    search();
};

const searchWithAppShow = (item: any) => {
    includeAppStore.value = item;
    search();
};

const changePinned = (row: any, isPinned: boolean) => {
    let params = {
        id: row.containerID,
        type: 'container',
        detailType: '',
        isPinned: row.isPinned,
        description: row.description || '',
    };
    if (isPinned) {
        params.isPinned = !row.isPinned;
    }
    updateCommonDescription(params).then(() => {
        search();
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    });
};

const refresh = () => loadContainers(true);

const loadSize = async (row: any) => {
    containerItemStats(row.containerID).then((res) => {
        row.sizeRw = res.data.sizeRw || 0;
        row.sizeRootFs = res.data.sizeRootFs || 0;
        row.hasLoadSize = true;
    });
};

const onContainerOperate = async (container: string) => {
    routerToNameWithQuery('ContainerCreate', { name: container });
};

const onCommandCreate = async () => {
    routerToNameWithQuery('ContainerCreate', { command: '1' });
};

const onBackup = (row: Container.ContainerInfo) => {
    dialogBackupRef.value!.acceptParams({
        type: 'container',
        name: row.name,
        detailName: '',
    });
};

const uploadRef = ref();
const onImportCreate = () => {
    uploadRef.value!.acceptParams({
        type: 'container',
        name: '',
        detailName: '',
        remark: '.tar.gz',
        node: currentNode.value,
    });
};

const dialogMonitorRef = ref();
const onMonitor = (row: any) => {
    dialogMonitorRef.value!.acceptParams({ containerID: row.containerID, container: row.name });
};

const dialogTerminalRef = ref();
const onTerminal = (row: any) => {
    const title = i18n.global.t('menu.container') + ' ' + row.name;
    dialogTerminalRef.value!.acceptParams({ containerID: row.containerID, title: title });
};
const dialogFileBrowserRef = ref();
const onOpenFileBrowser = async (row: any) => {
    const title = i18n.global.t('menu.container') + ' ' + row.name;
    let workingDir = '/';
    try {
        const res = await inspect({ id: row.containerID, type: 'container', detail: '' });
        const data = typeof res.data === 'string' ? JSON.parse(res.data) : res.data;
        if (data?.Config?.WorkingDir) {
            workingDir = data.Config.WorkingDir;
        }
    } catch (e) {
        /* fallback to root */
    }
    dialogFileBrowserRef.value!.acceptParams({ containerID: row.containerID, title: title, workingDir: workingDir });
};

const onInspect = async (row: any) => {
    const res = await inspect({ id: row.containerID, type: 'container', detail: '' });
    containerInspectRef.value!.acceptParams({ data: res.data, ports: row.ports });
};

const onClean = () => {
    dialogPruneRef.value!.acceptParams();
};

const checkStatus = (operation: string, row: Container.ContainerInfo | null) => {
    let opList = row ? [row] : selects.value;
    if (opList.length < 1) {
        return true;
    }
    switch (operation) {
        case 'start':
            for (const item of opList) {
                if (item.state === 'running') {
                    return true;
                }
            }
            return false;
        case 'stop':
            for (const item of opList) {
                if (item.state === 'stopped' || item.state === 'exited') {
                    return true;
                }
            }
            return false;
        case 'pause':
            for (const item of opList) {
                if (item.state === 'paused' || item.state === 'exited') {
                    return true;
                }
            }
            return false;
        case 'unpause':
            for (const item of opList) {
                if (item.state !== 'paused') {
                    return true;
                }
            }
            return false;
    }
};

const onOperate = async (op: string, row: Container.ContainerInfo | null) => {
    if (op === 'upgrade') {
        dialogUpgradeRef.value.acceptParams(selects.value);
        return;
    }
    let opList = row ? [row] : selects.value;
    let msg = i18n.global.t('container.operatorHelper', [i18n.global.t('container.' + op)]);
    batchNames.value = [];
    batchOp.value = op;
    for (const item of opList) {
        batchNames.value.push(item.name);
        if (item.isFromApp) {
            msg =
                op == 'remove'
                    ? i18n.global.t('container.containerDeleteHelper', [i18n.global.t('container.' + op)])
                    : i18n.global.t('container.operatorAppHelper', [i18n.global.t('container.' + op)]);
        }
    }
    const successMsg = `${i18n.global.t('container.' + op)}${i18n.global.t('commons.status.success')}`;
    opRef.value.acceptParams({
        title: i18n.global.t('container.' + op),
        names: batchNames.value,
        msg: msg,
        api: null,
        params: null,
        successMsg,
    });
};

const onSubmitOperate = async () => {
    loading.value = true;
    let taskID = newUUID();
    await containerOperator({ names: batchNames.value, operation: batchOp.value, taskID: taskID })
        .then(() => {
            loading.value = false;
            search();
            openTaskLog(taskID);
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        })
        .catch(() => {
            loading.value = false;
        });
};

const openTaskLog = (taskID: string) => {
    taskLogRef.value.openWithTaskID(taskID);
};

const buttons = [
    {
        label: i18n.global.t('menu.terminal'),
        disabled: (row: Container.ContainerInfo) => {
            return row.state !== 'running' || !isAdminOrNodeAdmin.value;
        },
        click: (row: Container.ContainerInfo) => {
            onTerminal(row);
        },
    },
    {
        label: i18n.global.t('commons.button.log'),
        click: (row: Container.ContainerInfo) => {
            dialogContainerLogRef.value!.acceptParams({ containerID: row.containerID, container: row.name });
        },
    },
    {
        label: i18n.global.t('home.dir'),
        permission: true,
        disabled: (row: Container.ContainerInfo) => {
            return row.state !== 'running';
        },
        click: (row: Container.ContainerInfo) => {
            onOpenFileBrowser(row);
        },
    },
    {
        label: i18n.global.t('commons.button.edit'),
        permission: true,
        click: (row: Container.ContainerInfo) => {
            onContainerOperate(row.name);
        },
    },
    {
        label: i18n.global.t('commons.button.upgrade'),
        permission: true,
        dot: (row: Container.ContainerInfo) => Boolean(row.hasUpdate),
        click: (row: Container.ContainerInfo) => {
            dialogUpgradeRef.value!.acceptParams({
                container: row.name,
                image: row.imageName,
                fromApp: row.isFromApp,
                latestVersion: row.latestVersion,
                hasUpdate: row.hasUpdate,
            });
        },
    },
    {
        label: i18n.global.t('commons.button.backup'),
        permission: true,
        click: (row: Container.ContainerInfo) => {
            onBackup(row);
        },
    },
    {
        label: i18n.global.t('menu.monitor'),
        disabled: (row: Container.ContainerInfo) => {
            return row.state !== 'running';
        },
        click: (row: Container.ContainerInfo) => {
            onMonitor(row);
        },
    },
    {
        label: i18n.global.t('container.rename'),
        permission: true,
        click: (row: Container.ContainerInfo) => {
            dialogRenameRef.value!.acceptParams({ container: row.name });
        },
        disabled: (row: any) => {
            return row.isFromCompose;
        },
    },
    {
        label: i18n.global.t('container.makeImage'),
        permission: true,
        click: (row: Container.ContainerInfo) => {
            dialogCommitRef.value!.acceptParams({ containerID: row.containerID, containerName: row.name });
        },
        disabled: (row: any) => {
            return checkStatus('commit', row);
        },
    },
    {
        label: i18n.global.t('commons.button.delete'),
        permission: true,
        click: (row: Container.ContainerInfo) => {
            onOperate('remove', row);
        },
        disabled: (row: any) => {
            return checkStatus('remove', row);
        },
    },
];
</script>

<style scoped lang="scss">
/* ---- dpanel-style container page ---- */
:deep(.el-button) {
    border-radius: 6px;
}

.dp-breadcrumb {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-bottom: 8px;
    font-size: 13px;
    color: var(--el-text-color-secondary);
}
.dp-breadcrumb-sep {
    color: var(--el-border-color);
}
.dp-breadcrumb-current {
    color: var(--el-text-color-regular);
}

.dp-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
}
.dp-title {
    font-size: 20px;
    font-weight: 600;
    line-height: 32px;
    color: var(--el-text-color-primary);
}
.dp-header-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
}

.dp-filter {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
    margin-top: 16px;
    padding: 16px;
    background: #fafafa;
    border: 1px solid #f0f0f0;
    border-radius: 8px;
}
.dp-filter-item {
    display: flex;
    flex-direction: column;
    gap: 6px;
    width: 300px;
    max-width: 100%;

    label {
        font-size: 13px;
        color: var(--el-text-color-regular);
    }

    :deep(.el-input__wrapper) {
        border-radius: 6px;
    }
}
.dp-filter-actions {
    display: flex;
    align-items: center;
    gap: 8px;
}
.dp-collapse-icon {
    margin-left: 2px;
    font-size: 12px;
}
.dp-filter-collapsed {
    margin-top: 12px;
}

.dp-status-row {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    margin-top: 12px;
}
.dp-status-label {
    font-size: 13px;
    color: var(--el-text-color-secondary);
}
.dp-status-chip {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    height: 24px;
    padding: 0 8px;
    font-size: 13px;
    color: var(--el-text-color-regular);
    background: #fafafa;
    border: 1px solid #f0f0f0;
    border-radius: 6px;
    cursor: pointer;
    user-select: none;
    transition: all 0.2s;

    &:hover {
        color: var(--el-color-primary);
        border-color: var(--el-color-primary);
    }

    &.is-active {
        color: var(--el-color-primary);
        background: var(--el-color-primary-light-9);
        border-color: var(--el-color-primary-light-5);
    }
}
.dp-status-count {
    font-weight: 600;
}

.dp-batch {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
    margin-top: 12px;
    padding: 8px 12px;
    background: #fafafa;
    border: 1px solid #f0f0f0;
    border-radius: 8px;
}
.dp-batch-left {
    display: flex;
    align-items: center;
    gap: 12px;
}
.dp-batch-count {
    font-size: 13px;
    color: var(--el-text-color-regular);
}
.dp-batch-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
}
.dp-batch-select {
    width: 140px;
}

.dp-table-toolbar {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    padding: 4px 0 8px;
}

.dp-name-cell {
    display: flex;
    align-items: center;
    gap: 4px;
    min-width: 0;
}
.dp-desc-cell {
    color: var(--el-text-color-regular);
}

.dp-port-list {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
}
.dp-port-pill {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    height: 24px;
    padding: 0 8px;
    font-size: 12px;
    line-height: 1;
    color: #0958d9;
    background: #e6f4ff;
    border: 1px solid #91caff;
    border-radius: 6px;
    white-space: nowrap;

    &.is-link {
        cursor: pointer;

        &:hover {
            background: #bae0ff;
        }
    }
}
.dp-port-icon {
    font-size: 12px;
}
.dp-empty {
    color: var(--el-text-color-placeholder);
}

/* AntD-like table look */
:deep(.el-table) {
    --el-table-border-color: #f0f0f0;
    --el-table-header-bg-color: #fafafa;
    --el-table-header-text-color: rgba(0, 0, 0, 0.88);
    font-size: 13px;

    th.el-table__cell {
        font-weight: 600;
        font-size: 13px;
        background: #fafafa;
    }

    .el-table__row:hover > td.el-table__cell {
        background: #fafafa;
    }

    .el-tag {
        border-radius: 6px;
    }

    .el-tag--success {
        --el-tag-bg-color: #f6ffed;
        --el-tag-border-color: #b7eb8f;
        --el-tag-text-color: #52c41a;
    }

    .el-tag--danger {
        --el-tag-bg-color: #fff2f0;
        --el-tag-border-color: #ffccc7;
        --el-tag-text-color: #ff4d4f;
    }

    .el-tag--warning {
        --el-tag-bg-color: #fffbe6;
        --el-tag-border-color: #ffe58f;
        --el-tag-text-color: #faad14;
    }
}
.container-pin-button {
    opacity: 0.72;
    transition: opacity 0.2s;

    &:hover,
    &:focus-visible {
        opacity: 1;
    }

    &.is-pinned {
        opacity: 1;
    }

    :deep(.container-pin-icon) {
        width: 1em;
        height: 1em;
        padding: 0;
        vertical-align: middle;
    }
}
</style>
