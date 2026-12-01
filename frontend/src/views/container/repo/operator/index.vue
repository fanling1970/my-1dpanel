<template>
    <DrawerPro
        v-model="drawerVisible"
        :header="title"
        :resource="dialogData.rowData?.name"
        @close="handleClose"
        size="small"
    >
        <el-form
            ref="formRef"
            label-position="top"
            v-loading="loading"
            :model="dialogData.rowData"
            :rules="rules"
            label-width="120px"
        >
            <el-form-item :label="$t('commons.table.name')" prop="name">
                <el-input
                    clearable
                    :disabled="dialogData.title === 'edit'"
                    v-model.trim="dialogData.rowData!.name"
                ></el-input>
            </el-form-item>
            <el-form-item :label="$t('container.auth')" prop="auth">
                <el-radio-group v-model="dialogData.rowData!.auth">
                    <el-radio :value="true">{{ $t('commons.true') }}</el-radio>
                    <el-radio :value="false">{{ $t('commons.false') }}</el-radio>
                </el-radio-group>
            </el-form-item>
            <el-form-item v-if="dialogData.rowData!.auth" :label="$t('commons.login.username')" prop="username">
                <el-input clearable v-model.trim="dialogData.rowData!.username"></el-input>
            </el-form-item>
            <el-form-item v-if="dialogData.rowData!.auth" :label="$t('commons.login.password')" prop="password">
                <el-input
                    clearable
                    type="password"
                    show-password
                    v-model.trim="dialogData.rowData!.password"
                ></el-input>
            </el-form-item>
            <el-form-item :label="$t('container.downloadUrl')" prop="downloadUrl">
                <el-input
                    clearable
                    v-model.trim="dialogData.rowData!.downloadUrl"
                    :disabled="isBuiltin"
                    :placeholder="'172.16.10.10:8081'"
                ></el-input>
                <span v-if="dialogData.rowData!.downloadUrl" class="input-help">
                    Pull example: docker pull {{ dialogData.rowData!.downloadUrl }}/nginx
                </span>
            </el-form-item>
            <el-form-item :label="$t('container.accelerateUrl')" prop="accelerateUrl">
                <el-input
                    type="textarea"
                    :rows="4"
                    v-model="dialogData.rowData!.accelerateUrl"
                    :placeholder="$t('container.accelerateUrlPlaceholder')"
                ></el-input>
                <div class="mt-2 flex flex-wrap items-center gap-2">
                    <el-button size="small" plain :loading="testingSpeed" @click="onTestSpeed">
                        {{ $t('container.speedTest') }}
                    </el-button>
                    <el-button class="ml-2" size="small" link type="primary" :loading="testingSpeed" @click="onAutoSelect">
                        {{ $t('container.autoSelectFastest') }}
                    </el-button>
                    <el-tag
                        v-for="item in speedResults"
                        :key="item.url"
                        :type="item.error ? 'danger' : 'success'"
                        size="small"
                    >
                        {{ item.url }} {{ item.error ? item.error : item.delay + 'ms' }}
                    </el-tag>
                </div>
                <span class="input-help">
                    {{ $t('container.accelerateUrlHelper') }}
                </span>
            </el-form-item>
            <el-form-item :label="$t('commons.table.protocol')" prop="protocol">
                <el-radio-group v-model="dialogData.rowData!.protocol" :disabled="isBuiltin">
                    <el-radio label="http">http</el-radio>
                    <el-radio label="https">https</el-radio>
                </el-radio-group>
                <span v-if="dialogData.rowData!.protocol === 'http'" class="input-help">
                    {{ $t('container.httpRepo') }}
                </span>
            </el-form-item>
        </el-form>

        <template #footer>
            <span class="dialog-footer">
                <el-button :disabled="loading" @click="drawerVisible = false">
                    {{ $t('commons.button.cancel') }}
                </el-button>
                <el-button :disabled="loading" type="primary" @click="onSubmit(formRef)">
                    {{ $t('commons.button.confirm') }}
                </el-button>
            </span>
        </template>
    </DrawerPro>

    <ConfirmDialog ref="confirmDialog" @confirm="submit" />
</template>

<script lang="ts" setup>
import { computed, reactive, ref } from 'vue';
import { Rules } from '@/global/form-rules';
import i18n from '@/lang';
import { ElForm } from 'element-plus';
import { Container } from '@/api/interface/container';
import { createImageRepo, testImageRepoSpeed, updateImageRepo } from '@/api/modules/container';
import { MsgSuccess } from '@/utils/message';

const loading = ref(false);

interface DialogProps {
    title: string;
    rowData?: Container.RepoInfo;
    getTableList?: () => Promise<any>;
}
const confirmDialog = ref();
const oldUrl = ref();
const oldProto = ref();

