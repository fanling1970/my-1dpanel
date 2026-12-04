<template>
    <DrawerPro v-model="drawerVisible" :header="headerTitle" size="large" @close="onClose">
        <div v-loading="loading" class="container-detail">
            <section class="detail-section">
                <div class="section-head">
                    <el-icon class="section-icon"><Setting /></el-icon>
                    <span class="section-title">{{ $t('container.statusManage') }}</span>
                    <span class="section-sep">-</span>
                    <el-tag :type="stateTagType" effect="light" size="small" class="state-tag" :title="state">
                        <el-icon v-if="stateIcon" class="state-icon"><component :is="stateIcon" /></el-icon>
                        <span v-else class="state-dot" />
                        <span>{{ stateNameText }}</span>
                    </el-tag>
                    <el-tag v-if="health" type="info" effect="plain" size="small">{{ health }}</el-tag>
                </div>
                <div class="action-row">
                    <div class="btn-group">
                        <template v-if="isStopped">
                            <el-button icon="VideoPlay" @click="operate('start')">
                                {{ $t('container.start') }}
                            </el-button>
                        </template>
                        <template v-else>
                            <el-button icon="RefreshRight" @click="operate('restart')">
                                {{ $t('container.restart') }}
                            </el-button>
                            <el-button
                                class="danger-ghost"
                                type="danger"
                                plain
                                icon="SwitchButton"
                                @click="operate('stop')"
                            >
                                {{ $t('container.stop') }}
                            </el-button>
                            <el-button v-if="isPaused" icon="RefreshLeft" @click="operate('unpause')">
                                {{ $t('container.unpause') }}
                            </el-button>
                            <el-button v-if="isRunning" icon="VideoPause" @click="operate('pause')">
                                {{ $t('container.pause') }}
                            </el-button>
                        </template>
                    </div>
                    <div v-if="!isStopped" class="btn-group">
                        <el-button
                            type="primary"
                            icon="Monitor"
                            :disabled="!isRunning || !isAdminOrNodeAdmin"
                            @click="onTerminal"
                        >
                            {{ $t('menu.terminal') }}
                        </el-button>
                        <el-button icon="Folder" :disabled="!isRunning" @click="onOpenFolder">
                            {{ $t('home.dir') }}
                        </el-button>
                        <el-button icon="Tickets" @click="onLog">{{ $t('commons.button.log') }}</el-button>
                        <el-button icon="TrendCharts" :disabled="!isRunning" @click="onMonitor">
                            {{ $t('container.statistics') }}
                        </el-button>
                        <el-button icon="Document" @click="openJson">JSON</el-button>
                    </div>
                    <div class="btn-group">
                        <el-button class="dashed-btn" icon="Refresh" @click="loadAll">
                            {{ $t('commons.button.refresh') }}
                        </el-button>
                    </div>
                </div>
            </section>

            <section class="detail-section">
                <div class="section-head">
                    <el-icon class="section-icon"><Setting /></el-icon>
                    <span class="section-title">{{ $t('container.containerManage') }}</span>
                </div>
                <div class="action-row">
                    <div class="btn-group">
                        <el-button v-permission type="primary" icon="Edit" @click="onEdit">
                            {{ $t('commons.button.edit') }}
                        </el-button>
                        <div class="update-group">
                            <el-button v-permission icon="Upload" @click="onUpgrade">
                                {{ $t('commons.button.update') }}
                            </el-button>
                            <el-dropdown trigger="click" @command="onGearCommand">
                                <div class="gear-wrapper">
                                    <el-button
                                        v-permission
                                        class="gear-btn"
                                        icon="Setting"
                                        :loading="checking || ignoring"
                                    />
                                    <span v-if="updateBadge" class="gear-badge" :class="'is-' + updateBadge.type">
                                        {{ updateBadge.text }}
                                    </span>
                                </div>
                                <template #dropdown>
                                    <el-dropdown-menu>
                                        <el-dropdown-item command="check">{{
                                            $t('container.checkUpdate')
                                        }}</el-dropdown-item>
                                        <el-dropdown-item command="ignore">{{
                                            $t('container.ignoreUpdate')
                                        }}</el-dropdown-item>
                                    </el-dropdown-menu>
                                </template>
                            </el-dropdown>
                        </div>
                        <el-button v-permission icon="DocumentCopy" @click="onCopyContainer">
                            {{ $t('container.copy') }}
                        </el-button>
                        <el-button v-permission type="danger" class="delete-solid" icon="Delete" @click="onDelete">
                            {{ $t('commons.button.delete') }}
                        </el-button>
                        <el-button
                            v-permission
                            class="danger-ghost"
                            type="danger"
                            plain
                            icon="Refresh"
                            @click="onRedeploy"
                        >
                            {{ $t('container.redeploy') }}
                        </el-button>
                        <el-button v-permission icon="Connection" @click="onNetworkManage">
                            {{ $t('container.networkManage') }}
                        </el-button>
                    </div>
                </div>
            </section>

            <section class="detail-section">
                <div class="section-head">
                    <el-icon class="section-icon"><Setting /></el-icon>
                    <span class="section-title">{{ $t('container.exportBackup') }}</span>
                </div>
                <div class="action-row">
                    <div class="btn-group">
                        <el-button v-permission icon="Download" @click="onExport">
                            {{ $t('commons.button.backup') }}
                        </el-button>
                        <el-button v-permission icon="Camera" @click="onMakeImage">
                            {{ $t('container.makeImage') }}
                        </el-button>
                    </div>
                </div>
            </section>

            <section class="detail-section">
                <div class="section-head">
                    <el-icon class="section-icon"><CaretRight /></el-icon>
                    <span class="section-title">{{ $t('container.portBinding') }}</span>
                </div>
                <div class="port-list">
                    <div
                        v-for="item in portItems"
                        :key="item.text"
                        class="port-chip"
                        :class="item.mapped ? 'is-mapped' : 'is-unmapped'"
                        @click="item.mapped && openPort(item.text)"
                    >
                        <span class="mono">{{ item.text }}</span>
                        <el-icon v-if="item.mapped" class="port-link-icon"><Link /></el-icon>
                    </div>
                    <span v-if="!portItems.length" class="empty-text">-</span>
                </div>
            </section>

            <section class="detail-section">
                <div class="section-head">
                    <el-icon class="section-icon">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <circle cx="12" cy="12" r="9" />
                            <path d="M12 11v6" />
                            <path d="M12 7.6v.1" />
                        </svg>
                    </el-icon>
                    <span class="section-title">{{ $t('container.baseInfo') }}</span>
                </div>
                <el-descriptions :column="1" border size="small" class="detail-desc">
                    <el-descriptions-item :label="$t('home.hostname')">
                        <div class="copy-row">
                            <span class="mono">{{ inspectData?.Config?.Hostname || '-' }}</span>
                            <CopyButton v-if="inspectData?.Config?.Hostname" :content="inspectData.Config.Hostname" />
                        </div>
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.identifier')">
                        <div class="copy-row">
                            <span class="mono">{{ shortId }}</span>
                            <CopyButton :content="stateId" />
                            <span class="cell-sep" />
                            <span>{{ stateName }}</span>
                            <el-icon class="inline-icon" :title="$t('commons.button.edit')" @click="onEdit">
                                <Edit />
                            </el-icon>
                            <CopyButton :content="stateName" />
                        </div>
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.network')">
                        <div v-if="networkRows.length" class="kv-grid network-grid">
                            <template v-for="row in networkRows" :key="row.name">
                                <div class="kv-grid-key sub-label">{{ row.name }}</div>
                                <div class="kv-grid-val">
                                    <div v-for="ip in row.items" :key="ip" class="copy-row">
                                        <span class="mono break-all">{{ ip }}</span>
                                        <CopyButton :content="ip" />
                                    </div>
                                </div>
                            </template>
                        </div>
                        <span v-else class="empty-text">-</span>
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('home.runningTime')">
                        <div class="time-line">
                            {{ $t('container.createdOn', [formatDate(inspectData?.Created)]) }}
                            <span class="time-sep">/</span>
                            {{ $t('container.updatedOn', [formatDate(inspectData?.State?.StartedAt)]) }}
                        </div>
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.restartPolicy')">
                        <el-select
                            v-model="restartModel"
                            size="small"
                            class="restart-select"
                            @change="onRestartPolicyChange"
                        >
                            <el-option :label="$t('container.always')" value="always" />
                            <el-option :label="$t('container.unlessStopped')" value="unless-stopped" />
                            <el-option :label="$t('container.onFailure')" value="on-failure" />
                            <el-option :label="$t('container.no')" value="no" />
                        </el-select>
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.env')">
                        <div v-if="envList.length" class="env-block">
                            <div v-for="(env, index) in envList" :key="index" class="env-row">
                                <span class="env-key">{{ env.key }}</span>
                                <span class="env-eq">=</span>
                                <span class="env-val mono">{{ env.value }}</span>
                                <CopyButton :content="env.value" />
                            </div>
                        </div>
                        <span v-else class="empty-text">-</span>
                    </el-descriptions-item>
                </el-descriptions>
            </section>

            <section class="detail-section">
                <div class="section-head">
                    <el-icon class="section-icon">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <rect x="3" y="3" width="18" height="18" rx="2" />
                            <path d="M3 9h18" />
                            <path d="M3 15h18" />
                            <path d="M7 6h3" />
                            <path d="M7 12h3" />
                            <path d="M16 18h.1" />
                        </svg>
                    </el-icon>
                    <span class="section-title">{{ $t('container.mountDetail') }}</span>
                </div>
                <div v-if="mounts.length" class="kv-grid mount-grid">
                    <template v-for="(row, index) in mounts" :key="index">
                        <div class="kv-grid-val kv-grid-cell">
                            <span v-if="row.Source" class="link-text mono break-all" @click="jumpToFile(row.Source)">
                                {{ row.Source }}
                            </span>
                            <span v-else>-</span>
                        </div>
                        <div class="kv-grid-val kv-grid-cell">
                            <span class="mono break-all">{{ row.Destination || '-' }}</span>
                        </div>
                    </template>
                </div>
                <span v-else class="empty-text">-</span>
            </section>

            <section class="detail-section">
                <div class="section-head">
                    <el-icon class="section-icon"><List /></el-icon>
                    <span class="section-title">{{ $t('container.imageInspectTitle') }}</span>
                </div>
                <el-descriptions :column="1" border size="small" class="detail-desc">
                    <el-descriptions-item label="Image Tag">
                        <div v-for="tag in imageTags" :key="tag" class="copy-row">
                            <span class="mono">{{ tag }}</span>
                            <CopyButton :content="tag" />
                        </div>
                        <span v-if="!imageTags.length" class="mono">{{ imageName || '-' }}</span>
                    </el-descriptions-item>
                    <el-descriptions-item label="Image">
                        <div class="copy-row">
                            <span class="mono break-all">{{ imageInfo?.id || '-' }}</span>
                            <CopyButton v-if="imageInfo?.id" :content="imageInfo.id" />
                        </div>
                    </el-descriptions-item>
                    <el-descriptions-item label="CMD">
                        <span class="mono">{{ cmdText }}</span>
                    </el-descriptions-item>
                    <el-descriptions-item label="ENTRYPOINT">
                        <span class="mono">{{ entrypointText }}</span>
                    </el-descriptions-item>
                    <el-descriptions-item label="Labels">
                        <div v-if="imageLabels.length" class="kv-grid label-grid">
                            <template v-for="item in imageLabels" :key="item.key">
                                <div class="kv-grid-key">{{ item.key }}</div>
                                <div class="kv-grid-val break-all">{{ item.value }}</div>
                            </template>
                        </div>
                        <span v-else class="empty-text">-</span>
                    </el-descriptions-item>
                </el-descriptions>
            </section>

            <section class="detail-section">
                <div class="section-head">
                    <el-icon class="section-icon"><List /></el-icon>
                    <span class="section-title">{{ $t('container.label') }}</span>
                </div>
                <div v-if="configLabels.length" class="kv-grid label-grid">
                    <template v-for="item in configLabels" :key="item.key">
                        <div class="kv-grid-key">{{ item.key }}</div>
                        <div class="kv-grid-val break-all">{{ item.value }}</div>
                    </template>
                </div>
                <span v-else class="empty-text">-</span>
            </section>
        </div>

        <el-dialog
            v-model="jsonVisible"
            :title="headerTitle"
            width="70%"
            append-to-body
            destroy-on-close
            class="json-dialog"
        >
            <CodemirrorPro v-model="rawJson" :height-diff="320" :readonly="true" mode="json" />
            <template #footer>
                <el-button icon="DocumentCopy" @click="copyRawJson">{{ $t('commons.button.copy') }}</el-button>
                <el-button @click="jsonVisible = false">{{ $t('commons.button.close') }}</el-button>
            </template>
        </el-dialog>

        <TerminalDialog ref="terminalDialogRef" />
        <ContainerFileDrawer ref="fileBrowserRef" />
        <ContainerLogDialog ref="logDialogRef" :highlight-diff="210" />
        <MonitorDialog ref="monitorDialogRef" />
        <UpgradeDialog ref="upgradeDialogRef" @search="loadAll" />
        <CommitDialog ref="commitDialogRef" @search="loadAll" />
        <Backups ref="backupRef" @close="loadAll" />
        <TaskLog ref="taskLogRef" width="70%" @close="loadAll" />
    </DrawerPro>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue';
