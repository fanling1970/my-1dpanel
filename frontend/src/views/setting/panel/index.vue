<template>
    <div v-loading="loading">
        <LayoutContent :title="$t('setting.panel')" :divider="true">
            <template #main>
                <el-form :model="form" :label-position="isMobile ? 'top' : 'left'" label-width="150px">
                    <el-row>
                        <el-col :span="1"><br /></el-col>
                        <el-col :xs="24" :sm="20" :md="15" :lg="12" :xl="12">
                            <el-form-item :label="$t('setting.theme')" prop="theme">
                                <div class="flex justify-center items-center sm:gap-6 gap-2">
                                    <div class="sm:contents hidden">
                                        <el-radio-group @change="onThemeChange" v-model="form.theme">
                                            <el-radio-button value="light">
                                                <span>{{ $t('setting.light') }}</span>
                                            </el-radio-button>
                                            <el-radio-button value="dark">
                                                <span>{{ $t('setting.dark') }}</span>
                                            </el-radio-button>
                                            <el-radio-button value="auto">
                                                <span>{{ $t('setting.auto') }}</span>
                                            </el-radio-button>
                                            <el-radio-button value="custom">
                                                <span>{{ $t('setting.customColor') }}</span>
                                            </el-radio-button>
                                        </el-radio-group>
                                    </div>
                                    <div class="sm:hidden block w-32 !h-[33.5px]">
                                        <el-select @change="onThemeChange" v-model="form.theme">
                                            <el-option key="light" value="light" :label="$t('setting.light')">
                                                {{ $t('setting.light') }}
                                            </el-option>
                                            <el-option key="dark" value="dark" :label="$t('setting.dark')">
                                                {{ $t('setting.dark') }}
                                            </el-option>
                                            <el-option key="auto" value="auto" :label="$t('setting.auto')">
                                                {{ $t('setting.auto') }}
                                            </el-option>
                                            <el-option key="custom" value="custom" :label="$t('setting.customColor')">
                                                {{ $t('setting.customColor') }}
                                            </el-option>
                                        </el-select>
                                    </div>
                                    <div>
                                        <el-button
                                            v-if="isXpackOrEE"
                                            @click="onChangeThemeColor"
                                            icon="Setting"
                                            class="!h-[32px] sm:!h-[33.5px]"
                                        >
                                            <span>{{ $t('container.custom') }}</span>
                                        </el-button>
                                    </div>
                                </div>
                            </el-form-item>

                            <el-form-item :label="$t('setting.baseThemeStyle')">
                                <el-radio-group :model-value="'config'">
                                    <el-radio-button value="restore" @click="onRestoreBaseTheme">
                                        <span>{{ $t('setting.themeRestoreDefault') }}</span>
                                    </el-radio-button>
                                    <el-radio-button value="config" @click="onOpenBaseTheme">
                                        <span>{{ $t('commons.button.set') }}</span>
                                    </el-radio-button>
                                </el-radio-group>
                            </el-form-item>

                            <el-form-item :label="$t('setting.customThemeStyle')">
                                <el-radio-group :model-value="'config'">
                                    <el-radio-button value="restore" @click="onRestoreCustomTheme">
                                        <span>{{ $t('setting.themeRestoreDefault') }}</span>
                                    </el-radio-button>
                                    <el-radio-button value="config" @click="onOpenCustomTheme">
                                        <span>{{ $t('commons.button.set') }}</span>
                                    </el-radio-button>
                                </el-radio-group>
                            </el-form-item>

                            <el-form-item :label="$t('setting.menuTabs')" prop="menuTabs">
                                <el-radio-group @change="onSave('MenuTabs', form.menuTabs)" v-model="form.menuTabs">
                                    <el-radio-button value="Enable">
                                        <span>{{ $t('commons.button.enable') }}</span>
                                    </el-radio-button>
                                    <el-radio-button value="Disable">
                                        <span>{{ $t('commons.button.disable') }}</span>
                                    </el-radio-button>
                                </el-radio-group>
                                <span class="input-help">{{ $t('setting.menuTabsHelper') }}</span>
                            </el-form-item>

                            <el-form-item :label="$t('setting.watermark')" v-if="isXpackOrEE" prop="watermark">
                                <el-radio-group class="w-full" @change="onChangeWatermark" v-model="form.watermarkShow">
                                    <el-radio-button value="Enable">
                                        <span>{{ $t('commons.button.enable') }}</span>
                                    </el-radio-button>
                                    <el-radio-button value="Disable">
                                        <span>{{ $t('commons.button.disable') }}</span>
                                    </el-radio-button>
                                </el-radio-group>
                                <div v-if="form.watermarkShow === 'Enable'">
                                    <div>
                                        <el-button link type="primary" @click="onChangeWatermark">
                                            {{ $t('commons.button.view') }}
                                        </el-button>
                                    </div>
                                </div>
                            </el-form-item>

                            <el-form-item :label="$t('setting.title')" prop="panelName">
                                <el-input disabled v-model="form.panelName">
                                    <template #append>
                                        <el-button icon="Setting" @click="onChangeTitle">
                                            {{ $t('commons.button.set') }}
                                        </el-button>
                                    </template>
                                </el-input>
                            </el-form-item>

                            <el-form-item :label="$t('setting.language')" prop="language">
                                <el-select
                                    class="sm:!w-1/2 !w-full"
                                    @change="onSave('Language', form.language)"
                                    v-model="form.language"
                                >
                                    <el-option
                                        v-for="option in languageOptions"
                                        :key="option.value"
                                        :value="option.value"
                                        :label="option.label"
                                    >
                                        {{ option.label }}
                                    </el-option>
                                </el-select>
                            </el-form-item>

                            <el-form-item :label="$t('setting.sessionTimeout')" prop="sessionTimeout">
                                <el-input disabled v-model.number="form.sessionTimeout">
                                    <template #append>
                                        <el-button @click="onChangeTimeout" icon="Setting">
                                            {{ $t('commons.button.set') }}
                                        </el-button>
                                    </template>
                                </el-input>
                                <span class="input-help">
                                    {{ $t('setting.sessionTimeoutHelper', [form.sessionTimeout]) }}
                                </span>
                            </el-form-item>

                            <el-form-item :label="$t('setting.systemIP')" prop="systemIP">
                                <el-input disabled v-if="form.systemIP" v-model="form.systemIP">
                                    <template #append>
                                        <el-button @click="onChangeSystemIP" icon="Setting">
                                            {{ $t('commons.button.set') }}
                                        </el-button>
                                    </template>
                                </el-input>
                                <el-input disabled v-if="!form.systemIP" v-model="unset">
                                    <template #append>
                                        <el-button @click="onChangeSystemIP" icon="Setting">
                                            {{ $t('commons.button.set') }}
                                        </el-button>
                                    </template>
                                </el-input>
                                <span class="input-help">{{ $t('setting.systemIPHelper') }}</span>
                            </el-form-item>

                            <el-form-item :label="$t('setting.proxy')" prop="proxyShow">
                                <el-input disabled v-model="form.proxyShow">
                                    <template #append>
                                        <el-button @click="onChangeProxy" icon="Setting">
                                            {{ $t('commons.button.set') }}
                                        </el-button>
                                    </template>
                                </el-input>
                            </el-form-item>

                            <el-form-item
                                v-if="!isEnterprise"
                                :label="$t('setting.developerMode')"
                                prop="developerMode"
                            >
                                <el-radio-group
                                    @change="onSave('DeveloperMode', form.developerMode)"
                                    v-model="form.developerMode"
                                >
                                    <el-radio-button value="Enable">
                                        <span>{{ $t('commons.button.enable') }}</span>
                                    </el-radio-button>
                                    <el-radio-button value="Disable">
                                        <span>{{ $t('commons.button.disable') }}</span>
                                    </el-radio-button>
                                </el-radio-group>
                                <span class="input-help">{{ $t('setting.developerModeHelper') }}</span>
                            </el-form-item>

                            <el-form-item :label="$t('setting.menuSetting')">
                                <el-button v-show="!show" @click="onChangeHideMenus" icon="Setting">
                                    {{ $t('commons.button.set') }}
                                </el-button>
                            </el-form-item>

                            <el-form-item :label="$t('setting.panelCache.title')">
                                <el-button v-show="!show" @click="cacheRef.acceptParams()" icon="Setting">
                                    {{ $t('commons.button.set') }}
                                </el-button>
                            </el-form-item>

                            <el-form-item :label="$t('setting.runtimeEnv')" prop="edition">
                                <el-button icon="Setting" @click="onChangeRegion">
                                    {{ runtimeEnvLabel() }}
                                </el-button>
                            </el-form-item>
                        </el-col>
                    </el-row>
                </el-form>
            </template>
        </LayoutContent>

        <PanelName ref="panelNameRef" @search="search()" />
        <SystemIP ref="systemIPRef" @search="search()" />
        <Proxy ref="proxyRef" @search="search()" />
        <Timeout ref="timeoutRef" @search="search()" />
        <HideMenu ref="hideMenuRef" @search="search()" />
        <CacheSettings ref="cacheRef" />
        <ThemeColor ref="themeColorRef" />
        <ThemeBase ref="themeBaseRef" @theme-change="onBaseThemeChange" />
        <ThemeCustom ref="themeCustomRef" @theme-change="onBaseThemeChange" />
        <Watermark ref="watermarkRef" @search="search()" />
        <Edition ref="editionRef" @search="search()" />

        <el-dialog
            v-model="customColorDialog"
            :title="$t('setting.customColor')"
            width="460px"
            append-to-body
            @closed="onCustomColorCancel"
        >
            <div class="custom-color-body">
                <div class="custom-color-label">{{ $t('setting.customColorMode') }}</div>
                <el-radio-group v-model="customColorMode">
                    <el-radio-button value="dark">{{ $t('setting.customColorDarkBase') }}</el-radio-button>
                    <el-radio-button value="light">{{ $t('setting.customColorLightBase') }}</el-radio-button>
                    <el-radio-button value="solid">{{ $t('setting.customColorSolidBase') }}</el-radio-button>
                </el-radio-group>
                <div class="custom-color-label">{{ $t('setting.customColorBase') }}</div>
                <div class="custom-color-picker-row">
                    <el-color-picker v-model="customColorValue" :predefine="customPresetColors" />
                    <el-input v-model="customColorValue" />
                </div>
                <div class="custom-color-help">{{ $t('setting.customColorHelper') }}</div>
                <div class="custom-color-preview">
                    <div class="preview-item">
                        <span class="preview-swatch" :style="{ background: palette['--panel-color-primary'] }" />
                        <span>{{ $t('setting.brandColor') }}</span>
                    </div>
                    <div class="preview-item">
                        <span class="preview-swatch" :style="{ background: palette['--panel-project-bg-color'] }" />
                        <span>{{ $t('setting.projectBgColor') }}</span>
                    </div>
                    <div class="preview-item">
                        <span class="preview-swatch" :style="{ background: palette['--panel-window-bg-color'] }" />
                        <span>{{ $t('setting.mainBgColor') }}</span>
                    </div>
                    <div class="preview-item">
                        <span class="preview-swatch" :style="{ background: palette['--panel-popup-bg-color'] }" />
                        <span>{{ $t('setting.popupBgColor') }}</span>
                    </div>
                    <div class="preview-item">
                        <span class="preview-swatch" :style="{ background: palette['--panel-text-color'] }" />
                        <span>{{ $t('setting.baseTextColor') }}</span>
                    </div>
                    <div class="preview-item">
                        <span class="preview-swatch" :style="{ background: palette['--panel-link-text-color'] }" />
                        <span>{{ $t('setting.linkTextColor') }}</span>
                    </div>
                </div>
            </div>
            <template #footer>
                <el-button @click="customColorDialog = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="primary" :loading="customColorSaving" @click="onCustomColorConfirm">
                    {{ $t('commons.button.confirm') }}
                </el-button>
            </template>
        </el-dialog>
    </div>
