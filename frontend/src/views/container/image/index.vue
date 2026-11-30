<template>
    <div v-loading="loading">
        <docker-status
            v-model:isActive="isActive"
            v-model:isExist="isExist"
            v-model:loading="loading"
            @search="search"
            @mounted="loadRepos"
        />

        <LayoutContent v-if="isExist" :title="$t('container.image', 2)" :class="{ mask: !isActive }">
            <template #title>
                <div class="dp-page">
                    <div class="dp-breadcrumb">
                        <span>{{ $t('menu.container', 2) }}</span>
                        <span class="dp-breadcrumb-sep">/</span>
                        <span class="dp-breadcrumb-current">镜像列表</span>
                    </div>
                    <div class="dp-header">
                        <div class="dp-title">镜像列表</div>
                        <div class="dp-header-actions">
                            <el-button v-permission type="primary" @click="onOpenPull">
                                {{ $t('container.imagePull') }}
                            </el-button>
                            <el-button v-permission @click="remoteSearchRef.open()">
                                {{ $t('container.imageRemoteSearch') }}
                            </el-button>
                            <el-button v-permission @click="onOpenLoad">
                                {{ $t('container.importImage') }}
                            </el-button>
                            <el-button v-permission @click="onOpenBuild">
                                {{ $t('container.imageBuild') }}
                            </el-button>
                            <el-button v-permission @click="onOpenBuildCache()">
                                {{ $t('container.cleanBuildCache') }}
                            </el-button>
                            <el-button v-permission @click="onOpenPrune()">
                                {{ $t('container.imagePrune') }}
                            </el-button>
                        </div>
                    </div>
                    <div class="dp-filter" v-if="!filterCollapsed">
                        <div class="dp-filter-item">
                            <label>名称</label>
                            <el-input
                                v-model="paginationConfig.name"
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
                </div>
            </template>
            <template #main>
                <ComplexTable
                    :cache-pagination="false"
                    :pagination-config="paginationConfig"
                    :data="data"
                    @sort-change="search"
                    :columns="columns"
                    @search="search"
                    :heightDiff="300"
                >
                    <template #toolbar>
                        <div class="dp-table-toolbar">
                            <TableRefresh @search="search()" />
                            <TableSetting title="image-refresh" @search="search()" />
                            <fu-table-column-select
                                :columns="columns"
                                trigger="hover"
                                :title="$t('commons.table.selectColumn')"
                                popper-class="popper-class"
                                :only-icon="true"
                            />
                        </div>
                    </template>
                    <el-table-column label="ID" prop="id" width="180">
                        <template #default="{ row }">
                            <el-text type="primary" class="cursor-pointer" @click="onInspect(row.id)">
                                {{ row.id.replaceAll('sha256:', '').substring(0, 12) }}
                            </el-text>
                            <div class="float-right">
                                <el-tooltip
                                    v-bind="TABLE_TOOLTIP_OPTIONS"
                                    :content="row.isPinned ? $t('commons.table.unpin') : $t('commons.table.pin')"
                                >
                                    <el-button
                                        class="image-pin-button"
                                        :class="{ 'is-pinned': row.isPinned }"
                                        link
                                        size="large"
                                        :type="row.isPinned ? 'warning' : 'info'"
                                        v-permission
                                        @click="changePinned(row, true)"
                                    >
                                        <svg-icon iconName="p-pushpin" className="image-pin-icon" />
                                    </el-button>
                                </el-tooltip>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column :label="$t('commons.table.status')" prop="isUsed" width="100" sortable="custom">
                        <template #default="{ row }">
                            <Status :status="row.isUsed ? 'used' : 'unused'" />
                        </template>
                    </el-table-column>
                    <el-table-column
                        :label="$t('container.tag')"
                        prop="tags"
                        sortable="custom"
                        min-width="220"
                        :width="isMobile ? 400 : 'auto'"
                        fix
                    >
                        <template #default="{ row }">
                            <el-tag
                                class="ml-2.5"
                                v-for="(item, index) of row.tags"
                                :key="index"
                                :title="item"
                                type="info"
                            >
                                {{ item }}
                            </el-tag>
                        </template>
                    </el-table-column>
                    <el-table-column :label="$t('container.size')" prop="size" min-width="90" fix sortable="custom">
                        <template #default="{ row }">
                            {{ computeSize2(row.size) }}
                        </template>
                    </el-table-column>
                    <el-table-column
                        sortable="custom"
                        prop="createdAt"
                        min-width="170"
                        :label="$t('commons.table.date')"
                        :formatter="dateFormat"
                    />
                    <fu-table-operations
                        width="250px"
                        :ellipsis="2"
                        :buttons="buttons"
                        :label="$t('commons.table.operate')"
                    />
                </ComplexTable>
            </template>
        </LayoutContent>

        <CodemirrorDrawer ref="myDetail" />
        <DialogPro v-model="updateDialogVisible" :title="$t('commons.button.update')" @close="handleUpdateDialogClose">
            <el-form label-position="top">
                <el-form-item :label="$t('container.tag')">
                    <el-checkbox
                        class="w-full"
                        :model-value="updateCheckAll"
                        :indeterminate="updateIndeterminate"
                        @change="onUpdateCheckAllChange"
                    >
                        {{ $t('commons.table.all') }}
                    </el-checkbox>
                    <el-checkbox-group v-model="updateSelectedTags">
                        <el-checkbox v-for="tag in updateTagOptions" :key="tag" :label="tag">
                            {{ tag }}
                        </el-checkbox>
                    </el-checkbox-group>
                    <span class="input-help">{{ $t('container.imageUpdateHelper') }}</span>
                </el-form-item>
            </el-form>
            <template #footer>
                <span class="dialog-footer">
                    <el-button @click="handleUpdateDialogClose">
                        {{ $t('commons.button.cancel') }}
                    </el-button>
                    <el-button v-permission type="primary" @click="submitUpdateSelection">
                        {{ $t('commons.button.confirm') }}
                    </el-button>
                </span>
            </template>
        </DialogPro>

        <OpDialog ref="opRef" @submit="onSubmitDelete" />
        <Pull ref="dialogPullRef" @search="search" />
        <RemoteSearch ref="remoteSearchRef" @pull="onRemotePull" />
        <Tag ref="dialogTagRef" @search="search" />
        <Push ref="dialogPushRef" @search="search" />
        <Save ref="dialogSaveRef" @search="search" />
        <Load ref="dialogLoadRef" @search="search" />
        <Build ref="dialogBuildRef" @search="search" />
        <Delete ref="dialogDeleteRef" @search="search" />
        <Prune ref="dialogPruneRef" @search="search" />
        <TaskLog ref="taskLogRef" width="70%" @close="search" />
    </div>