import { useRouter } from 'vue-router';
import CodemirrorPro from '@/components/codemirror-pro/index.vue';
import CopyButton from '@/components/copy-button/index.vue';
import TerminalDialog from '@/views/container/container/terminal/index.vue';
import ContainerFileDrawer from '@/views/container/container/file-browser/index.vue';
import ContainerLogDialog from '@/components/log/container-drawer/index.vue';
import MonitorDialog from '@/views/container/container/monitor/index.vue';
import UpgradeDialog from '@/views/container/container/upgrade/index.vue';
import CommitDialog from '@/views/container/container/commit/index.vue';
import Backups from '@/components/backup/index.vue';
import TaskLog from '@/components/log/task/index.vue';
import {
    checkContainerImageUpdate,
    containerOperator,
    createContainer,
    ignoreContainerImageUpdate,
    inspect,
    inspectContainerImage,
    loadContainerInfo,
    searchContainer,
    updateContainer,
} from '@/api/modules/container';
import type { Container } from '@/api/interface/container';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { MsgError, MsgSuccess, MsgWarning } from '@/utils/message';
import { copyText } from '@/utils/clipboard';
import { newUUID } from '@/utils/id';
import i18n from '@/lang';
import { routerToFileWithPath } from '@/utils/router';

const { isAdminOrNodeAdmin } = useGlobalStore();
const router = useRouter();
const containerName = ref('');
const containerID = ref('');
const drawerVisible = ref(false);
const headerTitle = computed(() => i18n.global.t('container.detailTitle') + ' - ' + containerName.value);
const emit = defineEmits<{ (e: 'edit', name: string): void }>();
const panelHost = window.location.hostname || 'localhost';