</template>

<script lang="ts" setup>
import { applyPanelCacheSettings } from '@/utils/panel-cache';
import { computed, ref, reactive, onMounted } from 'vue';
import { ElForm, ElMessageBox } from 'element-plus';
import { getSettingInfo, updateSetting, getSystemAvailable, getAgentSettingInfo } from '@/api/modules/setting';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { useTheme } from '@/global/use-theme';
import { MsgSuccess } from '@/utils/message';
import ThemeColor from '@/views/setting/panel/theme-color/index.vue';
import ThemeBase from '@/views/setting/panel/theme-base/index.vue';
import ThemeCustom from '@/views/setting/panel/theme-custom/index.vue';
import {
    applyPanelTheme,
    applyPanelThemeSetting,
    defaultPanelTheme,
    deriveThemePalette,
    normalizePanelTheme,
} from '@/utils/panel-theme';
import Watermark from '@/views/setting/panel/watermark/index.vue';
import Edition from '@/views/setting/panel/edition/index.vue';
import Timeout from '@/views/setting/panel/timeout/index.vue';
import PanelName from '@/views/setting/panel/name/index.vue';
import SystemIP from '@/views/setting/panel/systemip/index.vue';
import Proxy from '@/views/setting/panel/proxy/index.vue';
import CacheSettings from '@/views/setting/panel/cache/index.vue';
import HideMenu from '@/views/setting/panel/hidemenu/index.vue';
import { getXpackProxyDocker } from '@/extensions/xpack';
import { getXpackSetting, updateXpackSettingByKey } from '@/utils/xpack';
import { setPrimaryColor } from '@/utils/theme';
import { codeEditorThemeStorageKey } from '@/utils/code-editor-theme';
import i18n from '@/lang';