</template>

<script lang="ts" setup>
import { TABLE_TOOLTIP_OPTIONS } from '@/components/table/shared';
import { useSearchState } from '@/utils/search-reset';
import { toRef, reactive, ref, computed, watch, onActivated, onDeactivated, onBeforeUnmount } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { dateFormat } from '@/utils/date';
import { newUUID } from '@/utils/id';
import { computeSize2 } from '@/utils/size';
import { Container } from '@/api/interface/container';
import { ArrowDown, ArrowUp } from '@element-plus/icons-vue';
import Pull from '@/views/container/image/pull/index.vue';
import RemoteSearch from '@/views/container/image/remote/index.vue';
import Tag from '@/views/container/image/tag/index.vue';
import Push from '@/views/container/image/push/index.vue';
import Save from '@/views/container/image/save/index.vue';
import Load from '@/views/container/image/load/index.vue';
import Build from '@/views/container/image/build/index.vue';
import Delete from '@/views/container/image/delete/index.vue';
import Prune from '@/views/container/image/prune/index.vue';
import DockerStatus from '@/views/container/docker-status/index.vue';
import CodemirrorDrawer from '@/components/codemirror-pro/drawer.vue';
import TaskLog from '@/components/log/task/index.vue';
import {
    searchImage,
    listImageRepo,
    imageRemove,
    inspect,
    containerPrune,
    imagePull,
    loadDockerStatus,
} from '@/api/modules/container';
import i18n from '@/lang';
import { ElMessageBox } from 'element-plus';
import { updateCommonDescription } from '@/api/modules/setting';
import { MsgError, MsgSuccess } from '@/utils/message';
import { useGlobalStore } from '@/composables/useGlobalStore';