const loading = ref(false);
const checking = ref(false);
const ignoring = ref(false);
const ignored = ref(false);
const inspectData = ref<any>(null);
const imageInfo = ref<Container.ImageInspectInfo | null>(null);
const listRow = ref<any>(null);
const rawJson = ref('');
const jsonVisible = ref(false);
const restartModel = ref('');
const checkResult = ref<'' | 'latest' | 'available' | 'failed'>('');

const terminalDialogRef = ref();
const fileBrowserRef = ref();
const logDialogRef = ref();
const monitorDialogRef = ref();
const upgradeDialogRef = ref();
const commitDialogRef = ref();
const backupRef = ref();
const taskLogRef = ref();

const state = computed(() => inspectData.value?.State?.Status || listRow.value?.state || '');
const health = computed(() => inspectData.value?.State?.Health?.Status || '');
const isRunning = computed(() => state.value === 'running');
const isPaused = computed(() => state.value === 'paused');
const isStopped = computed(() => ['exited', 'dead', 'created', 'removing'].includes(String(state.value)));
const imageName = computed(() => inspectData.value?.Config?.Image || listRow.value?.imageName || '');
const stateName = computed(() => {
    const name = inspectData.value?.Name || listRow.value?.name || containerName.value;
    return String(name).replace(/^\//, '');
});
const stateNameText = computed(() => {
    const map: Record<string, string> = {
        running: 'container.stateRunning',
        paused: 'container.statePaused',
        restarting: 'container.stateRestarting',
        created: 'commons.status.created',
        exited: 'container.stateStopped',
        dead: 'commons.status.dead',
        removing: 'commons.status.removing',
    };
    const key = map[String(state.value).toLowerCase()];
    return key ? i18n.global.t(key) : state.value || '-';
});
const stateTagType = computed(() => {
    const map: Record<string, string> = {
        running: 'success',
        paused: 'warning',
        restarting: 'warning',
        exited: 'warning',
        created: 'warning',
        dead: 'danger',
    };
    return map[String(state.value).toLowerCase()] || 'info';
});
const stateIcon = computed(() => {
    const map: Record<string, string> = {
        running: 'VideoPlay',
        paused: 'Warning',
        restarting: 'Loading',
        exited: 'Warning',
        dead: 'CircleClose',
        created: 'Warning',
        removing: 'Warning',
    };
    return map[String(state.value).toLowerCase()] || '';
});
const stateId = computed(() => inspectData.value?.Id || listRow.value?.containerID || containerID.value);
const shortId = computed(() => String(stateId.value).replace('sha256:', '').substring(0, 12) || '-');
const showPending = computed(() => Boolean(listRow.value?.hasUpdate) && !ignored.value);
const updateBadge = computed<{ text: string; type: string }>(() => {
    if (checking.value) {
        return { text: i18n.global.t('container.updateChecking'), type: 'info' };
    }
    if (checkResult.value === 'failed') {
        return { text: i18n.global.t('container.updateError'), type: 'danger' };
    }
    if (checkResult.value === 'available' || showPending.value) {
        return { text: i18n.global.t('container.updateAvailable'), type: 'warning' };
    }
    if (checkResult.value === 'latest') {
        return { text: i18n.global.t('container.updateLatest'), type: 'success' };
    }
    return { text: i18n.global.t('container.updatePending'), type: 'info' };
});
const normalizeExtraHosts = (value: unknown): string[] => {
    if (!Array.isArray(value)) {
        return [];
    }
    return value
        .map((item: any) => {
            if (typeof item === 'string') {
                return item.trim();
            }
            if (item && typeof item === 'object') {
                const host = item.Host ?? item.hostname ?? item.Hostname ?? item.host ?? '';
                const ip = item.IP ?? item.ip ?? item.Ip ?? '';
                return host && ip ? `${host}:${ip}` : String(host || ip || '').trim();
            }
            return '';
        })
        .filter(Boolean)
        .map((item: string) => {
            const index = item.lastIndexOf(':');
            return index > 0 ? `${item.slice(0, index)} - ${item.slice(index + 1)}` : item;
        });
};
const networks = computed<Record<string, any>>(() => inspectData.value?.NetworkSettings?.Networks || {});
const networkRows = computed<Array<{ name: string; items: string[] }>>(() => {
    const rows: Array<{ name: string; items: string[] }> = [];
    Object.entries(networks.value).forEach(([name, item]: [string, any]) => {
        const items: string[] = [];
        if (item?.IPAddress) {
            items.push(item.IPAddress);
        }
        if (item?.Gateway) {
            items.push(item.Gateway);
        }
        if (item?.MacAddress) {
            items.push(item.MacAddress);
        }
        rows.push({ name, items });
    });
    const extraHosts = normalizeExtraHosts(inspectData.value?.HostConfig?.ExtraHosts);
    if (extraHosts.length) {
        rows.push({
            name: i18n.global.t('container.hostNetwork'),
            items: extraHosts,
        });
    }
    return rows;
});
const mounts = computed<any[]>(() => inspectData.value?.Mounts || []);
const portItems = computed<Array<{ text: string; mapped: boolean }>>(() => {
    const portMap = inspectData.value?.NetworkSettings?.Ports;
    if (!portMap) {
        return (listRow.value?.ports || []).map((text: string) => ({ text, mapped: text.indexOf('->') !== -1 }));
    }
    const result: Array<{ text: string; mapped: boolean }> = [];
    for (const [privatePort, bindings] of Object.entries(portMap)) {
        const list = bindings as Array<{ HostIp?: string; HostPort?: string }> | null;
        if (!list || list.length === 0) {
            result.push({ text: privatePort, mapped: false });
            continue;
        }
        for (const item of list) {
            result.push({ text: `${item.HostIp || '0.0.0.0'}:${item.HostPort} -> ${privatePort}`, mapped: true });
        }
    }
    if (result.length) {
        return result;
    }
    return (listRow.value?.ports || []).map((text: string) => ({ text, mapped: text.indexOf('->') !== -1 }));
});
const imageTags = computed(() => {
    const tags = imageInfo.value?.repoTags || [];
    if (tags.length) {
        return tags;
    }
    return imageInfo.value?.repoDigests || [];
});
const cmdText = computed(() => (imageInfo.value?.cmd?.length ? imageInfo.value.cmd.join(' ') : '-'));
const entrypointText = computed(() =>
    imageInfo.value?.entrypoint?.length ? imageInfo.value.entrypoint.join(' ') : '-',
);
const imageLabels = computed(() => {
    const labels = imageInfo.value?.labels || {};
    return Object.keys(labels).map((key) => ({ key, value: labels[key] }));
});
const configLabels = computed(() => {
    const labels = inspectData.value?.Config?.Labels || {};
    return Object.keys(labels).map((key) => ({ key, value: labels[key] }));
});
const envList = computed<Array<{ key: string; value: string }>>(() => {
    const env: string[] = inspectData.value?.Config?.Env || [];
    return env.map((item) => {
        const index = item.indexOf('=');
        return index > 0
            ? { key: item.substring(0, index), value: item.substring(index + 1) }
            : { key: item, value: '' };
    });
});

const formatDate = (value: string) => {
    if (!value || String(value).startsWith('0001-01-01')) {
        return '-';
    }
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) {
        return value;
    }
    return date.toLocaleString();
};

