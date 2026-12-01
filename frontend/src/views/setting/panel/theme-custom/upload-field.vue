<template>
    <div class="upload-field">
        <div class="upload-line">
            <el-upload
                :show-file-list="false"
                :accept="accept"
                :http-request="onUpload"
                :before-upload="beforeUpload"
            >
                <el-button size="small" icon="Upload">{{ $t('setting.uploadFile') }}</el-button>
            </el-upload>
            <div v-if="modelValue" class="upload-current">
                <img v-if="isImage" :src="previewUrl" class="upload-thumb" alt="preview" />
                <video v-else-if="isVideo" :src="previewUrl" class="upload-thumb" muted></video>
                <span class="upload-name">{{ modelValue }}</span>
                <el-button link type="primary" size="small" @click="$emit('update:modelValue', '')">
                    {{ $t('setting.clearFile') }}
                </el-button>
            </div>
        </div>
        <div v-if="hint" class="upload-hint">{{ hint }}</div>
    </div>
</template>

<script lang="ts" setup>
import { computed } from 'vue';
import type { UploadRequestOptions } from 'element-plus';
import i18n from '@/lang';
import { uploadThemeAsset } from '@/api/modules/setting';
import { MsgError } from '@/utils/message';

const props = defineProps<{
    modelValue: string;
    kind: string;
    accept: string;
    maxSize: number;
    hint?: string;
}>();
const emit = defineEmits(['update:modelValue']);

const previewUrl = computed(() => (props.modelValue ? `/api/v2/images/${props.modelValue}` : ''));
const isImage = computed(() => /\.(png|jpe?g|svg|webp|gif)$/i.test(props.modelValue));
const isVideo = computed(() => /\.mp4$/i.test(props.modelValue));

const beforeUpload = (file: File) => {
    if (file.size > props.maxSize) {
        MsgError(i18n.global.t('setting.uploadTooLarge'));
        return false;
    }
    return true;
};

const onUpload = async (options: UploadRequestOptions) => {
    const form = new FormData();
    form.append('file', options.file);
    form.append('kind', props.kind);
    const res = await uploadThemeAsset(form);
    emit('update:modelValue', res.data.name);
};
</script>

<style scoped lang="scss">
.upload-line {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
}
.upload-current {
    display: flex;
    align-items: center;
    gap: 10px;
    max-width: 100%;
}
.upload-thumb {
    width: 40px;
    height: 40px;
    flex-shrink: 0;
    object-fit: contain;
    border: 1px solid var(--el-border-color);
    border-radius: 4px;
    background: var(--el-fill-color-blank);
}
.upload-name {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    word-break: break-all;
}
.upload-hint {
    margin-top: 4px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
    line-height: 1.5;
}
</style>
