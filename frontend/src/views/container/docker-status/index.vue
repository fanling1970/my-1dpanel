<template>
    <div>
        <el-alert
            v-if="isExist && !isActive && !prop.isHide"
            class="container-service-alert"
            type="warning"
            :closable="false"
            show-icon
        >
            <template #title>
                <span>{{ $t('container.serviceUnavailable') }}</span>
                <el-button type="primary" link class="bt" @click="goSetting">
                    【 {{ $t('container.setting') }} 】
                </el-button>
                <span>{{ $t('container.startIn') }}</span>
            </template>
        </el-alert>
        <NoSuchService v-if="!isExist" name="Docker" />
    </div>
</template>

<script lang="ts" setup>
import { onMounted, ref } from 'vue';
import { loadDockerStatus } from '@/api/modules/container';
import NoSuchService from '@/components/layout-content/no-such-service.vue';
import { routerToName } from '@/utils/router';

/**
 * Docker 服务状态提示。
 *
 * 原先是一张常驻的大卡片，正常运行时也会占据列表顶部空间。
 * 现在改为仅异常时出现的告警条：Docker 未运行才提示去启动，其余情况完全不占位。
 */
const prop = defineProps({
    isHide: Boolean,
});

const em = defineEmits(['search', 'mounted', 'update:is-active', 'update:is-exist', 'update:loading']);
const isActive = ref(true);
const isExist = ref(true);
const loadStatus = async () => {
    em('update:loading', true);
    await loadDockerStatus()
        .then((res) => {
            isActive.value = res.data.isActive;
            isExist.value = res.data.isExist;
            em('update:loading', false);
            em('update:is-active', isActive.value);
            em('update:is-exist', isExist.value);
            em('search');
            em('mounted');
        })
        .catch(() => {
            em('update:loading', false);
            em('update:is-active', false);
            em('update:is-exist', false);
        });
};

const goSetting = async () => {
    routerToName('ContainerSetting');
};

onMounted(() => {
    loadStatus();
});
</script>

<style scoped lang="scss">
.container-service-alert {
    margin-bottom: 10px;

    .bt {
        margin: 0 2px;
    }
}
</style>
