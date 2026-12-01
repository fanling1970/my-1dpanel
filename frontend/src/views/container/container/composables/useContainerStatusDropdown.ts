import { ref } from 'vue';

/**
 * 容器列表状态下拉菜单的展开控制。
 *
 * 采用惰性渲染：只有当前展开的那一行才挂载下拉菜单，
 * 避免数百个容器同时渲染 dropdown 造成性能开销。
 *
 * 逻辑抽取自 container/index.vue，行为与应用位置保持不变。
 */
export const useContainerStatusDropdown = () => {
    const activeDropdownContainerId = ref('');

    const handleStatusDropdownVisibleChange = (containerID: string, visible: boolean) => {
        if (visible) {
            activeDropdownContainerId.value = containerID;
            return;
        }
        if (activeDropdownContainerId.value === containerID) {
            activeDropdownContainerId.value = '';
        }
    };

    return {
        activeDropdownContainerId,
        handleStatusDropdownVisibleChange,
    };
};
