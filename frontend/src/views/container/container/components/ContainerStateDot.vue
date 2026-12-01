<template>
    <el-tooltip :content="tooltip" placement="top">
        <span class="container-state-dot" :class="`is-${stateKey}`"></span>
    </el-tooltip>
</template>

<script lang="ts" setup>
import { computed } from 'vue';

/**
 * 容器状态色点。
 *
 * 用于列表名称前与详情抽屉标题，让状态在行内一眼可辨：
 * 运行中为绿色、暂停/重启中为橙色、异常与已停止为灰红色。
 */
const props = defineProps<{ state?: string; tooltip?: string }>();

const STATE_KEYS = ['running', 'paused', 'restarting', 'removing', 'created', 'dead', 'exited'] as const;

const stateKey = computed(() => {
    const value = (props.state || '').toLowerCase();
    const matched = STATE_KEYS.find((item) => value.includes(item));
    return matched || 'unknown';
});

const tooltip = computed(() => props.tooltip || props.state || '');
</script>

<style scoped lang="scss">
.container-state-dot {
    display: inline-block;
    flex: none;
    width: 8px;
    height: 8px;
    margin-right: 6px;
    vertical-align: middle;
    border-radius: 50%;
    background-color: var(--el-text-color-placeholder);

    &.is-running {
        background-color: var(--el-color-success);
        box-shadow: 0 0 0 3px var(--el-color-success-light-8);
    }
    &.is-restarting,
    &.is-paused {
        background-color: var(--el-color-warning);
        box-shadow: 0 0 0 3px var(--el-color-warning-light-8);
    }
    &.is-dead {
        background-color: var(--el-color-danger);
        box-shadow: 0 0 0 3px var(--el-color-danger-light-8);
    }
    &.is-exited,
    &.is-created,
    &.is-removing {
        background-color: var(--el-color-info);
    }
}
</style>
