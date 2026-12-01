<template>
    <div class="logo" style="cursor: pointer" @click="goHome">
        <template v-if="isCollapse">
            <img
                v-if="customCollapsedLogoUrl || customLogoUrl"
                :src="customCollapsedLogoUrl || customLogoUrl"
                class="custom-logo"
                alt="logo"
            />
            <img
                v-else-if="themeConfig.logo && !logoLoadFailed"
                :src="`/api/v2/images/logo?t=${Date.now()}`"
                style="cursor: pointer"
                alt="logo"
                @error="logoLoadFailed = true"
            />
            <MenuLogo v-else />
        </template>
        <template v-else>
            <template v-if="customLogoUrl || customCollapsedLogoUrl || customTitle">
                <img
                    v-if="customLogoUrl || customCollapsedLogoUrl"
                    :src="customLogoUrl || customCollapsedLogoUrl"
                    class="custom-logo"
                    alt="logo"
                />
                <MenuLogo v-else />
                <span v-if="customTitle" class="logo-title">{{ customTitle }}</span>
            </template>
            <template v-else>
                <img
                    v-if="themeConfig.logoWithText && !logoWithTextLoadFailed"
                    :src="`/api/v2/images/logoWithText?t=${Date.now()}`"
                    style="cursor: pointer"
                    alt="logo"
                    @error="logoWithTextLoadFailed = true"
                />
                <PrimaryLogo v-else />
            </template>
        </template>
    </div>
</template>

<script setup lang="ts">
import { useGlobalStore } from '@/composables/useGlobalStore';
import PrimaryLogo from '@/assets/images/1panel-logo.svg?component';
import MenuLogo from '@/assets/images/1panel-menu-logo.svg?component';
import { computed, ref } from 'vue';
import { routerToNameWithQuery } from '@/utils/router';
import { resolveAssetUrl } from '@/utils/panel-theme';

defineProps<{ isCollapse: boolean }>();

const logoLoadFailed = ref(false);
const logoWithTextLoadFailed = ref(false);
const { themeConfig, globalStore } = useGlobalStore();

const customTheme = computed(() => globalStore.panelTheme?.custom);
const customLogoUrl = computed(() => resolveAssetUrl(customTheme.value?.logo || '', ''));
const customCollapsedLogoUrl = computed(() => resolveAssetUrl(customTheme.value?.logoCollapsed || '', ''));
const customTitle = computed(() => customTheme.value?.title || '');

const goHome = () => {
    routerToNameWithQuery('home', { t: Date.now() });
};
</script>

<style scoped lang="scss">
.logo {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    height: 49px;
    z-index: 1;
    img {
        object-fit: contain;
        width: 95%;
        height: 45px;
    }
    .custom-logo {
        width: auto;
        max-width: 95%;
        height: 45px;
    }
}
.logo-title {
    color: var(--panel-color-primary);
    font-size: 18px;
    font-weight: 600;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}
</style>