const { isMobile, currentNode, globalStore } = useGlobalStore();
const route = useRoute();
const router = useRouter();
let pageActive = true;
const taskLogRef = ref();

const loading = ref(false);
const filterCollapsed = ref(false);

const opRef = ref();

const data = ref();
const names = ref();
const repos = ref();
const paginationConfig = reactive({
    currentPage: 1,
    pageSize: 20,
    total: 0,
    name: '',
    orderBy: 'createdAt',
    order: 'null',
});
useSearchState(
    'container/image/index',
    {
        search: toRef(paginationConfig, 'name'),
        page: toRef(paginationConfig, 'currentPage'),
        pageSize: toRef(paginationConfig, 'pageSize'),
    },
    { onRevisit: () => search() },
);
const columns = ref([]);

const isActive = ref(false);
const isExist = ref(false);

const myDetail = ref();
const dialogPullRef = ref();
const dialogTagRef = ref();
const dialogPushRef = ref();
const dialogLoadRef = ref();
const dialogSaveRef = ref();
const dialogBuildRef = ref();
const dialogDeleteRef = ref();
const dialogPruneRef = ref();
const updateDialogVisible = ref(false);
const updateTagOptions = ref<Array<string>>([]);
const updateSelectedTags = ref<Array<string>>([]);
const updateCheckAll = computed(
    () => updateTagOptions.value.length > 0 && updateSelectedTags.value.length === updateTagOptions.value.length,
);
const updateIndeterminate = computed(
    () => updateSelectedTags.value.length > 0 && updateSelectedTags.value.length < updateTagOptions.value.length,
);

const onResetFilter = () => {
    paginationConfig.name = '';
    search();
};

const search = async (column?: any) => {
    if (!isActive.value || !isExist.value) {
        return;
    }
    paginationConfig.orderBy = column?.order ? column.prop : paginationConfig.orderBy;
    paginationConfig.order = column?.order ? column.order : paginationConfig.order;
    const params = {
        name: paginationConfig.name,
        page: paginationConfig.currentPage,
        pageSize: paginationConfig.pageSize,
        orderBy: paginationConfig.orderBy,
        order: paginationConfig.order,
    };
    loading.value = true;
    await searchImage(params)
        .then((res) => {
            loading.value = false;
            data.value = res.data.items || [];
            paginationConfig.total = res.data.total;
        })
        .catch(() => {
            loading.value = false;
        });
};
let repoRequest: Promise<void> | undefined;
let repoGeneration = 0;
let pullGeneration = 0;
const resetRepos = () => {
    repoGeneration++;
    pullGeneration++;
    repoRequest = undefined;
    repos.value = undefined;
};
watch(currentNode, resetRepos, { flush: 'sync' });
onBeforeUnmount(() => {
    pageActive = false;
    resetRepos();
});
const loadRepos = () => {
    if (repoRequest) return repoRequest;
    const version = repoGeneration;
    repoRequest = listImageRepo()
        .then((res) => {
            if (version === repoGeneration) repos.value = res.data || [];
        })
        .finally(() => {
            if (version === repoGeneration) repoRequest = undefined;
        });
    return repoRequest;
};

const onDelete = (row: Container.ImageInfo) => {
    names.value = [row.id.replaceAll('sha256:', '').substring(0, 12)];
    opRef.value.acceptParams({
        title: i18n.global.t('commons.button.delete'),
        names: row.tags?.length ? row.tags : names.value,
        msg: i18n.global.t('commons.msg.operatorHelper', [
            i18n.global.t('container.image'),
            i18n.global.t('commons.button.delete'),
        ]),
        api: null,
        params: null,
    });
};

