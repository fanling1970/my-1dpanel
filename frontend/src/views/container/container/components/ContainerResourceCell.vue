<template>
    <div class="container-resource-cell" :class="{ 'is-compact': compact }">
        <div class="resource-bars">
            <div class="resource-row">
                <span class="resource-label">CPU</span>
                <div class="resource-bar">
                    <div
                        class="resource-bar-fill"
                        :class="levelClass(stats.cpuPercent)"
                        :style="{ width: barWidth(stats.cpuPercent) }"
                    ></div>
                </div>
                <span class="resource-value">{{ formatPercent(stats.cpuPercent) }}</span>
            </div>
            <div class="resource-row">
                <span class="resource-label">{{ $t('monitor.memory') }}</span>
                <div class="resource-bar">
                    <div
                        class="resource-bar-fill"
                        :class="levelClass(stats.memoryPercent)"
                        :style="{ width: barWidth(stats.memoryPercent) }"
                    ></div>
                </div>
                <span class="resource-value">{{ formatPercent(stats.memoryPercent) }}</span>
            </div>
        </div>
        <el-popover placement="right" width="500px">
            <template #reference>
                <SvgIcon iconName="p-xiangqing" className="resource-detail-icon" />
            </template>
            <template #default>
                <el-descriptions direction="vertical" border :column="3" size="small">
                    <el-descriptions-item :label="$t('container.cpuUsage')">
                        {{ computeCPU(stats.cpuTotalUsage) }}
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.cpuTotal')">
                        {{ computeCPU(stats.systemUsage) }}
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.core')">{{ stats.percpuUsage }}</el-descriptions-item>
                    <el-descriptions-item :label="$t('container.memUsage')">
                        {{ computeSizeForDocker(stats.memoryUsage) }}
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.memCache')">
                        {{ computeSizeForDocker(stats.memoryCache) }}
                    </el-descriptions-item>
                    <el-descriptions-item :label="$t('container.memTotal')">
                        {{ computeSizeForDocker(stats.memoryLimit) }}
                    </el-descriptions-item>
                    <slot />
                </el-descriptions>
                <slot name="footer" />
            </template>
        </el-popover>
    </div>
</template>

<script lang="ts" setup>
import type { Container } from '@/api/interface/container';
import { computeCPU, computeSizeForDocker } from '@/utils/size';
import SvgIcon from '@/components/svg-icon/svg-icon.vue';

/**
 * 列表中的容器资源占用可视化。
 *
 * 相比纯文本百分比，改用细进度条 + 阈值配色，让高占用行在密集列表中更易被发现：
 * 低于 60% 为主色、60%~85% 为警告色、85% 以上为危险色。
 * 鼠标悬停右侧图标仍可查看与原先一致的详细采样数据。
 */
defineProps<{ stats: Container.ContainerListStats; compact?: boolean }>();

const clampPercent = (value?: number) => {
    if (typeof value !== 'number' || Number.isNaN(value)) {
        return 0;
    }
    return Math.min(100, Math.max(0, value));
};

const formatPercent = (value?: number) => {
    if (typeof value !== 'number' || Number.isNaN(value)) {
        return '-';
    }
    return `${value.toFixed(2)}%`;
};

const barWidth = (value?: number) => `${clampPercent(value)}%`;

const levelClass = (value?: number) => {
    const percent = clampPercent(value);
    if (percent >= 85) {
        return 'is-danger';
    }
    if (percent >= 60) {
        return 'is-warning';
    }
    return 'is-normal';
};
</script>

<style scoped lang="scss">
.container-resource-cell {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    width: 100%;
}
.resource-bars {
    flex: 1;
    min-width: 0;
}
.resource-row {
    display: flex;
    align-items: center;
    gap: 6px;
    line-height: 18px;

    & + .resource-row {
        margin-top: 2px;
    }
}
.resource-label {
    flex: none;
    width: 26px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
}
.resource-bar {
    flex: 1 1 0;
    min-width: 0;
    height: 6px;
    overflow: hidden;
    border-radius: 3px;
    background-color: var(--el-fill-color);
}
.resource-bar-fill {
    height: 100%;
    border-radius: 3px;
    transition: width 0.3s ease;

    &.is-normal {
        background-color: var(--el-color-primary);
    }
    &.is-warning {
        background-color: var(--el-color-warning);
    }
    &.is-danger {
        background-color: var(--el-color-danger);
    }
}
.resource-value {
    flex: none;
    width: 50px;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
    font-size: 12px;
    text-align: right;
    color: var(--el-text-color-regular);
}
:deep(.resource-detail-icon) {
    flex: none;
    font-size: 12px;
    cursor: pointer;
    color: var(--el-text-color-placeholder);
}
// 卡片视图的单元格只有约 1/3 卡宽，放不下「标签 + 进度条 + 百分比」单行布局，
// 改为两行：首行标签与百分比两端对齐，次行进度条独占整行，保证百分比永不被裁切。
.container-resource-cell.is-compact {
    gap: 4px;

    .resource-row {
        flex-wrap: wrap;
        row-gap: 3px;
    }
    .resource-label {
        width: auto;
    }
    .resource-value {
        width: auto;
        margin-left: auto;
    }
    .resource-bar {
        flex: 1 0 100%;
        order: 3;
    }
}
</style>
