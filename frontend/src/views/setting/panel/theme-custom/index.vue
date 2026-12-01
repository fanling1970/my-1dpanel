<template>
    <component
        :is="isDialog ? ElDialog : ElDrawer"
        v-model="visible"
        :width="isDialog ? '50%' : undefined"
        :size="isDialog ? undefined : '50%'"
        :direction="isDialog ? undefined : drawerDirection"
        :with-header="false"
        :close-on-click-modal="form.closeLayer === 'single'"
        :close-on-press-escape="form.escClose"
        :destroy-on-close="true"
        append-to-body
        :class="isDialog ? 'theme-custom-container theme-custom-dialog' : 'theme-custom-container'"
    >
        <div class="tc-header">
            <span class="tc-title">{{ $t('setting.customThemeStyle') }}</span>
            <div class="tc-actions">
                <el-button link :icon="QuestionFilled" @click="helpVisible = true" />
                <el-button link :icon="RefreshRight" @click="onReset" />
                <el-button link :icon="Close" @click="onCancel" />
            </div>
        </div>

        <div class="tc-body">
            <div class="tc-section">
                <div class="tc-section-head">
                    <span class="tc-section-title">{{ $t('setting.themeColorScheme') }}</span>
                    <el-switch v-model="form.custom.colorEnabled" @change="preview" />
                </div>
                <div v-if="form.custom.colorEnabled" class="tc-color-rows">
                    <div class="tc-color-row">
                        <div class="tc-field">
                            <div class="tc-label">
                                <span>{{ $t('setting.brandColor') }}</span>
                                <el-tooltip placement="top" :content="$t('setting.brandColorHelper')">
                                    <el-icon class="tc-info"><InfoFilled /></el-icon>
                                </el-tooltip>
                            </div>
                            <ColorField v-model="form.custom.brandColor" @update:model-value="preview" />
                        </div>
                    </div>
                    <div class="tc-color-row">
                        <div class="tc-field">
                            <div class="tc-label">{{ $t('setting.mainBgColor') }}</div>
                            <ColorField v-model="form.custom.mainBgColor" @update:model-value="preview" />
                        </div>
                        <div class="tc-field">
                            <div class="tc-label">{{ $t('setting.popupBgColor') }}</div>
                            <ColorField v-model="form.custom.popupBgColor" @update:model-value="preview" />
                        </div>
                    </div>
                    <div class="tc-color-row">
                        <div class="tc-field">
                            <div class="tc-label">{{ $t('setting.baseTextColor') }}</div>
                            <ColorField v-model="form.custom.textColor" @update:model-value="preview" />
                        </div>
                        <div class="tc-field">
                            <div class="tc-label">{{ $t('setting.linkTextColor') }}</div>
                            <ColorField v-model="form.custom.linkColor" @update:model-value="preview" />
                        </div>
                        <div class="tc-field">
                            <div class="tc-label">{{ $t('setting.borderColor') }}</div>
                            <ColorField v-model="form.custom.borderColor" @update:model-value="preview" />
                        </div>
                    </div>
                </div>
            </div>

            <div class="tc-section">
                <div class="tc-section-head">
                    <span class="tc-section-title">{{ $t('setting.themeStyle') }}</span>
                    <el-switch v-model="form.custom.styleEnabled" @change="preview" />
                </div>
                <div v-if="form.custom.styleEnabled" class="tc-style-grid">
                    <div class="tc-field">
                        <div class="tc-label">{{ $t('setting.wireframe') }}</div>
                        <el-switch v-model="form.custom.wireframe" @change="preview" />
                    </div>
                    <div class="tc-field">
                        <div class="tc-label">{{ $t('setting.borderRadius') }}</div>
                        <el-slider v-model="form.custom.radius" :min="0" :max="24" show-input @change="preview" />
                    </div>
                </div>
            </div>

            <div class="tc-section">
                <div class="tc-section-title">{{ $t('setting.themePanelSection') }}</div>
                <el-form label-width="120px" class="tc-form">
                    <el-form-item :label="$t('setting.panelTitle')">
                        <el-input v-model="form.custom.title" maxlength="64" />
                    </el-form-item>
                    <el-form-item :label="$t('setting.panelDescription')">
                        <div class="tc-field-full">
                            <el-input v-model="form.custom.description" maxlength="64" />
                            <div class="tc-hint">{{ $t('setting.panelDescriptionHint') }}</div>
                        </div>
                    </el-form-item>
                    <el-form-item :label="$t('setting.logoWithText')">
                        <UploadField
                            v-model="form.custom.logo"
                            kind="logo"
                            accept=".png,.jpg,.jpeg,.svg"
                            :max-size="2 * 1024 * 1024"
                            :hint="$t('setting.logoWithTextHint')"
                        />
                    </el-form-item>
                    <el-form-item :label="$t('setting.logoCollapsed')">
                        <UploadField
                            v-model="form.custom.logoCollapsed"
                            kind="logoCollapsed"
                            accept=".png,.jpg,.jpeg,.svg"
                            :max-size="2 * 1024 * 1024"
                            :hint="$t('setting.logoCollapsedHint')"
                        />
                    </el-form-item>
                    <el-form-item :label="$t('setting.panelFavicon')">
                        <UploadField
                            v-model="form.custom.favicon"
                            kind="favicon"
                            accept=".png,.jpg,.jpeg,.svg,.ico"
                            :max-size="1024 * 1024"
                            :hint="$t('setting.panelFaviconHint')"
                        />
                    </el-form-item>
                    <el-form-item :label="$t('setting.panelBackground')">
                        <div class="tc-stack">
                            <UploadField
                                v-model="form.custom.bgImage"
                                kind="background"
                                accept=".png,.jpg,.jpeg,.svg"
                                :max-size="10 * 1024 * 1024"
                                :hint="$t('setting.backgroundColorHint')"
                                @update:model-value="preview"
                            />
                            <UploadField
                                v-model="form.custom.bgVideo"
                                kind="background"
                                accept=".mp4"
                                :max-size="50 * 1024 * 1024"
                                :hint="$t('setting.backgroundHint')"
                                @update:model-value="preview"
                            />
                            <el-input
                                v-model="form.custom.bgImageUrl"
                                :placeholder="$t('setting.remoteUrlOptional') + ' (Image)'"
                                @change="preview"
                            />
                            <el-input
                                v-model="form.custom.bgVideoUrl"
                                :placeholder="$t('setting.remoteUrlOptional') + ' (MP4)'"
                                @change="preview"
                            />
                        </div>
                    </el-form-item>
                    <el-form-item :label="$t('setting.panelFooterLinks')">
                        <div class="tc-links">
                            <div v-for="(link, index) in form.custom.footerLinks" :key="index" class="tc-link-row">
                                <el-input
                                    v-model="link.label"
                                    maxlength="32"
                                    :placeholder="$t('setting.footerLinkLabel')"
                                />
                                <el-input
                                    v-model="link.url"
                                    maxlength="512"
                                    :placeholder="$t('setting.footerLinkUrl')"
                                />
                                <el-button
                                    link
                                    type="danger"
                                    :icon="Delete"
                                    @click="removeLink(index)"
                                />
                            </div>
                            <el-button
                                link
                                type="primary"
                                :icon="Plus"
                                :disabled="form.custom.footerLinks.length >= 10"
                                @click="addLink"
                            >
                                {{ $t('setting.addFooterLink') }}
                            </el-button>
                        </div>
                    </el-form-item>
                    <el-form-item :label="$t('setting.panelCopyright')">
                        <el-input v-model="form.custom.copyright" maxlength="256" />
                    </el-form-item>
                </el-form>
            </div>

            <div class="tc-section">
                <div class="tc-section-title">{{ $t('setting.themeLoginSection') }}</div>
                <el-form label-width="120px" class="tc-form">
                    <el-form-item :label="$t('setting.loginLogo')">
                        <UploadField
                            v-model="form.custom.loginLogo"
                            kind="loginLogo"
                            accept=".png,.jpg,.jpeg,.gif,.svg"
                            :max-size="2 * 1024 * 1024"
                            :hint="$t('setting.loginLogoHint')"
                        />
                    </el-form-item>
                    <el-form-item :label="$t('setting.loginBackground')">
                        <div class="tc-stack">
                            <UploadField
                                v-model="form.custom.loginBgImage"
                                kind="loginBackground"
                                accept=".png,.jpg,.jpeg,.gif,.svg"
                                :max-size="10 * 1024 * 1024"
                                :hint="$t('setting.loginBackgroundHint')"
                            />
                            <UploadField
                                v-model="form.custom.loginBgVideo"
                                kind="loginBackground"
                                accept=".mp4"
                                :max-size="50 * 1024 * 1024"
                                :hint="$t('setting.backgroundHint')"
                            />
                            <el-input
                                v-model="form.custom.loginBgImageUrl"
                                :placeholder="$t('setting.remoteUrlOptional') + ' (Image)'"
                            />
                            <el-input
                                v-model="form.custom.loginBgVideoUrl"
                                :placeholder="$t('setting.remoteUrlOptional') + ' (MP4)'"
                            />
                        </div>
                    </el-form-item>
                </el-form>
            </div>
        </div>

        <div class="tc-footer">
            <el-button @click="onCancel">{{ $t('commons.button.cancel') }}</el-button>
            <el-button type="primary" @click="onConfirm">{{ $t('commons.button.confirm') }}</el-button>
        </div>
    </component>

    <el-dialog v-model="helpVisible" :title="$t('setting.customThemeStyle')" width="520px" append-to-body>
        <div class="tc-help">{{ $t('setting.customThemeHelp') }}</div>
    </el-dialog>