const onSubmitDelete = async () => {
    loading.value = true;
    let taskID = newUUID();
    await imageRemove({ names: names.value, taskID: taskID })
        .then(() => {
            loading.value = false;
            openTaskLog(taskID);
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        })
        .catch(() => {
            loading.value = false;
        });
};

const changePinned = (row: any, isPinned: boolean) => {
    let params = {
        id: row.id.replaceAll('sha256:', ''),
        type: 'image',
        detailType: '',
        isPinned: !row.isPinned,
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

const onInspect = async (id: string) => {
    const res = await inspect({ id: id, type: 'image', detail: '' });
    let detailInfo = JSON.stringify(JSON.parse(res.data), null, 2);
    let param = {
        header: i18n.global.t('commons.button.view'),
        detailInfo: detailInfo,
        mode: 'json',
    };
    myDetail.value!.acceptParams(param);
};

const remoteSearchRef = ref();
const onRemotePull = async (imageName: string) => {
    const version = ++pullGeneration;
    const node = currentNode.value;
    try {
        if (!repos.value) await loadRepos();
        if (
            version !== pullGeneration ||
            !pageActive ||
            route.name !== 'Image' ||
            node !== currentNode.value ||
            !isActive.value ||
            !isExist.value ||
            !globalStore.hasPermission('container_manage')
        )
            return;
        dialogPullRef.value!.acceptParams({ repos: repos.value, imageName });
    } catch {
        // The request interceptor displays errors.
    }
};

let openingPullQuery = false;
const openRequestedPull = async () => {
    if (openingPullQuery || !pageActive || route.name !== 'Image' || route.query.pull === undefined) return;
    openingPullQuery = true;
    const imageName = route.query.pull;
    const requestPath = route.fullPath;
    const node = currentNode.value;
    const version = pullGeneration;
    const isCurrent = () =>
        pageActive && route.name === 'Image' && node === currentNode.value && version === pullGeneration;
    const query = { ...route.query };
    delete query.pull;
    try {
        const failure = await router.replace({ path: route.path, query, hash: route.hash });
        if (
            failure ||
            !isCurrent() ||
            !globalStore.hasPermission('container_manage') ||
            typeof imageName !== 'string' ||
            !/^[a-zA-Z0-9][a-z:@A-Z0-9_/.-]{0,255}$/.test(imageName)
        )
            return;
        const { data: status } = await loadDockerStatus();
        if (!isCurrent()) return;
        const needsSearch = !isActive.value || !isExist.value;
        isActive.value = status.isActive;
        isExist.value = status.isExist;
        if (!isActive.value || !isExist.value) return;
        if (needsSearch) void search();
        await onRemotePull(imageName);
    } catch {
        // Navigation and request errors use their existing handlers.
    } finally {
        openingPullQuery = false;
        if (
            pageActive &&
            route.name === 'Image' &&
            route.query.pull !== undefined &&
            (route.fullPath !== requestPath || node !== currentNode.value || version !== pullGeneration)
        )
            void openRequestedPull();
    }
};
watch(
    () => route.fullPath,
    () => void openRequestedPull(),
    { immediate: true, flush: 'post' },
);
onActivated(() => {
    pageActive = true;
    void openRequestedPull();
});
onDeactivated(() => {
    pageActive = false;
    pullGeneration++;
});

const onOpenPull = () => {
    let params = {
        repos: repos.value,
    };
    dialogPullRef.value!.acceptParams(params);
};

const onOpenBuild = () => {
    dialogBuildRef.value!.acceptParams();
};

const onOpenPrune = () => {
    dialogPruneRef.value!.acceptParams();
};

const onOpenBuildCache = () => {
    ElMessageBox.confirm(i18n.global.t('container.delBuildCacheHelper'), i18n.global.t('container.cleanBuildCache'), {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'info',
    }).then(async () => {
        loading.value = true;
        let params = {
            taskID: newUUID(),
            pruneType: 'buildcache',
            withTagAll: false,
        };
        await containerPrune(params)
            .then(() => {
                loading.value = false;
                openTaskLog(params.taskID);
                search();
            })
            .catch(() => {
                loading.value = false;
            });
    });
};
const openTaskLog = (taskID: string) => {
    taskLogRef.value.openWithTaskID(taskID);
};

const onOpenLoad = () => {
    dialogLoadRef.value!.acceptParams();
};

const normalizeImageTags = (tags: string[]) => {
    return (tags || []).filter((tag) => tag && !tag.includes('<none>'));
};

const pullImageTags = async (tags: string[]) => {
    const taskID = newUUID();
    await imagePull({
        taskID: taskID,
        repoID: 0,
        imageName: tags,
    });
    openTaskLog(taskID);
};

const runUpdate = async (tags: string[]) => {
    const validTags = normalizeImageTags(tags);
    if (validTags.length === 0) {
        MsgError(i18n.global.t('container.imageUpdateTagEmpty'));
        return;
    }
    try {
        await ElMessageBox.confirm(
            i18n.global.t('container.imageUpdateHelper'),
            i18n.global.t('commons.button.update'),
            {
                confirmButtonText: i18n.global.t('commons.button.confirm'),
                cancelButtonText: i18n.global.t('commons.button.cancel'),
                type: 'info',
            },
        );
    } catch {
        return;
    }
    await pullImageTags(validTags);
};

const onUpdate = async (row: Container.ImageInfo) => {
    const tags = normalizeImageTags(row.tags || []);
    if (tags.length === 0) {
        MsgError(i18n.global.t('container.imageUpdateTagEmpty'));
        return;
    }
    if (tags.length === 1) {
        await runUpdate(tags);
        return;
    }
    updateTagOptions.value = tags;
    updateSelectedTags.value = [...tags];
    updateDialogVisible.value = true;
};

const onUpdateCheckAllChange = (checked: boolean) => {
    updateSelectedTags.value = checked ? [...updateTagOptions.value] : [];
};

const handleUpdateDialogClose = () => {
    updateDialogVisible.value = false;
    updateTagOptions.value = [];
    updateSelectedTags.value = [];
};

const submitUpdateSelection = async () => {
    if (updateSelectedTags.value.length === 0) {
        MsgError(i18n.global.t('commons.msg.confirmNoNull', [i18n.global.t('container.tag')]));
        return;
    }
    const selected = [...updateSelectedTags.value];
    handleUpdateDialogClose();
    await runUpdate(selected);
};

const buttons = [
    {
        label: i18n.global.t('container.push'),
        permission: true,
        click: (row: Container.ImageInfo) => {
            let params = {
                repos: repos.value,
                tags: row.tags,
            };
            dialogPushRef.value!.acceptParams(params);
        },
    },
    {
        label: i18n.global.t('container.export'),
        permission: true,
        click: (row: Container.ImageInfo) => {
            let params = {
                repos: repos.value,
                tags: row.tags,
            };
            dialogSaveRef.value!.acceptParams(params);
        },
    },
    {
        label: i18n.global.t('commons.button.update'),
        permission: true,
        click: (row: Container.ImageInfo) => {
            onUpdate(row);
        },
    },
    {
        label: i18n.global.t('container.tag'),
        permission: true,
        click: (row: Container.ImageInfo) => {
            let params = {
                repos: repos.value,
                imageID: row.id,
                tags: row.tags,
            };
            dialogTagRef.value!.acceptParams(params);
        },
    },
    {
        label: i18n.global.t('commons.button.delete'),
        permission: true,
        click: async (row: Container.ImageInfo) => {
            if (row.tags && row.tags.length > 1) {
                let params = {
                    id: row.id,
                    isUsed: row.isUsed,
                    tags: row.tags,
                };
                dialogDeleteRef.value!.acceptParams(params);
            } else {
                onDelete(row);
            }
        },
    },
];
</script>

<style scoped lang="scss">
/* ---- dpanel-style image page ---- */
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

.image-pin-button {
    opacity: 0.72;
    transition: opacity 0.2s;

    &:hover,
    &:focus-visible,
    &.is-pinned {
        opacity: 1;
    }

    :deep(.image-pin-icon) {
        width: 1em;
        height: 1em;
        padding: 0;
        vertical-align: middle;
    }
}
</style>
