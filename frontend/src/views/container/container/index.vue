<template>
    <div v-loading="loading">
        <docker-status v-model:isActive="isActive" v-model:isExist="isExist" @search="search" />

        <LayoutContent :title="$t('menu.container', 2)" v-if="isExist" :class="{ mask: !isActive }">
            <template #search v-if="tags.length !== 0">
                <div class="card-interval" v-if="isExist && isActive">
                    <div v-for="item in tags" :key="item.key" class="inline">
                        <el-button
                            v-if="item.count"
                            class="tag-button"
                            :class="activeTag === item.key ? '' : 'no-active'"
                            @click="searchWithStatus(item.key)"
                            :type="activeTag === item.key ? 'primary' : ''"
                            :plain="activeTag !== item.key"
                        >
                            {{ item.key === 'all' ? $t('commons.table.all') : $t('commons.status.' + item.key) }} *
                            {{ item.count }}
                        </el-button>
                    </div>
                </div>
            </template>

            <template #leftToolBar>
                <el-button v-permission type="primary" @click="onContainerOperate('')">
                    {{ $t('commons.button.create') }}
                </el-button>
                <el-button v-permission type="primary" plain @click="onImportCreate()">
                    {{ $t('commons.button.import') }}
                </el-button>
                <el-button v-permission type="primary" plain @click="onClean()">
                    {{ $t('container.containerPrune') }}
                </el-button>
                <el-dropdown trigger="click" @command="onImageCheckUpdateCommand">
                    <el-button type="primary" plain :loading="imageCheckUpdateBusy">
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
            </template>
            <template #toolbar>
                <div class="container-selection-bar">
                    <div class="selection-left" v-permission>
                        <el-badge :value="selects.length" :hidden="selects.length === 0" :offset="[2, 2]">
                            <el-button :disabled="selects.length === 0" @click="clearSelection">
                                {{ $t('container.cancelSelect') }}
                            </el-button>
                        </el-badge>
                        <el-dropdown trigger="click" :disabled="selects.length === 0" @command="onBatchCommand">
                            <el-button type="primary" :disabled="selects.length === 0">
                                {{ $t('container.batchOperate') }}
                                <el-icon class="el-icon--right"><ArrowDown /></el-icon>
                            </el-button>
                            <template #dropdown>
                                <el-dropdown-menu class="container-batch-menu">
                                    <el-dropdown-item class="menu-group-title" disabled>
                                        {{ $t('commons.table.operate') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item
                                        command="pauseResume"
                                        icon="VideoPause"
                                        :disabled="checkStatus('pause', null) && checkStatus('unpause', null)"
                                    >
                                        {{ $t('container.pause') }} &amp; {{ $t('container.unpause') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item
                                        command="restart"
                                        icon="RefreshRight"
                                        :disabled="checkStatus('restart', null)"
                                    >
                                        {{ $t('commons.button.restart') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item
                                        command="stop"
                                        icon="CircleClose"
                                        :disabled="checkStatus('stop', null)"
                                    >
                                        {{ $t('container.stop') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item class="menu-group-title" disabled>
                                        {{ $t('container.manageGroup') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item command="view" icon="View" :disabled="!singleContainer">
                                        {{ $t('container.view') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item command="edit" icon="EditPen" :disabled="!singleContainer">
                                        {{ $t('commons.button.edit') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item command="log" icon="Document" :disabled="!singleContainer">
                                        {{ $t('commons.button.log') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item command="terminal" icon="Monitor" :disabled="!canTerminal">
                                        {{ $t('menu.terminal') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item command="dir" icon="FolderOpened" :disabled="!canDir">
                                        {{ $t('home.dir') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item command="upgrade" icon="Upload">
                                        {{ $t('commons.button.upgrade') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item command="backup" icon="Download" :disabled="!singleContainer">
                                        {{ $t('commons.button.backup') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item command="monitor" icon="TrendCharts" :disabled="!canMonitor">
                                        {{ $t('menu.monitor') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item command="makeImage" icon="Picture" :disabled="!singleContainer">
                                        {{ $t('container.makeImage') }}
                                    </el-dropdown-item>
                                    <el-dropdown-item command="remove" icon="Delete" class="menu-item-danger">
                                        {{ $t('commons.button.delete') }}
                                    </el-dropdown-item>
                                </el-dropdown-menu>
                            </template>
                        </el-dropdown>
                        <el-button
                            class="batch-delete-btn"
                            type="danger"
                            :disabled="selects.length === 0"
                            @click="onOperate('remove', null)"
                        >
                            {{ $t('container.batchDelete') }}
                        </el-button>
                    </div>
                    <div class="selection-right">
                        <TableViewSwitch v-model="viewMode" storage-key="container" />
                        <TableSearch @search="search()" v-model:searchName="searchName" />
                        <el-tooltip
                            :content="
                                includeAppStore ? $t('container.includeAppstore') : $t('container.excludeAppstore')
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
                    :row-style="{ height: '65px' }"
                    style="width: 100%"
                    :columns="columns"
                    localKey="containerColumn"
                    :heightDiff="300"
                >
                    <el-table-column type="selection" width="32" />
                    <el-table-column
                        :label="$t('commons.table.name')"
                        min-width="250"
                        prop="name"
                        sortable="custom"
                        card-type="name"
                        fix
                        :fixed="isMobile ? false : 'left'"
                        show-overflow-tooltip
                    >
                        <template #default="{ row }">
                            <ContainerStateDot :state="row.state" />
                            <el-text type="primary" class="cursor-pointer" @click="onInspect(row)">
                                {{ row.name }}
                            </el-text>

                            <div class="float-right">
                                <el-tooltip
                                    :content="row.isPinned ? $t('commons.table.unpin') : $t('commons.table.pin')"
                                >
                                    <el-button
                                        class="container-pin-button"
                                        :class="{ 'is-pinned': row.isPinned }"
                                        link
                                        size="large"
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
                    <el-table-column
                        min-width="200"
                        :label="$t('commons.table.description')"
                        card-type="description"
                        prop="description"
                        show-overflow-tooltip
                    >
                        <template #default="{ row }">
                            <fu-input-rw-switch
                                v-model="row.description"
                                v-permission
                                @enter="changePinned(row, false)"
                                @blur="changePinned(row, false)"
                            />
                        </template>
                    </el-table-column>
                    <el-table-column
                        :label="$t('commons.table.port')"
                        :width="isMobile ? 260 : 'auto'"
                        align="left"
                        card-type="content-full"
                        min-width="200"
                        prop="ports"
                    >
                        <template #default="{ row, viewMode: columnViewMode }">
                            <div
                                v-if="row.ports"
                                class="container-port-list"
                                :class="{ 'is-card': columnViewMode === 'card' }"
                            >
                                <el-tooltip
                                    v-for="item in row.ports.slice(0, 2)"
                                    :key="item"
                                    :hide-after="20"
                                    :content="item"
                                    v-bind="TABLE_TOOLTIP_OPTIONS"
                                >
                                    <el-button
                                        v-if="item.indexOf('->') !== -1"
                                        @click="goDashboard(item)"
                                        icon="Position"
                                        type="primary"
                                        link
                                        size="small"
                                    >
                                        {{ item }}
                                    </el-button>
                                    <el-button v-else link size="small">{{ item }}</el-button>
                                </el-tooltip>
                                <el-button
                                    v-if="row.ports.length > 2"
                                    link
                                    type="primary"
                                    size="small"
                                    @click="openPorts(row)"
                                >
                                    +{{ row.ports.length - 2 }}
                                </el-button>
                            </div>
                            <div v-else class="container-port-empty"></div>
                        </template>
                    </el-table-column>
                    <el-table-column
                        :label="$t('container.image')"
                        card-type="description"
                        show-overflow-tooltip
                        min-width="180"
                    >
                        <template #default="{ row }">
                            <el-link type="primary" :underline="false" @click="onImageInspect(row.imageName)">
                                {{ row.imageName }}
                            </el-link>
                        </template>
                    </el-table-column>
                    <el-table-column
                        card-type="status"
                        :label="$t('commons.table.status')"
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
                                <Status v-permission :status="row.state" :operate="true" />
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
                        :label="$t('container.source')"
                        card-type="content"
                        show-overflow-tooltip
                        prop="resource"
                        min-width="200"
                    >
                        <template #default="{ row, viewMode: columnViewMode }">
                            <span v-if="row.state !== 'running'">—</span>
                            <ContainerResourceCell
                                v-else-if="row.hasLoad"
                                :stats="row"
                                :compact="columnViewMode === 'card'"
                            >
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
                            </ContainerResourceCell>
                            <div v-else>
                                <el-button link loading></el-button>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column
                        :label="$t('container.ip')"
                        :width="isMobile ? 120 : 'auto'"
                        card-type="content"
                        min-width="120"
                        prop="network"
                    >
                        <template #default="{ row }">
                            <div v-if="getNetworkItems(row).length">
                                <div v-for="(item, index) in getNetworkItems(row)" :key="index">{{ item }}</div>
                            </div>
                            <span v-else>-</span>
                        </template>
                    </el-table-column>
                    <el-table-column
                        :label="$t('container.related')"
                        card-type="description"
                        show-overflow-tooltip
                        min-width="210"
                        prop="appName"
                    >
                        <template #default="{ row }">
                            <el-button v-if="row.appName || row.websites?.length" link icon="Position" />
                            <el-text
                                v-if="row.appName"
                                link
                                class="cursor-pointer"
                                size="small"
                                @click="routerToName('AppInstalled')"
                            >
                                {{ $t('app.app') }}: {{ row.appName }} [{{ row.appInstallName }}]
                            </el-text>
                            <el-text
                                v-if="row.websites?.length"
                                link
                                class="cursor-pointer"
                                size="small"
                                @click="routerToName('Website')"
                            >
                                {{ $t('menu.website') }}:
                                {{ row.websites.join(',') }}
                            </el-text>
                            <span v-if="!row.appName && !row.websites?.length">-</span>
                        </template>
                    </el-table-column>
                    <el-table-column
                        :label="$t('container.upTime')"
                        card-type="description"
                        min-width="200"
                        show-overflow-tooltip
                        prop="runTime"
                    >
                        <template #default="{ row }">{{ formatRunTime(row.runTime) }}</template>
                    </el-table-column>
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
                        :ellipsis="3"
                        :buttons="buttons"
                        :label="$t('commons.table.operate')"
                        :fixed="isMobile ? false : 'right'"
                        prop="operate"
                    />
                </ComplexTable>
            </template>

            <ContainerPortsDialog
                v-model="portsDialogVisible"
                :container="portsDialogContainer"
                :ports="selectedPorts"
                @jump="goDashboard"
            />
        </LayoutContent>

        <OpDialog ref="opRef" @search="search" @submit="onSubmitOperate" />

        <ContainerDetailDrawer ref="containerDetailRef" @edit="onContainerOperate" />
        <ImageInspectDialog ref="imageInspectRef" />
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
import { TABLE_TOOLTIP_OPTIONS } from '@/components/table/shared';
import { useSearchState } from '@/utils/search-reset';
import PruneDialog from '@/views/container/container/prune/index.vue';
import RenameDialog from '@/views/container/container/rename/index.vue';
import UpgradeDialog from '@/views/container/container/upgrade/index.vue';
import CommitDialog from '@/views/container/container/commit/index.vue';
import MonitorDialog from '@/views/container/container/monitor/index.vue';
import TerminalDialog from '@/views/container/container/terminal/index.vue';
import ContainerFileDrawer from '@/views/container/container/file-browser/index.vue';
import ContainerDetailDrawer from '@/views/container/container/detail/index.vue';
import ImageInspectDialog from '@/views/container/container/image-inspect/index.vue';
import PortJumpDialog from '@/components/port-jump/index.vue';
import { isContainerOperationDisabled } from '@/views/container/container/composables/useContainerStatus';
import { formatRunTime } from '@/views/container/container/composables/useContainerRuntime';
import { useContainerStatusDropdown } from '@/views/container/container/composables/useContainerStatusDropdown';
import { useContainerPorts } from '@/views/container/container/composables/useContainerPorts';
import { useContainerStats } from '@/views/container/container/composables/useContainerStats';
import { useContainerImageCheckUpdate } from '@/views/container/container/composables/useContainerImageCheckUpdate';
import ContainerPortsDialog from '@/views/container/container/components/ContainerPortsDialog.vue';
import ContainerResourceCell from '@/views/container/container/components/ContainerResourceCell.vue';
import ContainerStateDot from '@/views/container/container/components/ContainerStateDot.vue';
import TaskLog from '@/components/log/task/index.vue';
import Backups from '@/components/backup/index.vue';
import Uploads from '@/components/upload/index.vue';
import DockerStatus from '@/views/container/docker-status/index.vue';
import ContainerLogDialog from '@/components/log/container-drawer/index.vue';
import Status from '@/components/status/index.vue';
import { toRef, computed, onBeforeUnmount, onDeactivated, reactive, ref } from 'vue';

import { ArrowDown } from '@element-plus/icons-vue';
import {
    containerListStats,
    containerOperator,
    inspect,
    loadContainerStatus,
    searchContainer,
} from '@/api/modules/container';
import { Container } from '@/api/interface/container';
import i18n from '@/lang';
import { MsgSuccess } from '@/utils/message';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { routerToName, routerToNameWithQuery } from '@/utils/router';
import router from '@/routers';
import { computeSize2 } from '@/utils/size';
import { newUUID } from '@/utils/id';
import { updateCommonDescription } from '@/api/modules/setting';

const { currentNode, isAdminOrNodeAdmin, isMobile } = useGlobalStore();

const isActive = ref(false);
const isExist = ref(false);

const loading = ref(false);
const viewMode = ref<'table' | 'card'>('table');
const data = ref<any[]>([]);
const selects = ref<any>([]);
const containerTableRef = ref();
const singleContainer = computed<Container.ContainerInfo | null>(() =>
    selects.value.length === 1 ? selects.value[0] : null,
);
const canTerminal = computed(() => Boolean(singleContainer.value?.state === 'running' && isAdminOrNodeAdmin.value));
const canDir = computed(() => Boolean(singleContainer.value?.state === 'running'));
const canMonitor = computed(() => Boolean(singleContainer.value?.state === 'running'));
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

const { portsDialogVisible, selectedPorts, portsDialogContainer, goDashboard, openPorts, getNetworkItems } =
    useContainerPorts({ data, dialogPortJumpRef });
const { tags, syncContainerRows, applyStatsToRows, resetStoppedStats, updateTags, loadSize } = useContainerStats({
    data,
});
const dialogBackupRef = ref();
const opRef = ref();
const includeAppStore = ref(localStorage.getItem('includeAppStore') !== 'false');
const columns = ref([]);

const batchNames = ref();
const batchOp = ref();
const taskLogRef = ref();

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

const { activeDropdownContainerId, handleStatusDropdownVisibleChange } = useContainerStatusDropdown();

interface Filters {
    filters?: string;
}
const props = withDefaults(defineProps<Filters>(), {
    filters: '',
});

const containerDetailRef = ref();
const imageInspectRef = ref();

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
        // Stopped containers no longer produce samples; reset their previous usage.
        resetStoppedStats();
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

const onContainerOperate = async (container: string) => {
    routerToNameWithQuery('ContainerCreate', { name: container });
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
    containerDetailRef.value?.acceptParams({ name: row.name, containerID: row.containerID });
};

const onImageInspect = (name: string) => {
    if (!name) {
        return;
    }
    imageInspectRef.value?.acceptParams(name);
};

const onClean = () => {
    dialogPruneRef.value!.acceptParams();
};

const checkStatus = (operation: string, row: Container.ContainerInfo | null) => {
    return isContainerOperationDisabled(operation, row ? [row] : selects.value);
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

const { imageCheckUpdateStatus, imageCheckUpdateBusy, onImageCheckUpdateCommand } = useContainerImageCheckUpdate({
    loadContainers,
    openTaskLog,
});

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
];

const clearSelection = () => {
    containerTableRef.value?.clearSelects();
};

const batchCommands = ['upgrade', 'remove', 'restart', 'stop'];

const onBatchCommand = (command: string) => {
    if (batchCommands.includes(command)) {
        onOperate(command, null);
        return;
    }
    if (command === 'pauseResume') {
        const rows = selects.value;
        const allPaused = rows.length > 0 && rows.every((row) => row.state === 'paused');
        onOperate(allPaused ? 'unpause' : 'pause', null);
        return;
    }
    const row = singleContainer.value;
    if (!row) return;
    switch (command) {
        case 'view':
            onInspect(row);
            break;
        case 'terminal':
            if (canTerminal.value) onTerminal(row);
            break;
        case 'log':
            dialogContainerLogRef.value!.acceptParams({ containerID: row.containerID, container: row.name });
            break;
        case 'dir':
            if (canDir.value) onOpenFileBrowser(row);
            break;
        case 'edit':
            onContainerOperate(row.name);
            break;
        case 'backup':
            onBackup(row);
            break;
        case 'monitor':
            if (canMonitor.value) onMonitor(row);
            break;
        case 'makeImage':
            dialogCommitRef.value!.acceptParams({ containerID: row.containerID, containerName: row.name });
            break;
    }
};
</script>

<style scoped lang="scss">
.tagMargin {
    margin-top: 2px;
}
.container-port-list {
    display: flex;
    justify-content: flex-start;
    gap: 6px;
    flex-wrap: wrap;
}
.container-port-empty {
    min-height: 24px;
}
.container-port-list {
    width: 100%;
    text-align: left;

    :deep(.el-button) {
        max-width: calc(50% - 3px);
        min-width: 0;
    }

    :deep(.el-button > span) {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    :deep(.el-button + .el-button) {
        margin-left: 0;
    }

    &:not(.is-card) {
        flex-direction: column;
        align-items: flex-start;

        :deep(.el-button) {
            max-width: 100%;
        }
    }
}
.tag-button {
    margin-top: -5px;
    margin-right: 10px;
    &.no-active {
        background: none;
        border: none;
    }
}
.button-cell {
    width: 100%;
    max-width: 150px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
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
.container-selection-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-top: 20px;
}
.selection-left,
.selection-right {
    display: flex;
    align-items: center;
    gap: 12px;
}
.menu-group-title {
    padding: 4px 16px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 20px;
    cursor: default;
    pointer-events: none;
}
.menu-item-danger {
    color: var(--el-color-danger);
}
.batch-delete-btn:not(.is-disabled) {
    --el-button-bg-color: #ff4d4f;
    --el-button-border-color: #ff4d4f;
    --el-button-hover-bg-color: #ff7875;
    --el-button-hover-border-color: #ff7875;
    --el-button-active-bg-color: #d9363e;
    --el-button-active-border-color: #d9363e;
}
</style>
