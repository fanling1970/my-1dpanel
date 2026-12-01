<template>
    <el-drawer
        v-model="visible"
        size="50%"
        :direction="drawerDirection"
        :close-on-click-modal="form.closeLayer === 'single'"
        :close-on-press-escape="form.escClose"
        :with-header="false"
        :destroy-on-close="true"
        append-to-body
        class="base-theme-drawer"
    >
        <div class="base-theme-header">
            <span class="base-theme-title">{{ $t('setting.baseThemeStyle') }}</span>
            <div class="base-theme-actions">
                <el-button link icon="RefreshRight" @click="onReset" />
                <el-button link icon="Close" @click="visible = false" />
            </div>
        </div>

        <div class="base-theme-body">
            <el-row :gutter="24">
                <el-col :xs="24" :sm="8">
                    <div class="field-label">{{ $t('setting.themeSkin') }}</div>
                    <el-radio-group v-model="form.skin" @change="onChange">
                        <el-radio-button value="light">{{ $t('setting.light') }}</el-radio-button>
                        <el-radio-button value="dark">{{ $t('setting.dark') }}</el-radio-button>
                        <el-radio-button value="auto">{{ $t('setting.auto') }}</el-radio-button>
                        <el-radio-button value="custom">{{ $t('setting.customColor') }}</el-radio-button>
                    </el-radio-group>
                </el-col>
                <el-col :xs="24" :sm="8">
                    <div class="field-label">{{ $t('setting.textLayout') }}</div>
                    <el-radio-group v-model="form.textLayout" @change="onChange">
                        <el-radio-button value="default">{{ $t('setting.layoutDefault') }}</el-radio-button>
                        <el-radio-button value="compact">{{ $t('setting.layoutCompact') }}</el-radio-button>
                    </el-radio-group>
                </el-col>
                <el-col :xs="24" :sm="8">
                    <div class="field-label">{{ $t('setting.themeFontSize') }}</div>
                    <el-radio-group v-model="form.fontSize" @change="onChange">
                        <el-radio-button value="small">{{ $t('setting.fontSizeSmall') }}</el-radio-button>
                        <el-radio-button value="standard">{{ $t('setting.fontSizeStandard') }}</el-radio-button>
                        <el-radio-button value="large">{{ $t('setting.fontSizeLarge') }}</el-radio-button>
                        <el-radio-button value="xlarge">{{ $t('setting.fontSizeXLarge') }}</el-radio-button>
                    </el-radio-group>
                </el-col>
            </el-row>

            <el-row :gutter="24" class="row-gap">
                <el-col :xs="24" :sm="8">
                    <div class="field-label">{{ $t('setting.leftMenu') }}</div>
                    <el-radio-group v-model="form.menuDefault" @change="onMenuDefaultChange">
                        <el-radio-button value="expand">{{ $t('setting.menuExpandDefault') }}</el-radio-button>
                        <el-radio-button value="collapse">{{ $t('setting.menuCollapseDefault') }}</el-radio-button>
                    </el-radio-group>
                </el-col>
            </el-row>

            <div class="section-title">{{ $t('setting.tableConfig') }}</div>
            <el-row :gutter="24">
                <el-col :xs="24" :sm="8">
                    <div class="field-label">{{ $t('setting.tablePageSize') }}</div>
                    <el-select v-model="form.tablePageSize" class="field-select" @change="onChange">
                        <el-option
                            v-for="size in pageSizes"
                            :key="size"
                            :value="size"
                            :label="$t('setting.perPageCount', [size])"
                        />
                    </el-select>
                </el-col>
            </el-row>

            <div class="section-title">{{ $t('setting.dialogDrawerSection') }}</div>
            <el-row :gutter="24">
                <el-col :xs="24" :sm="8">
                    <div class="field-label">{{ $t('setting.overlayStyle') }}</div>
                    <el-radio-group v-model="form.overlayStyle" @change="onChange">
                        <el-radio-button value="default">{{ $t('setting.overlayDefault') }}</el-radio-button>
                        <el-radio-button value="frosted">{{ $t('setting.overlayFrosted') }}</el-radio-button>
                        <el-radio-button value="transparent">{{ $t('setting.overlayTransparent') }}</el-radio-button>
                    </el-radio-group>
                </el-col>
                <el-col :xs="24" :sm="8">
                    <div class="field-label">{{ $t('setting.clickMaskClose') }}</div>
                    <el-radio-group v-model="form.closeLayer" @change="onChange">
                        <el-radio-button value="single">{{ $t('setting.closeSingle') }}</el-radio-button>
                        <el-radio-button value="double">{{ $t('setting.closeDouble') }}</el-radio-button>
                        <el-radio-button value="none">{{ $t('setting.closeNone') }}</el-radio-button>
                    </el-radio-group>
                </el-col>
                <el-col :xs="24" :sm="8">
                    <div class="field-label">{{ $t('setting.escCloseLabel') }}</div>
                    <el-switch v-model="form.escClose" @change="onChange" />
                </el-col>
            </el-row>

            <el-row :gutter="24" class="row-gap">
                <el-col :xs="24" :sm="8">
                    <div class="field-label">{{ $t('setting.openMode') }}</div>
                    <el-radio-group v-model="form.openMode" @change="onChange">
                        <el-radio-button value="drawer">{{ $t('setting.modeDrawer') }}</el-radio-button>
                        <el-radio-button value="dialog">{{ $t('setting.modeDialog') }}</el-radio-button>
                    </el-radio-group>
                </el-col>
                <el-col :xs="24" :sm="8">
                    <div class="field-label">{{ $t('setting.drawerPosition') }}</div>
                    <el-select
                        v-model="form.drawerPosition"
                        class="field-select"
                        :disabled="form.openMode === 'dialog'"
                        @change="onChange"
                    >
                        <el-option value="right" :label="$t('setting.positionRight')" />
                        <el-option value="left" :label="$t('setting.positionLeft')" />
                        <el-option value="top" :label="$t('setting.positionTop')" />
                        <el-option value="bottom" :label="$t('setting.positionBottom')" />
                    </el-select>
                </el-col>
            </el-row>
        </div>
    </el-drawer>