const {
    docWithRegion,
    globalStore,
    isEnterprise,
    isIntl,
    isMobile,
    isXpackOrEE,
    menuAccordion,
    openMenuTabs,
    themeConfig,
    watermark,
    watermarkShow,
} = useGlobalStore();

const loading = ref(false);
const customColorDialog = ref(false);
const customColorValue = ref(defaultPanelTheme.customColor);
const customColorMode = ref<'dark' | 'light' | 'solid'>('dark');
const customColorSaving = ref(false);
const palette = computed(() => deriveThemePalette(customColorValue.value, customColorMode.value));
const customPresetColors = [
    '#3d8eff',
    '#2f6bff',
    '#00b8a9',
    '#4caf50',
    '#8bc34a',
    '#ffb020',
    '#ff7a45',
    '#ff5252',
    '#e2324f',
    '#b39ddb',
    '#7c4dff',
    '#26c6da',
    '#607d8b',
    '#795548',
];

const { switchTheme } = useTheme();

interface ThemeColor {
    light: string;
    dark: string;
    themePredefineColors: {
        light: string[];
        dark: string[];
    };
}

const form = reactive({
    panelName: '',
    theme: '',
    watermark: '',
    watermarkShow: '',
    themeColor: {} as ThemeColor,
    menuTabs: '',
    menuAccordion: '',
    language: '',
    sessionTimeout: 0,
    docSource: 'withByRegion',
    edition: '',
    developerMode: '',
    systemIP: '',

    proxyShow: '',
    proxyUrl: '',
    proxyType: '',
    proxyPort: '',
    proxyUser: '',
    proxyPasswd: '',
    proxyPasswdKeep: '',
    proxyDocker: '',

    hideMenu: '',
});