const loadImageInspect = async () => {
    if (!imageName.value) {
        return;
    }
    try {
        const res = await inspectContainerImage(imageName.value);
        imageInfo.value = (res.data as Container.ImageInspectInfo) || null;
    } catch {
        imageInfo.value = null;
    }
};
const loadInspect = async () => {
    const res = await inspect({ id: containerName.value, type: 'container', detail: '' });
    const data = typeof res.data === 'string' ? JSON.parse(res.data) : res.data;
    inspectData.value = data;
    rawJson.value = JSON.stringify(data, null, 2);
    restartModel.value = data?.HostConfig?.RestartPolicy?.Name || 'no';
    if (!containerID.value && data?.Id) {
        containerID.value = data.Id;
    }
};
const loadRow = async () => {
    const res = await searchContainer({
        name: containerName.value,
        state: 'all',
        page: 1,
        pageSize: 50,
        filters: '',
        orderBy: 'name',
        order: 'ascending',
    });
    const row = (res.data.items || []).find((item: any) => item.name === containerName.value);
    listRow.value = row || null;
};
const loadAll = async () => {
    if (!containerName.value) {
        return;
    }
    loading.value = true;
    try {
        await Promise.all([loadInspect(), loadRow()]);
        await loadImageInspect();
    } finally {
        loading.value = false;
    }
};