</template>

<script lang="ts" setup>
import { computed, reactive, ref } from 'vue';
import i18n from '@/lang';
import { ElMessageBox } from 'element-plus';
import { updateSetting } from '@/api/modules/setting';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { useTheme } from '@/global/use-theme';
import {
    applyMenuDefault,
    applyPanelTheme,
    defaultPanelTheme,
    normalizePanelTheme,
    useDoubleClickModalClose,
} from '@/utils/panel-theme';
import type { PanelThemeSettings } from '@/utils/panel-theme';
import { MsgError, MsgSuccess } from '@/utils/message';

const emit = defineEmits(['theme-change']);
const { globalStore, themeConfig } = useGlobalStore();
const { switchTheme } = useTheme();

const visible = ref(false);
const form = reactive<PanelThemeSettings>({ ...defaultPanelTheme });
const pageSizes = [10, 20, 50, 100];

const drawerDirection = computed(() => {
    switch (form.drawerPosition) {
        case 'left':
            return 'ltr';
        case 'top':
            return 'ttb';
        case 'bottom':
            return 'btt';
        default:
            return 'rtl';
    }
});

useDoubleClickModalClose(
    () => visible.value,
    () => {
        visible.value = false;
    },
    () => form.closeLayer,
);

const applyTheme = (theme: PanelThemeSettings) => {
    globalStore.panelTheme = theme;
    applyPanelTheme(theme);
    if (themeConfig.value.theme !== theme.skin) {
        themeConfig.value.theme = theme.skin;
        switchTheme();
    }
    emit('theme-change', theme.skin);
};

const save = async (): Promise<boolean> => {
    try {
        await updateSetting({ key: 'PanelTheme', value: JSON.stringify(form) });
        applyTheme(normalizePanelTheme(form));
        return true;
    } catch {
        MsgError(i18n.global.t('commons.msg.operationFailed'));
        return false;
    }
};

const onChange = async () => {
    await save();
};

const onMenuDefaultChange = async () => {
    if (await save()) {
        applyMenuDefault(normalizePanelTheme(form));
    }
};

const resetAndSave = async () => {
    Object.assign(form, defaultPanelTheme);
    if (await save()) {
        applyMenuDefault(normalizePanelTheme(form));
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    }
};

const onReset = () => {
    ElMessageBox.confirm(
        i18n.global.t('setting.themeRestoreDefaultHelper'),
        i18n.global.t('setting.baseThemeStyle'),
        {
            confirmButtonText: i18n.global.t('commons.button.confirm'),
            cancelButtonText: i18n.global.t('commons.button.cancel'),
        },
    )
        .then(() => resetAndSave())
        .catch(() => {});
};

const restoreDefault = () => onReset();

const acceptParams = (theme: PanelThemeSettings) => {
    Object.assign(form, normalizePanelTheme(theme));
    visible.value = true;
};

defineExpose({ acceptParams, restoreDefault });
</script>

<style scoped lang="scss">
.base-theme-drawer :deep(.el-drawer__body) {
    padding: 0;
    display: flex;
    flex-direction: column;
}
.base-theme-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 56px;
    padding: 0 20px;
    border-bottom: 1px solid var(--el-border-color-lighter);
    flex: 0 0 auto;
}
.base-theme-title {
    font-size: 16px;
    font-weight: 600;
    color: var(--el-text-color-primary);
}
.base-theme-actions {
    display: flex;
    align-items: center;
    gap: 4px;
}
.base-theme-body {
    padding: 20px 24px;
    overflow: auto;
}
.field-label {
    margin-bottom: 8px;
    font-size: 13px;
    color: var(--el-text-color-regular);
}
.field-select {
    width: 100%;
    max-width: 190px;
}
.row-gap {
    margin-top: 22px;
}
.section-title {
    margin: 26px 0 14px;
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-primary);
}
.base-theme-body :deep(.el-radio-button__inner) {
    background-color: #fff;
    border-color: var(--el-border-color);
    color: var(--el-text-color-regular);
    box-shadow: none;
}
.base-theme-body :deep(.el-radio-button__original-radio:checked + .el-radio-button__inner) {
    background-color: #ecf5ff;
    border-color: var(--el-color-primary);
    color: var(--el-color-primary);
    box-shadow: none;
}
</style>
