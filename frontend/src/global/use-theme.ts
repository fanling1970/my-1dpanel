import { useGlobalStore } from '@/composables/useGlobalStore';
import GlobalStore from '@/store/modules/global';
import { isSolidDarkBase } from '@/utils/panel-theme-default';
import { setPrimaryColor } from '@/utils/theme';

let themeListenerInitialized = false;

export const useTheme = () => {
    const { isXpackOrEE, themeConfig } = useGlobalStore();

    const switchTheme = () => {
        const rawTheme = themeConfig.value.theme;
        let itemTheme = rawTheme;
        if (itemTheme === 'auto') {
            const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
            itemTheme = prefersDark ? 'dark' : 'light';
        }
        const customColorMode = GlobalStore().panelTheme?.customColorMode;
        const customColor = GlobalStore().panelTheme?.customColor || '';
        const customMode =
            customColorMode === 'light' || (customColorMode === 'solid' && !isSolidDarkBase(customColor))
                ? 'light'
                : 'dark';
        if (itemTheme === 'custom') {
            // 自定义颜色沿用所选明/暗基底的整套根节点令牌机制。
            itemTheme = customMode;
        }
        document.documentElement.className = itemTheme === 'dark' ? 'dark' : 'light';
        document.documentElement.dataset.theme = rawTheme === 'custom' ? 'custom' : itemTheme;
        document.documentElement.dataset.customMode = customMode;
        if (isXpackOrEE.value && themeConfig.value.themeColor && rawTheme !== 'custom') {
            try {
                const themeColor = JSON.parse(themeConfig.value.themeColor);
                const color = itemTheme === 'dark' ? themeColor.dark : themeColor.light;

                if (color) {
                    themeConfig.value.primary = color;
                    setPrimaryColor(color);
                }
            } catch (e) {
                console.error('Failed to parse themeColor', e);
            }
        }
    };

    const ensureSystemThemeListener = () => {
        if (themeListenerInitialized || typeof window === 'undefined') {
            return;
        }

        const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
        const onSystemThemeChange = () => {
            if (themeConfig.value.theme === 'auto') {
                switchTheme();
            }
        };

        mediaQuery.addEventListener('change', onSystemThemeChange);
        themeListenerInitialized = true;
    };

    ensureSystemThemeListener();

    return {
        switchTheme,
    };
};