const show = ref();

const panelNameRef = ref();
const systemIPRef = ref();
const proxyRef = ref();
const timeoutRef = ref();
const hideMenuRef = ref();
const cacheRef = ref();
const watermarkRef = ref();
const themeColorRef = ref();
const themeBaseRef = ref();
const themeCustomRef = ref();
const editionRef = ref();
const unset = ref(i18n.global.t('setting.unSetting'));

const languageOptions = ref([
    { value: 'zh', label: '中文(简体)' },
    { value: 'zh-Hant', label: '中文(繁體)' },
    ...(!isIntl.value ? [{ value: 'en', label: 'English' }] : []),
    { value: 'ja', label: '日本語' },
    { value: 'pt-BR', label: 'Português (Brasil)' },
    { value: 'ko', label: '한국어' },
    { value: 'ru', label: 'Русский' },
    { value: 'ms', label: 'Bahasa Melayu' },
    { value: 'tr', label: 'Turkish' },
    { value: 'es-ES', label: 'España - Español' },
    { value: 'fa', label: 'فارسی' },
    { value: 'lo', label: 'ພາສາລາວ' },
]);

if (isIntl.value) {
    languageOptions.value.unshift({ value: 'en', label: 'English' });
}

const search = async () => {
    const agentRes = await getAgentSettingInfo();
    form.systemIP = agentRes.data.systemIP;

    const res = await getSettingInfo();
    form.theme = res.data.theme;
    form.menuTabs = res.data.menuTabs;
    form.menuAccordion = res.data.menuAccordion || 'Disable';
    menuAccordion.value = form.menuAccordion === 'Enable';
    applyPanelCacheSettings(res.data.panelCache);
    applyPanelThemeSetting(res.data.panelTheme);
    form.panelName = res.data.panelName;
    form.language = res.data.language;
    form.sessionTimeout = Number(res.data.sessionTimeout || 0);
    form.docSource = res.data.docSource || 'withByRegion';
    form.edition = res.data.edition;
    docWithRegion.value = form.docSource === 'withByRegion';
    isIntl.value = form.edition === 'intl';

    form.proxyUrl = res.data.proxyUrl;
    form.proxyType = res.data.proxyType;
    form.proxyPort = res.data.proxyPort;
    form.proxyShow = form.proxyUrl ? form.proxyUrl + ':' + form.proxyPort : unset.value;
    form.proxyUser = res.data.proxyUser;
    form.proxyPasswd = res.data.proxyPasswd;
    form.proxyPasswdKeep = res.data.proxyPasswdKeep;

    form.developerMode = res.data.developerMode;
    form.hideMenu = res.data.hideMenu;

    if (isXpackOrEE.value) {
        const [xpackRes, proxyDockerRes] = await Promise.all([
            getXpackSetting(),
            getXpackProxyDocker().catch(() => null),
        ]);
        if (xpackRes) {
            form.theme = xpackRes.data.theme || themeConfig.value.theme || 'light';
            form.themeColor = JSON.parse(xpackRes.data.themeColor || '{"light":"#005eeb","dark":"#F0BE96"}');
            themeConfig.value.themeColor = xpackRes.data.themeColor
                ? xpackRes.data.themeColor
                : '{"light":"#005eeb","dark":"#F0BE96"}';
            themeConfig.value.theme = form.theme;
            form.watermark = xpackRes.data.watermark;
            form.watermarkShow = xpackRes.data.watermarkShow;
            try {
                watermark.value = JSON.parse(xpackRes.data.watermark);
            } catch {
                watermark.value = null;
            }
        }
        form.proxyDocker = proxyDockerRes?.data?.proxyDocker || '';
    } else {
        themeConfig.value.theme = form.theme;
    }
};