const onClose = () => {
    // closing the drawer only discards the detail view
};
const acceptParams = (params: { name: string; containerID: string }) => {
    containerName.value = params.name;
    containerID.value = params.containerID;
    inspectData.value = null;
    imageInfo.value = null;
    listRow.value = null;
    ignored.value = false;
    checking.value = false;
    ignoring.value = false;
    checkResult.value = '';
    jsonVisible.value = false;
    drawerVisible.value = true;
    // 打开详情页即自动检测一次镜像更新（静默，不弹提示，仅更新角标）
    void loadAll().then(() => {
        void onCheckUpdate(true);
    });
};
const refreshLater = () => {
    setTimeout(() => {
        void loadAll();
    }, 1500);
};
const operate = (operation: string) => {
    const label = i18n.global.t('container.' + operation);
    ElMessageBox.confirm(i18n.global.t('container.operatorHelper', [label]), label, {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'info',
    })
        .then(async () => {
            const taskID = newUUID();
            await containerOperator({ names: [containerName.value], operation, taskID });
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
            taskLogRef.value?.openWithTaskID(taskID);
            refreshLater();
        })
        .catch(() => {});
};
const onDelete = () => {
    const label = i18n.global.t('container.remove');
    ElMessageBox.confirm(i18n.global.t('container.operatorHelper', [label]), label, {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'warning',
    })
        .then(async () => {
            const taskID = newUUID();
            await containerOperator({ names: [containerName.value], operation: 'remove', taskID });
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
            drawerVisible.value = false;
        })
        .catch(() => {});
};
const onEdit = () => {
    emit('edit', containerName.value);
    drawerVisible.value = false;
};
const onUpgrade = () => {
    upgradeDialogRef.value?.acceptParams({
        container: containerName.value,
        image: imageName.value,
        fromApp: Boolean(listRow.value?.isFromApp),
        latestVersion: listRow.value?.latestVersion,
        hasUpdate: Boolean(listRow.value?.hasUpdate),
    });
};
const onTerminal = () => {
    terminalDialogRef.value?.acceptParams({
        containerID: containerID.value,
        title: i18n.global.t('menu.container') + ' ' + containerName.value,
    });
};
const onOpenFolder = () => {
    fileBrowserRef.value?.acceptParams({
        containerID: containerID.value,
        title: i18n.global.t('menu.container') + ' ' + containerName.value,
        workingDir: inspectData.value?.Config?.WorkingDir || '/',
    });
};
const onLog = () => {
    logDialogRef.value?.acceptParams({ containerID: containerID.value, container: containerName.value });
};
const onMonitor = () => {
    monitorDialogRef.value?.acceptParams({ containerID: containerID.value, container: containerName.value });
};
const onExport = () => {
    backupRef.value?.acceptParams({ type: 'container', name: containerName.value, detailName: '' });
};
const onMakeImage = () => {
    commitDialogRef.value?.acceptParams({ containerID: containerID.value, containerName: containerName.value });
};
const onCopyContainer = () => {
    const target = `${containerName.value}-copy`;
    ElMessageBox.confirm(i18n.global.t('container.copyHelper', [target]), i18n.global.t('container.copy'), {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'info',
    })
        .then(async () => {
            loading.value = true;
            try {
                const res = await loadContainerInfo(containerName.value);
                const info = res.data;
                info.name = target;
                info.exposedPorts = [];
                info.taskID = newUUID();
                await createContainer(info);
                MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
                taskLogRef.value?.openWithTaskID(info.taskID);
            } catch {
                // The HTTP layer displays the failure message.
            } finally {
                loading.value = false;
            }
        })
        .catch(() => {});
};
const onRedeploy = () => {
    ElMessageBox.confirm(
        i18n.global.t('container.redeployHelper', [containerName.value]),
        i18n.global.t('container.redeploy'),
        {
            confirmButtonText: i18n.global.t('commons.button.confirm'),
            cancelButtonText: i18n.global.t('commons.button.cancel'),
            type: 'warning',
        },
    )
        .then(async () => {
            loading.value = true;
            try {
                const res = await loadContainerInfo(containerName.value);
                const info = res.data;
                info.taskID = newUUID();
                await updateContainer(info);
                MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
                taskLogRef.value?.openWithTaskID(info.taskID);
                refreshLater();
            } catch {
                // The HTTP layer displays the failure message.
            } finally {
                loading.value = false;
            }
        })
        .catch(() => {});
};
const onNetworkManage = () => {
    router.push('/containers/network');
};
const onRestartPolicyChange = (value: string) => {
    const prev = inspectData.value?.HostConfig?.RestartPolicy?.Name || 'no';
    ElMessageBox.confirm(i18n.global.t('container.restartPolicyHelper'), i18n.global.t('container.restartPolicy'), {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'warning',
    })
        .then(async () => {
            loading.value = true;
            try {
                const res = await loadContainerInfo(containerName.value);
                const info = res.data;
                info.restartPolicy = value;
                info.taskID = newUUID();
                await updateContainer(info);
                MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
                taskLogRef.value?.openWithTaskID(info.taskID);
                refreshLater();
            } catch {
                restartModel.value = prev;
            } finally {
                loading.value = false;
            }
        })
        .catch(() => {
            restartModel.value = prev;
        });
};
const onGearCommand = (command: string) => {
    if (command === 'check') {
        void onCheckUpdate();
    }
    if (command === 'ignore') {
        void onIgnoreUpdate();
    }
};
const onCheckUpdate = async (silent = false) => {
    if (!containerID.value || checking.value) {
        return;
    }
    checking.value = true;
    try {
        const res = await checkContainerImageUpdate(containerID.value);
        const data = res.data;
        ignored.value = false;
        if (listRow.value) {
            listRow.value.hasUpdate = data.hasUpdate;
            listRow.value.latestVersion = data.latestVersion;
            listRow.value.targetImage = data.targetImage;
        }
        if (data.checkStatus === 'failed' || data.checkError) {
            checkResult.value = 'failed';
            if (!silent) {
                MsgWarning(data.checkError || i18n.global.t('container.checkUpdateFailed'));
            }
        } else if (data.checkStatus === 'skipped') {
            checkResult.value = '';
            if (!silent) {
                MsgWarning(i18n.global.t('container.checkUpdateSkipped'));
            }
        } else if (data.hasUpdate) {
            checkResult.value = 'available';
            if (!silent) {
                MsgWarning(i18n.global.t('container.updateFound', [data.latestVersion]));
            }
        } else {
            checkResult.value = 'latest';
            if (!silent) {
                MsgSuccess(i18n.global.t('container.updateNotFound'));
            }
        }
    } catch {
        checkResult.value = 'failed';
    } finally {
        checking.value = false;
    }
};
const onIgnoreUpdate = async () => {
    if (!containerID.value || ignoring.value) {
        return;
    }
    ignoring.value = true;
    try {
        await ignoreContainerImageUpdate(containerID.value);
        ignored.value = true;
        checkResult.value = '';
        if (listRow.value) {
            listRow.value.hasUpdate = false;
        }
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    } catch (error) {
        MsgError(error as string);
    } finally {
        ignoring.value = false;
    }
};
const openPort = (label: string) => {
    const arrow = label.indexOf(' -> ');
    let port = '';
    if (arrow !== -1) {
        port = label.slice(0, arrow).split(':').pop() || '';
    } else {
        port = label.split('/')[0];
    }
    if (!port) {
        return;
    }
    window.open(`http://${panelHost}:${port}`, '_blank', 'noopener,noreferrer');
};
const jumpToFile = (path: string) => {
    if (path) {
        routerToFileWithPath(path);
    }
};
const openJson = () => {
    jsonVisible.value = true;
};
const copyRawJson = () => {
    copyText(rawJson.value);
};