</template>

<script lang="ts" setup>
import { computed, reactive, ref } from 'vue';
import { ElDialog, ElDrawer, ElMessageBox } from 'element-plus';
import { Close, Delete, InfoFilled, Plus, QuestionFilled, RefreshRight } from '@element-plus/icons-vue';
import i18n from '@/lang';
import { updateSetting } from '@/api/modules/setting';
import { useGlobalStore } from '@/composables/useGlobalStore';
import {
    applyPanelTheme,
    applyPanelTitle,
    defaultPanelCustomTheme,
    defaultPanelTheme,
    normalizePanelTheme,
    useDoubleClickModalClose,
} from '@/utils/panel-theme';
import type { PanelThemeSettings } from '@/utils/panel-theme';
import { MsgError, MsgSuccess } from '@/utils/message';
import ColorField from './color-field.vue';
import UploadField from './upload-field.vue';

const emit = defineEmits(['theme-change']);
const { globalStore } = useGlobalStore();

const visible = ref(false);
const helpVisible = ref(false);
const form = reactive<PanelThemeSettings>({ ...defaultPanelTheme, custom: { ...defaultPanelCustomTheme } });
let savedTheme: PanelThemeSettings = normalizePanelTheme(defaultPanelTheme);

const clone = <T>(value: T): T => JSON.parse(JSON.stringify(value)) as T;

