<template>
    <DialogPro v-model="visible" :title="`${$t('commons.table.port')} - ${container}`" size="small">
        <template #content>
            <div class="container-port-dialog-filters">
                <el-input v-model="portFilter" clearable :placeholder="$t('commons.button.search')" />
                <el-checkbox border v-model="showIPv6Ports">IPv6</el-checkbox>
            </div>
            <div v-if="filteredPorts.length" class="container-port-dialog">
                <el-tooltip v-for="item in filteredPorts" :key="item" :content="item" v-bind="TABLE_TOOLTIP_OPTIONS">
                    <el-button
                        :icon="item.indexOf('->') !== -1 ? 'Position' : undefined"
                        :type="item.indexOf('->') !== -1 ? 'primary' : undefined"
                        link
                        size="small"
                        @click="item.indexOf('->') !== -1 && emit('jump', item)"
                    >
                        {{ item }}
                    </el-button>
                </el-tooltip>
            </div>
            <el-empty v-else :image-size="80" />
        </template>
    </DialogPro>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue';
import { TABLE_TOOLTIP_OPTIONS } from '@/components/table/shared';
import { isIPv6Port } from '../composables/useContainerPorts';

/**
 * 容器端口「查看全部」弹窗。
 *
 * 模板抽取自 container/index.vue 中的端口 DialogPro 块，包含原有的
 * 关键字过滤与 IPv6 端口开关，交互与展示保持一致。
 */
const props = withDefaults(
    defineProps<{
        modelValue: boolean;
        container?: string;
        ports?: string[];
    }>(),
    {
        container: '',
        ports: () => [],
    },
);

const emit = defineEmits<{
    (e: 'update:modelValue', value: boolean): void;
    (e: 'jump', port: string): void;
}>();

const visible = computed({
    get: () => props.modelValue,
    set: (value: boolean) => emit('update:modelValue', value),
});

const portFilter = ref('');
const showIPv6Ports = ref(true);

const filteredPorts = computed(() => {
    const keyword = portFilter.value.trim().toLowerCase();
    return (props.ports || []).filter((port) => {
        if (!showIPv6Ports.value && isIPv6Port(port)) {
            return false;
        }
        return !keyword || port.toLowerCase().includes(keyword);
    });
});
</script>

<style scoped lang="scss">
.container-port-dialog-filters {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 12px;

    .el-input {
        flex: 1;
    }
}
.container-port-dialog {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
    text-align: left;

    :deep(.el-button) {
        width: 100%;
        margin-left: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }
}
</style>