defineExpose({ acceptParams });
</script>

<style scoped lang="scss">
.container-detail {
    // 详情页键值表底色：直接取「弹出窗口背景色」（--el-bg-color-overlay，抽屉即弹层），
    // 与弹出窗完全同色、不做任何混色。修改主题的弹出窗背景色时，此处同步变化。
    --detail-kv-bg: var(--el-bg-color-overlay);
    padding: 4px 8px 32px;
}

.detail-section {
    margin-bottom: 34px;
}

.section-head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-bottom: 14px;
}

.section-icon {
    font-size: 15px;
    color: var(--el-text-color-regular);

    svg {
        width: 1em;
        height: 1em;
    }
}

.section-title {
    font-size: 15px;
    color: var(--el-text-color-primary);
}

.section-sep {
    color: var(--el-text-color-secondary);
}

.state-tag {
    display: inline-flex;
    align-items: center;
    gap: 4px;
}

.state-icon {
    font-size: 12px;
}

.time-sep {
    margin: 0 4px;
    color: var(--el-text-color-secondary);
}

.state-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background-color: currentcolor;
}

.action-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px;
}

.btn-group {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;

    & + .btn-group {
        padding-left: 12px;
        border-left: 1px solid var(--el-border-color-lighter);
    }

    :deep(.el-button + .el-button) {
        margin-left: 0;
    }
}