const isDialog = computed(() => form.openMode === 'dialog');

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
    () => onCancel(),
    () => form.closeLayer,
);

const applyTheme = (theme: PanelThemeSettings) => {
    globalStore.panelTheme = theme;
    applyPanelTheme(theme);
};

const preview = () => {
    const previewTheme = normalizePanelTheme(
        clone({
            ...form,
            custom: {
                ...form.custom,
                title: savedTheme.custom.title,
                description: savedTheme.custom.description,
                logo: savedTheme.custom.logo,
                logoCollapsed: savedTheme.custom.logoCollapsed,
                favicon: savedTheme.custom.favicon,
            },
        }),
    );
    applyTheme(previewTheme);
};

const save = async (theme: PanelThemeSettings): Promise<boolean> => {
    try {
        await updateSetting({ key: 'PanelTheme', value: JSON.stringify(theme) });
        return true;
    } catch {
        MsgError(i18n.global.t('commons.msg.operationFailed'));
        return false;
    }
};

const onConfirm = async () => {
    const theme = normalizePanelTheme(clone(form));
    if (!(await save(theme))) {
        return;
    }
    savedTheme = clone(theme);
    applyTheme(theme);
    applyPanelTitle(theme.custom);
    emit('theme-change', theme.skin);
    visible.value = false;
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
};

