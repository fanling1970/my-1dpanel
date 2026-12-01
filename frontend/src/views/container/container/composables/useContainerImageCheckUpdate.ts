import { onActivated, onBeforeUnmount, onDeactivated, onMounted, ref, watch } from 'vue';
import {
    getContainerImageCheckUpdateStatus,
    runContainerImageCheckUpdate,
    setContainerImageCheckUpdateSchedule,
    type ContainerImageCheckUpdateStatus,
} from '@/api/modules/container';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { MsgSuccess, MsgWarning } from '@/utils/message';
import i18n from '@/lang';

/**
 * 容器镜像「检查更新」的状态轮询与命令执行。
 *
 * 逻辑抽取自 container/index.vue，行为保持不变：
 * - 页面挂载/激活时轮询，卸载/失活时停止；标签页隐藏时暂停
 * - 运行中 10s 轮询、空闲 60s 轮询
 * - 切换节点时清空状态并重新开始轮询
 */
export const useContainerImageCheckUpdate = (options: {
    loadContainers: (background?: boolean, column?: any) => Promise<void>;
    openTaskLog: (taskID: string) => void;
}) => {
    const { loadContainers, openTaskLog } = options;
    const { currentNode } = useGlobalStore();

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
            if (generation === imageCheckUpdateGeneration && node === currentNode.value)
                restartImageCheckUpdatePolling();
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

    return {
        imageCheckUpdateStatus,
        imageCheckUpdateBusy,
        onImageCheckUpdateCommand,
    };
};