const onChangeTitle = () => {
    panelNameRef.value.acceptParams({ panelName: form.panelName });
};
const onChangeTimeout = () => {
    timeoutRef.value.acceptParams({ sessionTimeout: form.sessionTimeout });
};
const onChangeSystemIP = () => {
    systemIPRef.value.acceptParams({ systemIP: form.systemIP });
};
const onChangeProxy = () => {
    proxyRef.value.acceptParams({
        url: form.proxyUrl,
        type: form.proxyType,
        port: form.proxyPort,
        user: form.proxyUser,
        passwd: form.proxyPasswd,
        passwdKeep: form.proxyPasswdKeep,
        proxyDocker: form.proxyDocker,
    });
};

const onChangeHideMenus = () => {
    hideMenuRef.value.acceptParams({
        hideMenu: form.hideMenu,
        menuAccordion: form.menuAccordion,
    });
};

const onChangeRegion = () => {
    editionRef.value.acceptParams({ edition: form.edition, docSource: form.docSource });
};

const runtimeEnvLabel = () => {
    const editionLabel = form.edition === 'cn' ? i18n.global.t('setting.cn') : i18n.global.t('setting.intl');
    const docSourceLabel = i18n.global.t(`setting.${form.docSource || 'withByRegion'}`);
    return `${editionLabel} / ${docSourceLabel}`;
};

const onOpenBaseTheme = () => {
    themeBaseRef.value.acceptParams(globalStore.panelTheme);
};

const onRestoreBaseTheme = () => {
    themeBaseRef.value.restoreDefault();
};

const onBaseThemeChange = (skin: string) => {
    form.theme = skin;
};

const onOpenCustomTheme = () => {
    themeCustomRef.value.acceptParams(globalStore.panelTheme);
};

const onRestoreCustomTheme = () => {
    themeCustomRef.value.restoreDefault();
};

const onChangeThemeColor = () => {
    const themeColor: ThemeColor = JSON.parse(themeConfig.value.themeColor);
    themeColorRef.value.acceptParams({ themeColor: themeColor, theme: themeConfig.value.theme });
};

const onChangeWatermark = async () => {
    if (form.watermarkShow === 'Enable') {
        watermarkRef.value.acceptParams(form.watermark);
        return;
    }
    ElMessageBox.confirm(i18n.global.t('setting.watermarkCloseHelper'), i18n.global.t('setting.watermark'), {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
    })
        .then(async () => {
            loading.value = true;
            await updateXpackSettingByKey('WatermarkShow', 'Disable')
                .then(() => {
                    loading.value = false;
                    watermark.value = null;
                    watermarkShow.value = false;
                    search();
                    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
                })
                .catch(() => {
                    loading.value = false;
                });
        })
        .catch(() => {
            form.watermarkShow = 'Enable';
        });
};

