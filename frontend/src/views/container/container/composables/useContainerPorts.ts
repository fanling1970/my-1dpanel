import { computed, ref, type Ref } from 'vue';
import type { Container } from '@/api/interface/container';
import { MsgWarning } from '@/utils/message';
import i18n from '@/lang';

/**
 * 判断端口是否为 IPv6 端口（端口弹窗的 IPv6 过滤复用该判定）。
 */
export const isIPv6Port = (port: string) => {
    const address = port.split('->')[0] || port;
    return address.includes('[') || (address.match(/:/g)?.length || 0) > 1;
};

/**
 * 容器端口列与端口弹窗的联动逻辑。
 *
 * 逻辑抽取自 container/index.vue，行为保持不变：
 * - 端口列默认只展示前 2 条，其余通过弹窗查看
 * - 可跳转端口会拉起 PortJumpDialog
 */
export const useContainerPorts = (options: { data: Ref<any[]>; dialogPortJumpRef: Ref<any> }) => {
    const { data, dialogPortJumpRef } = options;

    const networkItemsByRow = computed(
        () => new Map(data.value.map((row) => [row, (row.network || []).filter((item: string) => item?.trim())])),
    );
    const portsDialogVisible = ref(false);
    const selectedPorts = ref<string[]>([]);
    const portsDialogContainer = ref('');

    const goDashboard = async (port: any) => {
        if (port.indexOf('127.0.0.1') !== -1) {
            MsgWarning(i18n.global.t('container.unExposedPort'));
            return;
        }
        if (port.indexOf(':') === -1) {
            MsgWarning(i18n.global.t('commons.msg.errPort'));
            return;
        }
        const portEx = port.match(/:(\d+)/)[1];
        const matches = port.match(new RegExp(':', 'g'));
        const ip = matches && matches.length > 1 ? 'ipv6' : 'ipv4';
        dialogPortJumpRef.value?.acceptParams({ port: portEx, ip: ip });
    };

    const openPorts = (row: Container.ContainerInfo) => {
        selectedPorts.value = row.ports || [];
        portsDialogContainer.value = row.name;
        portsDialogVisible.value = true;
    };

    const getNetworkItems = (row: Container.ContainerInfo) => networkItemsByRow.value.get(row) || [];

    return {
        networkItemsByRow,
        portsDialogVisible,
        selectedPorts,
        portsDialogContainer,
        goDashboard,
        openPorts,
        getNetworkItems,
    };
};
