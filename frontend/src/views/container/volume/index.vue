<template>
    <div v-loading="loading">
        <docker-status
            v-model:isActive="isActive"
            v-model:isExist="isExist"
            v-model:loading="loading"
            @search="search"
        />

        <LayoutContent v-if="isExist" :title="$t('container.volume', 2)" :class="{ mask: !isActive }">
            <template #title>
                <div class="dp-page">
                    <div class="dp-breadcrumb">
                        <span>{{ $t('menu.container', 2) }}</span>
                        <span class="dp-breadcrumb-sep">/</span>
                        <span class="dp-breadcrumb-current">存储卷列表</span>
                    </div>
                    <div class="dp-header">
                        <div class="dp-title">存储卷列表</div>
                        <div class="dp-header-actions">
                            <el-button v-permission type="primary" @click="onCreate()">
                                {{ $t('commons.button.create') }}
                            </el-button>
                            <el-button v-permission @click="onClean()">
                                {{ $t('container.volumePrune') }}
                            </el-button>
                        </div>
                    </div>
                    <div class="dp-filter" v-if="!filterCollapsed">
                        <div class="dp-filter-item">
                            <label>名称</label>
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
                            <el-button
                                type="danger"
                                plain
                                :disabled="selects.length === 0"
                                @click="batchDelete(null)"
                            >
                                批量删除
                            </el-button>
                        </div>
                    </div>
                </div>
            </template>
            <template #main>
                <ComplexTable
                    ref="volumeTableRef"
                    :selection-context="() => [searchName]"
                    row-key="name"
                    :cache-pagination="false"
                    :pagination-config="paginationConfig"
                    v-model:selects="selects"
                    :data="data"
                    @search="search"
                    :heightDiff="300"
                >
                    <template #toolbar>
                        <div class="dp-table-toolbar">
                            <TableRefresh @search="search()" />
                            <TableSetting title="volume-refresh" @search="search()" />
                        </div>
                    </template>
                    <el-table-column type="selection" fix />
                    <el-table-column
                        label="名称"
                        min-width="100"
                        :width="isMobile ? 220 : 'auto'"
                        prop="name"
                        fix
                        show-overflow-tooltip
                    >
                        <template #default="{ row }">
                            <el-text type="primary" class="cursor-pointer" @click="onInspect(row.name)">
                                {{ row.name }}
                            </el-text>
                        </template>
                    </el-table-column>
                    <el-table-column label="Options" min-width="160">
                        <template #default="{ row }">
                            <div v-for="(item, index) in row.options" :key="index">
                                <div v-if="row.expand || (!row.expand && index < 3)">
                                    <el-button
                                        v-if="item.key === 'device'"
                                        @click="jumpTo(item.value)"
                                        class="mt-0.5"
                                        icon="Position"
                                        plain
                                        size="small"
                                    >
                                        {{ item.key + ': ' + item.value }}
                                    </el-button>
                                    <el-button v-else class="mt-0.5" plain size="small">
                                        {{ item.key + ': ' + item.value }}
                                    </el-button>
                                </div>
                            </div>
                            <div v-if="!row.expand && row.options?.length > 3">
                                <el-button type="primary" link @click="row.expand = true">
                                    {{ $t('commons.button.expand') }}...
                                </el-button>
                            </div>
                            <div v-if="row.expand && row.options?.length > 3">
                                <el-button type="primary" link @click="row.expand = false">
                                    {{ $t('commons.button.collapse') }}
                                </el-button>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column
                        :label="$t('container.mountpoint')"
                        show-overflow-tooltip
                        min-width="120"
                        prop="mountpoint"
                    >
                        <template #default="{ row }">
                            <el-tooltip :content="row.mountpoint" v-bind="TABLE_TOOLTIP_OPTIONS">
                                <el-button
                                    v-permission:view="'host_file_view'"
                                    type="primary"
                                    icon="FolderOpened"
                                    link
                                    @click="routerToFileWithPath(row.mountpoint)"
                                />
                            </el-tooltip>
                        </template>
                    </el-table-column>
                    <el-table-column
                        :label="$t('container.driver')"
                        show-overflow-tooltip
                        min-width="80"
                        prop="driver"
                    />
                    <el-table-column
                        prop="createdAt"
                        min-width="170"
                        :label="$t('commons.table.date')"
                        :formatter="dateFormat"
                    />
                    <fu-table-operations :buttons="buttons" :label="$t('commons.table.operate')" fix />
                </ComplexTable>
            </template>
        </LayoutContent>

        <OpDialog ref="opRef" @search="search" />

        <CodemirrorDrawer ref="myDetail" />
        <CreateDialog @search="search" ref="dialogCreateRef" />
        <TaskLog ref="taskLogRef" width="70%" @close="search" />
    </div>