// 删除：实心红底 + 纯白文字（#FF4D4F）
// 需压过 Element Plus 的 .el-button--danger，故加同层类提高优先级。
.delete-solid.el-button--danger,
.delete-solid {
    --el-button-bg-color: #ff4d4f;
    --el-button-border-color: #ff4d4f;
    --el-button-text-color: #ffffff;
    --el-button-hover-bg-color: #ff7875;
    --el-button-hover-border-color: #ff7875;
    --el-button-hover-text-color: #ffffff;
    --el-button-active-bg-color: #f5222d;
    --el-button-active-border-color: #f5222d;
    --el-button-active-text-color: #ffffff;
}

// 停止 / 重新部署：描边按钮，文字为 #FF4D4F，无底色（去掉 is-plain 的浅红底）
// 需压过 Element Plus 的 .el-button--danger.is-plain，故加同层类提高优先级。
.danger-ghost.el-button--danger.is-plain,
.danger-ghost {
    --el-button-bg-color: transparent;
    --el-button-text-color: #ff4d4f;
    --el-button-border-color: #ff4d4f;
    --el-button-hover-text-color: #ff4d4f;
    --el-button-hover-border-color: #ff7875;
    --el-button-hover-bg-color: #fff1f0;
    --el-button-active-text-color: #ff4d4f;
    --el-button-active-border-color: #f5222d;
    --el-button-active-bg-color: #fff1f0;
}

// 详情页描边按钮（重命名以外的常规按钮）：文字与图标统一为 #1F1F1F，描边保持不变。
// 实心蓝（编辑/终端）、实心红（删除）、描边红（停止/重新部署）不在调整范围内。
.btn-group :deep(.el-button:not(.el-button--primary):not(.delete-solid):not(.danger-ghost)) {
    --el-button-text-color: #1f1f1f;
    --el-button-hover-text-color: #1f1f1f;
    --el-button-active-text-color: #1f1f1f;
}

.dashed-btn {
    border-style: dashed;
}

.port-list {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
}

.port-chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 28px;
    padding: 0 10px;
    font-size: 14px;
    border: 1px solid var(--el-border-color);
    border-radius: 4px;

    &.is-mapped {
        color: var(--el-color-primary);
        border-color: var(--el-color-primary);
        cursor: pointer;
    }

    &.is-unmapped {
        color: var(--el-color-warning);
        border-color: var(--el-color-warning);
    }
}

