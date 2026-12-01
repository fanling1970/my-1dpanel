<template>
    <DrawerPro v-model="visible" :header="$t('container.imageInspectTitle')" size="large" @close="onClosed">
        <div v-loading="loading" class="image-detail">
            <el-empty v-if="!loading && !info" :description="$t('container.imageInspectEmpty')" />
            <template v-else-if="info">
                <section class="detail-section">
                    <div class="section-head">
                        <el-icon class="section-icon"><Setting /></el-icon>
                        <span class="section-title">{{ $t('container.imageInspectManage') }}</span>
                        <div class="head-actions">
                            <el-button v-permission size="small" icon="Download" @click="emit('update')">
                                {{ $t('container.imageInspectRefresh') }}
                            </el-button>
                            <el-button
                                v-if="showActions"
                                v-permission
                                size="small"
                                icon="CirclePlus"
                                @click="emit('retag')"
                            >
                                {{ $t('container.imageInspectAddTag') }}
                            </el-button>
                        </div>
                    </div>
                </section>

                <section class="detail-section">
                    <div class="section-head">
                        <el-icon class="section-icon"><CollectionTag /></el-icon>
                        <span class="section-title">{{ $t('container.imageInspectTagList') }}</span>
                    </div>
                    <div v-if="tagList.length" class="tag-list">
                        <div v-for="tag in tagList" :key="tag" class="tag-row">
                            <span class="tag-text">{{ tag }}</span>
                            <CopyButton :content="tag" />
                            <template v-if="showActions">
                                <el-button v-permission link type="primary" @click="emit('push', tag)">
                                    {{ $t('container.push') }}
                                </el-button>
                                <el-button v-permission link type="danger" @click="emit('delete', tag)">
                                    {{ $t('commons.button.delete') }}
                                </el-button>
                            </template>
                        </div>
                    </div>
                    <span v-else class="empty-text">-</span>
                </section>

                <section class="detail-section">
                    <div class="section-head">
                        <el-icon class="section-icon"><List /></el-icon>
                        <span class="section-title">{{ $t('container.imageInspectDetail') }}</span>
                    </div>
                    <div class="kv-grid detail-grid">
                        <div class="kv-grid-key">ID</div>
                        <div class="kv-grid-val">
                            <div class="copy-row">
                                <span class="mono break-all">{{ shortId }}</span>
                                <CopyButton v-if="info.id" :content="info.id" />
                            </div>
                        </div>
                        <div class="kv-grid-key">{{ $t('container.imageInspectParent') }}</div>
                        <div class="kv-grid-val">
                            <span class="mono">{{ info.parent || '-' }}</span>
                        </div>
                        <div class="kv-grid-key">{{ $t('container.size') }}</div>
                        <div class="kv-grid-val">{{ formatSize(info.size) }}</div>
                        <div class="kv-grid-key">{{ $t('commons.table.createdAt') }}</div>
                        <div class="kv-grid-val">{{ info.created || '-' }}</div>
                        <div class="kv-grid-key">{{ $t('container.imageInspectBuildInfo') }}</div>
                        <div class="kv-grid-val">{{ buildInfo }}</div>
                        <div class="kv-grid-key">{{ $t('container.label') }}</div>
                        <div class="kv-grid-val">
                            <div v-if="labelList.length" class="label-grid">
                                <template v-for="item in labelList" :key="item.key">
                                    <div class="label-key">{{ item.key }}</div>
                                    <div class="label-val break-all">{{ item.value }}</div>
                                </template>
                            </div>
                            <span v-else>-</span>
                        </div>
                    </div>
                </section>

                <section class="detail-section">
                    <div class="section-head">
                        <el-icon class="section-icon"><Document /></el-icon>
                        <span class="section-title">{{ $t('container.imageInspectDockerfile') }}</span>
                    </div>
                    <div class="kv-grid detail-grid">
                        <div class="kv-grid-key">CMD</div>
                        <div class="kv-grid-val">
                            <span class="mono">{{ joinField(info.cmd) }}</span>
                        </div>
                        <div class="kv-grid-key">ENTRYPOINT</div>
                        <div class="kv-grid-val">
                            <span class="mono">{{ joinField(info.entrypoint) }}</span>
                        </div>
                        <div class="kv-grid-key">EXPOSE</div>
                        <div class="kv-grid-val">
                            <span class="mono">{{ joinField(info.exposedPorts) }}</span>
                        </div>
                        <div class="kv-grid-key">VOLUME</div>
                        <div class="kv-grid-val">
                            <span class="mono">{{ joinField(info.volumes) }}</span>
                        </div>
                        <div class="kv-grid-key">{{ $t('container.env') }}</div>
                        <div class="kv-grid-val">
                            <div v-if="envList.length" class="env-list">
                                <div v-for="item in envList" :key="item.key" class="env-row">
                                    <span class="env-key">{{ item.key }}</span>
                                    <span class="env-eq">=</span>
                                    <span class="env-val mono break-all">{{ item.value }}</span>
                                    <CopyButton :content="item.value" />
                                </div>
                            </div>
                            <span v-else>-</span>
                        </div>
                    </div>
                </section>

                <section class="detail-section">
                    <div class="section-head">
                        <el-icon class="section-icon"><Files /></el-icon>
                        <span class="section-title">{{ $t('container.imageInspectLayers') }}</span>
                    </div>
                    <el-table :data="layers" border size="small" class="layers-table">
                        <el-table-column :label="$t('container.imageInspectSizeColumn')" width="96">
                            <template #default="{ row }">
                                {{ row.size ? formatSize(row.size) : '-' }}
                            </template>
                        </el-table-column>
                        <el-table-column :label="$t('container.imageInspectTimeColumn')" width="170">
                            <template #default="{ row }">
                                {{ formatTime(row.time) }}
                            </template>
                        </el-table-column>
                        <el-table-column :label="$t('container.imageInspectMessageColumn')" min-width="280">
                            <template #default="{ row, $index }">
                                <div class="msg-cell">
                                    <span class="mono msg-text">
                                        {{ expanded[$index] ? row.message : clip(row.message) }}
                                    </span>
                                    <el-button
                                        v-if="isLong(row.message)"
                                        link
                                        type="primary"
                                        size="small"
                                        @click="toggleMessage($index)"
                                    >
                                        {{
                                            expanded[$index]
                                                ? $t('container.imageInspectCollapse')
                                                : $t('container.imageInspectExpand')
                                        }}
                                    </el-button>
                                </div>
                            </template>
                        </el-table-column>
                        <el-table-column :label="$t('container.imageInspectLayerColumn')" min-width="150">
                            <template #default="{ row }">
                                <span class="mono">{{ layerText(row.layer) }}</span>
                            </template>
                        </el-table-column>
                    </el-table>
                    <span v-if="!layers.length" class="empty-text">-</span>
                </section>
            </template>
        </div>
    </DrawerPro>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue';