</template>

<script lang="ts" setup>
import { TABLE_TOOLTIP_OPTIONS } from '@/components/table/shared';
import { useSearchState } from '@/utils/search-reset';
import CreateDialog from '@/views/container/volume/create/index.vue';
import CodemirrorDrawer from '@/components/codemirror-pro/drawer.vue';
import DockerStatus from '@/views/container/docker-status/index.vue';
import { toRef, reactive, ref } from 'vue';
import { dateFormat } from '@/utils/date';
import { newUUID } from '@/utils/id';
import { ArrowDown, ArrowUp } from '@element-plus/icons-vue';
import { deleteVolume, searchVolume, inspect, containerPrune } from '@/api/modules/container';
import { Container } from '@/api/interface/container';
import TaskLog from '@/components/log/task/index.vue';
import i18n from '@/lang';
import { ElMessageBox } from 'element-plus';
import { routerToFileWithPath } from '@/utils/router';
import { checkFile } from '@/api/modules/files';
import { MsgError } from '@/utils/message';
import { useGlobalStore } from '@/composables/useGlobalStore';

const { isMobile } = useGlobalStore();
const taskLogRef = ref();

const loading = ref();
const myDetail = ref();
const volumeTableRef = ref();
const filterCollapsed = ref(false);

const opRef = ref();

const data = ref();
const selects = ref<any>([]);
const paginationConfig = reactive({
    currentPage: 1,
    pageSize: 20,
    total: 0,
});
const searchName = ref();
useSearchState(
    'container/volume/index',
    { search: searchName, page: toRef(paginationConfig, 'currentPage'), pageSize: toRef(paginationConfig, 'pageSize') },
    { onRevisit: () => search() },
);
const isActive = ref(false);
const isExist = ref(false);

const dialogCreateRef = ref<DialogExpose>();

interface DialogExpose {
    acceptParams: () => void;
}
const onCreate = async () => {
    dialogCreateRef.value!.acceptParams();
};

const onResetFilter = () => {
    searchName.value = '';
    search();
};

const onCancelSelect = () => {
    volumeTableRef.value?.clearSelects();
};

const search = async () => {
    if (!isActive.value || !isExist.value) {
        return;
    }
    const params = {
        info: searchName.value,
        page: paginationConfig.currentPage,
        pageSize: paginationConfig.pageSize,
    };
    loading.value = true;
    await searchVolume(params)
        .then((res) => {
            loading.value = false;
            data.value = res.data.items || [];
            paginationConfig.total = res.data.total;
        })
        .catch(() => {
            loading.value = false;
        });
};

const onInspect = async (id: string) => {
    const res = await inspect({ id: id, type: 'volume', detail: '' });
    let detailInfo = JSON.stringify(JSON.parse(res.data), null, 2);
    let param = {
        header: i18n.global.t('commons.button.view'),
        detailInfo: detailInfo,
        mode: 'json',
    };
    myDetail.value!.acceptParams(param);
};

const onClean = () => {
    ElMessageBox.confirm(i18n.global.t('container.volumePruneHelper'), i18n.global.t('container.volumePrune'), {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'info',
    }).then(async () => {
        loading.value = true;
        let params = {
            taskID: newUUID(),
            pruneType: 'volume',
            withTagAll: false,
        };
        await containerPrune(params)
            .then(() => {
                loading.value = false;
                openTaskLog(params.taskID);
            })
            .catch(() => {
                loading.value = false;
            });
    });
};
const openTaskLog = (taskID: string) => {
    taskLogRef.value.openWithTaskID(taskID);
};

const jumpTo = async (path: any) => {
    await checkFile(path, false).then((res) => {
        if (res.data) {
            routerToFileWithPath(path);
        } else {
            MsgError(i18n.global.t('file.noSuchFile'));
        }
    });
};

const batchDelete = async (row: Container.VolumeInfo | null) => {
    let names = [];
    if (row) {
        names.push(row.name);
    } else {
        selects.value.forEach((item: Container.VolumeInfo) => {
            names.push(item.name);
        });
    }
    opRef.value.acceptParams({
        title: i18n.global.t('commons.button.delete'),
        names: names,
        msg: i18n.global.t('commons.msg.operatorHelper', [
            i18n.global.t('container.volume'),
            i18n.global.t('commons.button.delete'),
        ]),
        api: deleteVolume,
        params: { names: names },
    });
};

const buttons = [
    {
        label: i18n.global.t('commons.button.delete'),
        permission: true,
        click: (row: Container.VolumeInfo) => {
            batchDelete(row);
        },
    },
];
</script>

<style scoped lang="scss">
/* ---- dpanel-style volume page ---- */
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

.dp-table-toolbar {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    padding: 4px 0 8px;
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
</style>