.port-link-icon {
    font-size: 14px;
}

.copy-row {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
}

.cell-sep {
    width: 1px;
    height: 14px;
    margin: 0 6px;
    background-color: var(--el-border-color);
}

.inline-icon {
    cursor: pointer;
    color: var(--el-text-color-secondary);

    &:hover {
        color: var(--el-color-primary);
    }
}

.mono {
    font-family: var(--el-font-family-mono, monospace);
    font-size: 14px;
}

.break-all {
    overflow-wrap: anywhere;
}

.empty-text {
    color: var(--el-text-color-secondary);
}

.time-line {
    line-height: 22px;
}

.restart-select {
    width: 240px;
    font-size: 14px;

    :deep(.el-select__wrapper) {
        font-size: 14px;
    }
}

.env-block {
    width: 100%;
}

.env-row {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
    padding: 7px 0;
    border-bottom: 1px solid var(--el-border-color-lighter);

    &:last-child {
        border-bottom: none;
    }
}

.env-key {
    padding: 0 6px;
    font-size: 14px;
    line-height: 20px;
    color: var(--el-text-color-primary);
    background-color: var(--detail-kv-bg);
    border-radius: 3px;
}

.env-eq {
    color: var(--el-text-color-secondary);
}

.env-val {
    overflow-wrap: anywhere;
}

.kv-grid {
    display: grid;
    width: 100%;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 4px;
    overflow: hidden;
    font-size: 14px;
    font-weight: 400;
}

.kv-grid-key,
.kv-grid-val {
    padding: 6px 10px;
    border-bottom: 1px solid var(--el-border-color-lighter);
    line-height: 20px;
    min-width: 0;
    overflow-wrap: anywhere;
    word-break: break-word;
    white-space: normal;
}

.kv-grid-key {
    background-color: transparent;
    color: var(--el-text-color-regular);
    font-weight: 400;
    border-right: 1px solid var(--el-border-color-lighter);
}

.kv-grid > :nth-last-child(1),
.kv-grid > :nth-last-child(2):nth-child(odd) {
    border-bottom: 0;
}

.kv-grid-cell {
    &:nth-child(odd) {
        border-right: 1px solid var(--el-border-color-lighter);
    }
}

.network-grid {
    grid-template-columns: 160px minmax(0, 1fr);
}

.mount-grid {
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);

    > :nth-last-child(-n + 2) {
        border-bottom: 0;
    }
}

.label-grid {
    grid-template-columns: minmax(0, 220px) minmax(0, 1fr);
}

.link-text {
    color: var(--panel-link-text-color, var(--el-color-primary));
    cursor: pointer;
}

.sub-label {
    font-size: 14px;
    font-weight: 400;
    color: var(--el-text-color-regular);
}

.update-group {
    display: inline-flex;
    align-items: center;

    > .el-button {
        margin-left: 0;
        border-top-right-radius: 0;
        border-bottom-right-radius: 0;
    }

    .gear-btn {
        padding: 0 8px;
        margin-left: -1px;
        border-top-left-radius: 0;
        border-bottom-left-radius: 0;
    }
}

.gear-wrapper {
    position: relative;
    display: inline-flex;
}

.gear-badge {
    position: absolute;
    top: -9px;
    right: -12px;
    padding: 0 5px;
    font-size: 10px;
    line-height: 16px;
    border-radius: 8px;
    white-space: nowrap;
    color: #fff;
    background-color: var(--el-color-danger);

    &.is-info {
        background-color: var(--el-color-info);
    }

    &.is-success {
        background-color: var(--el-color-success);
    }

    &.is-warning {
        background-color: var(--el-color-warning);
    }
}

:deep(.el-descriptions__body) {
    font-size: 14px;
}

:deep(.el-descriptions__label) {
    width: 220px;
    font-weight: 400;
    background-color: transparent;
}

/* 带边框的描述列表：label 单元格默认吃 --el-fill-color-light 的灰底，
   这里显式跟随弹出窗口背景色，与 DPanel 的键值表一致 */
:deep(.el-descriptions__body .el-descriptions__table.is-bordered .el-descriptions__label),
:deep(.el-descriptions__body .el-descriptions__table.is-bordered .el-descriptions__cell.is-bordered-label) {
    background-color: var(--panel-popup-bg-color, var(--el-fill-color-blank));
}

:deep(.el-descriptions__content) {
    font-weight: 400;
    overflow-wrap: anywhere;
}

:deep(.el-descriptions__cell) {
    font-weight: 400;
}

/* 详情信息区域文字统一为近黑 #1F1F1F；表格边框/底色保持不变，复制图标颜色不受影响 */
.detail-desc :deep(.el-descriptions__content),
.kv-grid-key,
.kv-grid-val,
.env-key,
.env-val {
    color: #1f1f1f;
}

.restart-select :deep(.el-select__selected-item) {
    color: #1f1f1f;
}

/* 挂载源路径保留可点击链接色 */
.link-text {
    color: var(--panel-link-text-color, var(--el-color-primary));
}
</style>