import type { Container } from '@/api/interface/container';
import { inspectContainerImage } from '@/api/modules/container';
import { computeSize2 } from '@/utils/size';

const props = withDefaults(
    defineProps<{
        showActions?: boolean;
    }>(),
    { showActions: false },
);

const emit = defineEmits<{
    (e: 'push', tag: string): void;
    (e: 'delete', tag: string): void;
    (e: 'retag'): void;
    (e: 'update'): void;
}>();

const visible = ref(false);
const loading = ref(false);
const info = ref<(Container.ImageInspectInfo & { parent?: string }) | null>(null);
const imageName = ref('');
const expanded = ref<Record<number, boolean>>({});

const tagList = computed(() => (info.value?.repoTags || []).filter((tag) => tag && !tag.includes('<none>')));

const shortId = computed(() => {
    const value = (info.value?.id || '').replace('sha256:', '');
    return value.substring(0, 12) || '-';
});

const buildInfo = computed(() => {
    const os = info.value?.os;
    const arch = info.value?.architecture;
    return os && arch ? `Docker ${os} ${arch}` : '-';
});

const labelList = computed(() => {
    const labels = info.value?.labels || {};
    return Object.keys(labels).map((key) => ({ key, value: labels[key] }));
});

const envList = computed(() =>
    (info.value?.env || []).map((env) => {
        const index = env.indexOf('=');
        return index > 0
            ? { key: env.substring(0, index), value: env.substring(index + 1) }
            : { key: env, value: '' };
    }),
);

const layers = computed(() => info.value?.history || []);

const joinField = (list?: string[]): string => (list && list.length ? list.join(' ') : '-');

const formatSize = (size: number): string => (size ? computeSize2(size).replace(/\s/g, '') : '-');

