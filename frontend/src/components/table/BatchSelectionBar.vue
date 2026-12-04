<template>
    <div :class="barClass">
        <div class="batch-selection-left" v-permission>
            <el-badge :value="selects.length" :hidden="selects.length === 0" :offset="[2, 2]">
                <el-button :disabled="selects.length === 0" @click="$emit('cancel')">
                    {{ $t('container.cancelSelect') }}
                </el-button>
            </el-badge>
            <el-dropdown trigger="click" :disabled="selects.length === 0" @command="onCommand">
                <el-button type="primary" :disabled="selects.length === 0">
                    {{ $t('container.batchOperate') }}
                    <el-icon class="el-icon--right"><ArrowDown /></el-icon>
                </el-button>
                <template #dropdown>
                    <slot name="dropdown" />
                </template>
            </el-dropdown>
        </div>
        <div class="batch-selection-right">
            <el-button
                class="batch-delete-btn"
                type="danger"
                :disabled="selects.length === 0"
                @click="$emit('batchDelete')"
            >
                {{ $t('container.batchDelete') }}
            </el-button>
            <slot name="right" />
        </div>
    </div>
</template>

<script lang="ts" setup>
import { ArrowDown } from '@element-plus/icons-vue';

withDefaults(
    defineProps<{
        selects: any[];
        /** Extra / overriding class for the outer bar container. */
        barClass?: string;
    }>(),
    {
        barClass: 'batch-selection-bar',
    },
);

const emit = defineEmits<{
    (e: 'cancel'): void;
    (e: 'command', command: string): void;
    (e: 'batchDelete'): void;
}>();

const onCommand = (command: string) => emit('command', command);
</script>

<style scoped lang="scss">
.batch-selection-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-top: 20px;
}
.batch-selection-left,
.batch-selection-right {
    display: flex;
    align-items: center;
    gap: 12px;
}
.batch-delete-btn:not(.is-disabled) {
    --el-button-bg-color: #ff4d4f;
    --el-button-border-color: #ff4d4f;
    --el-button-hover-bg-color: #ff7875;
    --el-button-hover-border-color: #ff7875;
    --el-button-active-bg-color: #d9363e;
    --el-button-active-border-color: #d9363e;
}
</style>

<!-- Dropdown menus are teleported to <body>, so these item helpers are global. -->
<style lang="scss">
.menu-item-danger {
    color: var(--el-color-danger);
}
.menu-group-title {
    padding: 4px 16px;
    color: var(--el-text-color-secondary);
    font-size: 12px;
    line-height: 20px;
    cursor: default;
    pointer-events: none;
}
</style>
