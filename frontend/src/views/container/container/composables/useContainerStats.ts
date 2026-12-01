import { ref, type Ref } from 'vue';
import { containerItemStats } from '@/api/modules/container';

/**
 * 列表需要与资源采样同步刷新的字段。
 */
export const CONTAINER_STAT_FIELDS = [
    'cpuTotalUsage',
    'systemUsage',
    'cpuPercent',
    'percpuUsage',
    'memoryCache',
    'memoryUsage',
    'memoryLimit',
    'memoryPercent',
] as const;

export type ContainerStatusTag = { key: string; count: number };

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

/**
 * 容器列表行数据、资源采样与状态标签的合并逻辑。
 *
 * 逻辑抽取自 container/index.vue，行为保持不变：
 * - 列表刷新时按 containerID 复用原有行对象，避免表格整行重建
 * - 资源采样结果按 containerID 回填，未变化字段不触发更新
 * - 已停止的容器不再产生采样，需要清零其历史占用
 */
export const useContainerStats = (options: { data: Ref<any[]> }) => {
    const { data } = options;
    const tags = ref<ContainerStatusTag[]>([]);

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
            for (const field of CONTAINER_STAT_FIELDS) {
                if (container[field] !== stat[field]) {
                    container[field] = stat[field];
                }
            }
        }
    };

    /**
     * 已停止的容器不再产生采样，清零其上一次的资源占用，避免展示陈旧数据。
     */
    const resetStoppedStats = () => {
        for (const row of data.value) {
            if (row.state !== 'running') {
                for (const field of CONTAINER_STAT_FIELDS) {
                    row[field] = 0;
                }
            }
        }
    };

    const updateTags = (status: Record<string, any>) => {
        const nextTags: ContainerStatusTag[] = [];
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

    /**
     * 按需加载单行容器的磁盘占用（读写层与根文件系统）。
     */
    const loadSize = async (row: any) => {
        containerItemStats(row.containerID).then((res) => {
            row.sizeRw = res.data.sizeRw || 0;
            row.sizeRootFs = res.data.sizeRootFs || 0;
            row.hasLoadSize = true;
        });
    };

    return {
        tags,
        syncContainerRows,
        applyStatsToRows,
        resetStoppedStats,
        updateTags,
        loadSize,
    };
};
