<template>
    <div class="color-field">
        <el-color-picker
            :model-value="pickerValue"
            :predefine="predefineColors"
            show-alpha
            color-format="hex"
            size="small"
            @change="onPickerChange"
        />
        <el-input v-model="text" size="small" class="color-input" @change="onTextChange" @blur="onTextChange" />
    </div>
</template>

<script lang="ts" setup>
import { computed, ref, watch } from 'vue';
import { NO_CUSTOM_COLOR } from '@/utils/panel-theme';

const props = defineProps<{ modelValue: string }>();
const emit = defineEmits(['update:modelValue']);

const colorPattern = /^#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?$/;
const predefineColors = [
    '#2f6bff',
    '#7c4dff',
    '#14b8c4',
    '#4caf50',
    '#ff2d55',
    '#f44336',
    '#ff7a00',
    '#ffc107',
    '#ff6b00',
    '#2962ff',
    '#43a047',
    '#8bc34a',
    '#000000',
    '#26c6da',
    '#b39ddb',
    '#c6ef9f',
    '#6fa8ff',
    '#9575cd',
    '#00acc1',
    '#ff8a80',
    '#ffb275',
    '#ffd8a8',
    '#2e7d32',
    '#6a1b9a',
    '#512da8',
    '#1565c0',
    '#00897b',
    '#00bfa5',
    '#0097a7',
    '#ff5252',
];
const text = ref(props.modelValue || NO_CUSTOM_COLOR);

watch(
    () => props.modelValue,
    (value) => {
        text.value = value || NO_CUSTOM_COLOR;
    },
);

const pickerValue = computed(() => (colorPattern.test(text.value) ? text.value : NO_CUSTOM_COLOR));

const onPickerChange = (value: string | null) => {
    const next = value || NO_CUSTOM_COLOR;
    if (colorPattern.test(next)) {
        text.value = next;
        emit('update:modelValue', next);
    }
};

const onTextChange = () => {
    let value = (text.value || '').trim();
    if (!value.startsWith('#')) {
        value = `#${value}`;
    }
    if (colorPattern.test(value)) {
        text.value = value;
        emit('update:modelValue', value);
        return;
    }
    text.value = props.modelValue || NO_CUSTOM_COLOR;
};
</script>

<style scoped lang="scss">
.color-field {
    display: flex;
    align-items: center;
    gap: 8px;
}
.color-input {
    width: 120px;
}
</style>