const onThemeChange = (val: string) => {
    if (val === 'custom') {
        const current = normalizePanelTheme(globalStore.panelTheme);
        customColorValue.value = current.customColor || defaultPanelTheme.customColor;
        customColorMode.value = current.customColorMode;
        customColorDialog.value = true;
        return;
    }
    onSave('Theme', val);
};

const onCustomColorCancel = () => {
    if (themeConfig.value.theme !== 'custom') {
        form.theme = themeConfig.value.theme;
    }
};

const onCustomColorConfirm = async () => {
    if (!/^#[0-9a-fA-F]{6}$/.test(customColorValue.value)) {
        return;
    }
    const theme = normalizePanelTheme(globalStore.panelTheme);
    theme.skin = 'custom';
    theme.customColor = customColorValue.value;
    theme.customColorMode = customColorMode.value;
    customColorSaving.value = true;
    try {
        await updateSetting({ key: 'PanelTheme', value: JSON.stringify(theme) });
        globalStore.panelTheme = theme;
        applyPanelTheme(theme);
        await onSave('Theme', 'custom');
        customColorDialog.value = false;
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    } finally {
        customColorSaving.value = false;
    }
};

const handleThemeChange = async (val: string) => {
    localStorage.removeItem(codeEditorThemeStorageKey);
    themeConfig.value.theme = val;
    const panelTheme = normalizePanelTheme(globalStore.panelTheme);
    panelTheme.skin = val as typeof panelTheme.skin;
    globalStore.panelTheme = panelTheme;
    applyPanelTheme(panelTheme);
    switchTheme();
    if (isXpackOrEE.value) {
        await updateXpackSettingByKey('Theme', val);
        if (val === 'custom') {
            return;
        }
        let color: string;
        const themeColor: ThemeColor = JSON.parse(themeConfig.value.themeColor);
        if (val === 'auto') {
            const prefersDark = window.matchMedia('(prefers-color-scheme: dark)');
            color = prefersDark.matches ? themeColor.dark : themeColor.light;
        } else {
            color = val === 'dark' ? themeColor.dark : themeColor.light;
        }
        themeConfig.value.primary = color;
        setPrimaryColor(color);
    }
};
const onSave = async (key: string, val: any) => {
    loading.value = true;
    let param = {
        key: key,
        value: val + '',
    };
    try {
        await updateSetting(param);
        switch (key) {
            case 'Theme':
                handleThemeChange(val);
                break;
            case 'MenuTabs':
                openMenuTabs.value = val === 'Enable';
                break;
            case 'MenuAccordion':
                menuAccordion.value = val === 'Enable';
                break;
            case 'Language':
                await globalStore.updateLanguage(val);
                location.reload();
                break;
        }
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        search();
    } catch (error) {
        loading.value = false;
        return false;
    }
    loading.value = false;
    return true;
};

onMounted(() => {
    search();
    getSystemAvailable();
});
</script>

<style scoped lang="scss">
:deep(.el-radio-group) {
    min-width: max-content;
}
.custom-color-body {
    display: flex;
    flex-direction: column;
    gap: 12px;
}
.custom-color-label {
    font-size: 13px;
    color: var(--el-text-color-regular);
}
.custom-color-picker-row {
    display: flex;
    align-items: center;
    gap: 12px;
}
.custom-color-picker-row :deep(.el-color-picker__trigger) {
    width: 40px;
    height: 40px;
}
.custom-color-picker-row :deep(.el-input) {
    width: 160px;
}
.custom-color-help {
    margin: 0;
    font-size: 12px;
    color: var(--el-text-color-secondary);
    line-height: 1.6;
}
.custom-color-preview {
    display: flex;
    flex-wrap: wrap;
    gap: 14px;
    padding: 12px;
    border: 1px solid var(--el-border-color);
    border-radius: 6px;
}
.preview-item {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--el-text-color-regular);
}
.preview-swatch {
    width: 18px;
    height: 18px;
    border-radius: 4px;
    border: 1px solid var(--el-border-color);
}
</style>