const title = ref<string>('');
const drawerVisible = ref(false);
const dialogData = ref<DialogProps>({
    title: '',
});
const acceptParams = (params: DialogProps): void => {
    dialogData.value = params;
    oldUrl.value = params.rowData.downloadUrl;
    oldProto.value = params.rowData.protocol;
    speedResults.value = [];
    title.value = i18n.global.t('commons.button.' + dialogData.value.title);
    drawerVisible.value = true;
};
const isBuiltin = computed(() => dialogData.value.rowData?.id === 1);
const testingSpeed = ref(false);
const speedResults = ref<Container.RepoSpeed[]>([]);

const speedUrls = () =>
    (dialogData.value.rowData?.accelerateUrl || '')
        .split('\n')
        .map((item) => item.trim())
        .filter((item) => item !== '');

const sortSpeedResults = (results: Container.RepoSpeed[]) =>
    results.slice().sort((a, b) => {
        if (a.error && !b.error) return 1;
        if (!a.error && b.error) return -1;
        if (a.error && b.error) return a.url.localeCompare(b.url);
        return a.delay - b.delay;
    });

const onTestSpeed = async () => {
    const urls = speedUrls();
    if (urls.length === 0) {
        return;
    }
    testingSpeed.value = true;
    try {
        const res = await testImageRepoSpeed(urls);
        speedResults.value = sortSpeedResults(res.data || []);
        if (speedResults.value.length > 0) {
            dialogData.value.rowData!.accelerateUrl = speedResults.value.map((item) => item.url).join('\n');
        }
    } finally {
        testingSpeed.value = false;
    }
};

// The first line is the effective accelerator: keep reachable entries sorted by latency,
// with unreachable ones appended so nothing is silently dropped.
const onAutoSelect = async () => {
    await onTestSpeed();
    if (speedResults.value.length === 0) {
        return;
    }
    MsgSuccess(i18n.global.t('container.autoSelectDone'));
};
const emit = defineEmits<{ (e: 'search'): void }>();

const handleClose = () => {
    emit('search');
    drawerVisible.value = false;
};
const validateName = (rule: any, value: any, callback: any) => {
    // 编辑时名称不可修改，且内置仓库名称包含空格，跳过名称格式校验
    if (dialogData.value.title === 'edit') {
        callback();
        return;
    }
    Rules.name.validator!(rule, value, callback);
};

const rules = reactive({
    name: [Rules.requiredInput, { validator: validateName, trigger: 'blur' }],
    downloadUrl: [{ validator: validateDownloadUrl, trigger: 'blur' }, Rules.illegal],
    protocol: [Rules.requiredSelect],
    username: [Rules.illegal],
    password: [Rules.illegal],
    auth: [Rules.requiredSelect],
});

type FormInstance = InstanceType<typeof ElForm>;
const formRef = ref<FormInstance>();

function validateDownloadUrl(rule: any, value: any, callback: any) {
    if (value === '') {
        callback();
    }
    const pattern = /^(http:\/\/|https:\/\/)/i;
    if (pattern.test(value)) {
        return callback(new Error(i18n.global.t('container.urlWarning')));
    }
    callback();
}

const onSubmit = async (formEl: FormInstance | undefined) => {
    if (!formEl) return;
    formEl.validate(async (valid) => {
        if (!valid) return;
        let newProto = dialogData.value.rowData.protocol;
        if (newProto === 'https' && dialogData.value.title === 'add') {
            submit();
            return;
        }
        if (newProto === oldProto.value) {
            if (
                (oldProto.value === 'http' && dialogData.value.rowData.downloadUrl === oldUrl.value) ||
                oldProto.value === 'https'
            ) {
                submit();
                return;
            }
        }
        let params = {
            header: i18n.global.t('container.repo'),
            operationInfo: i18n.global.t('container.httpRepoHelper'),
            submitInputInfo: i18n.global.t('database.restartNow'),
        };
        confirmDialog.value!.acceptParams(params);
    });
};

const submit = async () => {
    loading.value = true;
    if (dialogData.value.title === 'add') {
        await createImageRepo(dialogData.value.rowData!)
            .then(() => {
                loading.value = false;
                MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
                emit('search');
                drawerVisible.value = false;
            })
            .catch(() => {
                loading.value = false;
            });
        return;
    }
    await updateImageRepo(dialogData.value.rowData!)
        .then(() => {
            loading.value = false;
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
            emit('search');
            drawerVisible.value = false;
        })
        .catch(() => {
            loading.value = false;
        });
};

defineExpose({
    acceptParams,
});
</script>