const onCancel = () => {
    applyTheme(normalizePanelTheme(clone(savedTheme)));
    visible.value = false;
};

const resetAndApply = async () => {
    form.custom = clone(defaultPanelCustomTheme);
    savedTheme = { ...clone(savedTheme), custom: clone(defaultPanelCustomTheme) };
    const theme = normalizePanelTheme(clone(form));
    if (await save(theme)) {
        savedTheme.custom = clone(defaultPanelCustomTheme);
        applyTheme(theme);
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    }
};

const onReset = () => {
    ElMessageBox.confirm(
        i18n.global.t('setting.themeRestoreDefaultHelper'),
        i18n.global.t('setting.customThemeStyle'),
        {
            confirmButtonText: i18n.global.t('commons.button.confirm'),
            cancelButtonText: i18n.global.t('commons.button.cancel'),
        },
    )
        .then(() => resetAndApply())
        .catch(() => {});
};

const restoreDefault = () => onReset();

const addLink = () => {
    if (form.custom.footerLinks.length >= 10) {
        return;
    }
    form.custom.footerLinks.push({ label: '', url: '' });
};

const removeLink = (index: number) => {
    form.custom.footerLinks.splice(index, 1);
};

const acceptParams = (theme: PanelThemeSettings) => {
    const normalized = normalizePanelTheme(theme);
    Object.assign(form, clone(normalized));
    form.custom = { ...clone(normalized.custom) };
    savedTheme = clone(normalized);
    visible.value = true;
};

defineExpose({ acceptParams, restoreDefault });
</script>

<style scoped lang="scss">
.theme-custom-container :deep(.el-drawer__body),
.theme-custom-container :deep(.el-dialog__body) {
    padding: 0;
    display: flex;
    flex-direction: column;
    height: 100%;
}
.theme-custom-dialog {
    display: flex;
    flex-direction: column;
    max-height: 86vh;
}
.tc-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 56px;
    padding: 0 20px;
    border-bottom: 1px solid var(--el-border-color-lighter);
    flex: 0 0 auto;
}
.tc-title {
    font-size: 16px;
    font-weight: 600;
    color: var(--el-text-color-primary);
}
.tc-actions {
    display: flex;
    align-items: center;
    gap: 4px;
}
.tc-body {
    flex: 1;
    overflow: auto;
    padding: 20px 24px;
}
.tc-footer {
    flex: 0 0 auto;
    display: flex;
    justify-content: flex-end;
    gap: 10px;
    padding: 12px 20px;
    border-top: 1px solid var(--el-border-color-lighter);
}
.tc-section {
    margin-bottom: 24px;
}
.tc-section-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 12px;
}
.tc-section-title {
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    margin-bottom: 12px;
}
.tc-color-rows {
    display: flex;
    flex-direction: column;
    gap: 18px;
}
.tc-color-row {
    display: flex;
    flex-wrap: wrap;
    gap: 44px;
}
.tc-color-row .tc-field {
    width: 220px;
}
.tc-style-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
    gap: 14px;
    align-items: end;
}
.tc-field {
    display: flex;
    flex-direction: column;
    gap: 6px;
}
.tc-label {
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 13px;
    color: var(--el-text-color-regular);
}
.tc-info {
    cursor: pointer;
    color: var(--el-text-color-secondary);
}
.tc-form :deep(.el-form-item) {
    margin-bottom: 14px;
}
.tc-field-full {
    width: 100%;
}
.tc-hint {
    margin-top: 4px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
    line-height: 1.5;
}
.tc-stack {
    display: flex;
    flex-direction: column;
    gap: 8px;
    width: 100%;
}
.tc-links {
    display: flex;
    flex-direction: column;
    gap: 8px;
    width: 100%;
}
.tc-link-row {
    display: grid;
    grid-template-columns: 1fr 1.6fr auto;
    gap: 8px;
    align-items: center;
}
.tc-help {
    white-space: pre-line;
    line-height: 1.8;
    color: var(--el-text-color-regular);
}
</style>