const formatTime = (value: string): string => {
    if (!value) {
        return '-';
    }
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) {
        return value;
    }
    const pad = (num: number) => String(num).padStart(2, '0');
    return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(
        date.getMinutes(),
    )}:${pad(date.getSeconds())}`;
};

const layerText = (value: string): string => (!value || value === '<missing>' ? '-' : value);

const isLong = (message?: string): boolean => (message?.length || 0) > 80;

const clip = (message?: string): string => {
    if (!message) {
        return '-';
    }
    return message.length > 80 ? `${message.substring(0, 80)}…` : message;
};

const toggleMessage = (index: number) => {
    expanded.value[index] = !expanded.value[index];
};

const load = async () => {
    if (!imageName.value) {
        return;
    }
    loading.value = true;
    try {
        const res = await inspectContainerImage(imageName.value);
        info.value = res.data;
    } catch {
        info.value = null;
    } finally {
        loading.value = false;
    }
};

const acceptParams = (name: string) => {
    imageName.value = name;
    info.value = null;
    expanded.value = {};
    visible.value = true;
    load();
};

const onClosed = () => {
    imageName.value = '';
    info.value = null;
    expanded.value = {};
};

defineExpose({ acceptParams, reload: load });
</script>

<style scoped lang="scss">
.image-detail {
    // 键值区底色：以「弹出窗口背景色」为底微混「基础文本」，默认 ≈ DPanel 的 #FAFAFA，
    // 随主题「弹出窗口背景色 / 基础文本」联动，避免硬编码。
    --detail-kv-bg: var(--el-fill-color-lighter);
    --detail-kv-bg: color-mix(in srgb, var(--el-bg-color-overlay) 97.5%, var(--el-text-color-primary));
    padding: 4px 8px 32px;
}

.detail-section {
    margin-bottom: 30px;
}

.section-head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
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

.head-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-left: 4px;
}

.tag-list {
    display: flex;
    flex-direction: column;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 4px;
    overflow: hidden;
    font-size: 14px;
}

.tag-row {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    padding: 6px 10px;
    border-bottom: 1px solid var(--el-border-color-lighter);

    &:last-child {
        border-bottom: none;
    }
}

.tag-text {
    font-family: var(--el-font-family-mono, monospace);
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

.detail-grid {
    grid-template-columns: 220px minmax(0, 1fr);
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
    background-color: #fff;
    color: var(--el-text-color-regular);
    font-weight: 400;
    border-right: 1px solid var(--el-border-color-lighter);
}

.kv-grid > :nth-last-child(1),
.kv-grid > :nth-last-child(2):nth-child(odd) {
    border-bottom: 0;
}

.label-grid {
    display: grid;
    grid-template-columns: minmax(0, 220px) minmax(0, 1fr);
    font-size: 14px;
}

.label-key,
.label-val {
    padding: 4px 0;
    min-width: 0;
    overflow-wrap: anywhere;
    word-break: break-word;
}

.label-key {
    color: var(--el-text-color-regular);
    padding-right: 10px;
}

.env-list {
    display: flex;
    flex-direction: column;
}

.env-row {
    display: flex;
    align-items: flex-start;
    flex-wrap: wrap;
    gap: 6px;
    padding: 5px 0;
    border-bottom: 1px solid var(--el-border-color-lighter);

    &:last-child {
        border-bottom: none;
    }
}

.env-key {
    padding: 0 6px;
    line-height: 20px;
    color: var(--el-text-color-primary);
    background-color: var(--detail-kv-bg);
    border-radius: 3px;
}

.env-eq {
    color: var(--el-text-color-secondary);
}

.env-val {
    flex: 1;
    min-width: 0;
}

.copy-row {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
}

.mono {
    font-family: var(--el-font-family-mono, monospace);
    font-size: 14px;
    overflow-wrap: anywhere;
}

.break-all {
    word-break: break-all;
}

.empty-text {
    color: var(--el-text-color-secondary);
    font-size: 14px;
}

.layers-table {
    width: 100%;
    font-size: 14px;

    :deep(.el-table__cell) {
        font-weight: 400;
    }

    :deep(.el-table__header th) {
        background-color: #fff;
        color: var(--el-text-color-regular);
        font-weight: 400;
    }
}

.msg-cell {
    display: flex;
    align-items: flex-start;
    gap: 8px;
}

.msg-text {
    flex: 1;
    min-width: 0;
    white-space: pre-wrap;
}
</style>
