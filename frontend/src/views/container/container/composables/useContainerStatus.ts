import type { Container } from '@/api/interface/container';

/**
 * 判断容器操作在状态下拉 / 操作列中是否应被禁用。
 *
 * 返回 true 表示该操作当前不可用。
 *
 * 说明：本方法抽离自 container/index.vue 中原有的 checkStatus 实现，
 * 判定语义与原实现逐分支保持一致，未做行为变更（含其"任一命中即禁用"的既有约定）。
 */
export const isContainerOperationDisabled = (
    operation: string,
    opList: Container.ContainerInfo[],
): boolean => {
    if (opList.length < 1) {
        return true;
    }
    switch (operation) {
        case 'start':
            return opList.some((item) => item.state === 'running');
        case 'stop':
            return opList.some((item) => item.state === 'stopped' || item.state === 'exited');
        case 'pause':
            return opList.some((item) => item.state === 'paused' || item.state === 'exited');
        case 'unpause':
            return opList.some((item) => item.state !== 'paused');
        default:
            return false;
    }
};
