<template>
    <div v-loading="loading">
        <docker-status
            v-model:isActive="isActive"
            v-model:isExist="isExist"
            v-model:loading="loading"
            @search="search()"
        />

        <LayoutContent v-if="isExist" :title="$t('container.compose', 2)" :class="{ mask: !isActive }">
            <template #leftToolBar>
                <el-button v-permission type="primary" @click="onOpenCreate()">
                    {{ $t('commons.button.create') }}
                </el-button>
                <el-button v-permission type="primary" plain @click="onImportCompose()">
                    {{ $t('commons.button.import') }}
                </el-button>
            </template>
            <template #rightToolBar>
                <TableSearch @search="search()" v-model:searchName="searchName" />
                <el-tooltip
                    :content="includeAppStore ? $t('container.includeAppstore') : $t('container.excludeAppstore')"
                >
                    <el-button
                        :type="includeAppStore ? '' : 'primary'"
                        icon="Filter"
                        @click="searchWithAppShow(!includeAppStore)"
                    />
                </el-tooltip>
                <TableRefresh @search="search()" />
            </template>
            <template #main>
                <ComplexTable
                    ref="composeTableRef"
                    v-model:selects="selects"
                    :data="data"
                    :pagination-config="paginationConfig"
                    :heightDiff="300"
                    @search="search()"
                >
                    <template #toolbar>
                        <div v-if="selects.length > 0" class="selection-bar">
                            <div class="flex items-center">
                                <el-badge :value="selects.length" type="danger" class="selection-badge">
                                    <el-button size="small" @click="clearSelection()">
                                        {{ $t('container.composeCancelSelect') }}
                                    </el-button>
                                </el-badge>
                                <el-dropdown trigger="click" class="ml-4" @command="onBatchCommand">
                                    <el-button size="small" icon="Grid">
                                        {{ $t('container.composeBatchOperate') }}
                                    </el-button>
                                    <template #dropdown>
                                        <el-dropdown-menu>
                                            <el-dropdown-item command="pause" icon="VideoPause">
                                                {{ $t('container.composePauseOrResume') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="restart" icon="RefreshRight">
                                                {{ $t('commons.operate.restart') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="stop" icon="SwitchButton">
                                                {{ $t('commons.operate.stop') }}
                                            </el-dropdown-item>
                                        </el-dropdown-menu>
                                    </template>
                                </el-dropdown>
                            </div>
                            <el-button type="danger" icon="Delete" :disabled="selects.length === 0" @click="onBatchDelete">
                                {{ $t('container.composeBatchDelete') }}
                            </el-button>
                        </div>
                    </template>
                    <el-table-column type="selection" width="40" />
                    <el-table-column :label="$t('commons.table.name')" prop="name" min-width="180">
                        <template #default="{ row }">
                            <div class="name-cell">
                                <el-link type="primary" :underline="false" @click="openDetail(row)">
                                    {{ row.name }}
                                </el-link>
                                <el-dropdown trigger="click" @command="(command: string) => onRowCommand(command, row)">
                                    <el-button link class="name-more" @click.stop>
                                        <el-icon><ArrowDown /></el-icon>
                                    </el-button>
                                    <template #dropdown>
                                        <el-dropdown-menu>
                                            <el-dropdown-item disabled class="dropdown-group">
                                                {{ $t('commons.table.operate') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="pause" icon="VideoPause">
                                                {{ $t('container.composePauseOrResume') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="restart" icon="RefreshRight">
                                                {{ $t('commons.operate.restart') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="stop" icon="SwitchButton">
                                                {{ $t('commons.operate.stop') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item disabled class="dropdown-group">
                                                {{ $t('container.composeManageGroup') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="view" icon="View">
                                                {{ $t('container.composeViewAction') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="edit" icon="Edit">
                                                {{ $t('commons.button.edit') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="update" icon="Refresh">
                                                {{ $t('commons.button.update') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="log" icon="Document">
                                                {{ $t('commons.button.log') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="dir" icon="FolderOpened">
                                                {{ $t('home.dir') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="backup" icon="Download">
                                                {{ $t('commons.button.backup') }}
                                            </el-dropdown-item>
                                            <el-dropdown-item command="delete" icon="Delete">
                                                {{ $t('commons.operate.delete') }}
                                            </el-dropdown-item>
                                        </el-dropdown-menu>
                                    </template>
                                </el-dropdown>
                                <el-tooltip
                                    v-if="row.isPinned"
                                    :content="$t('commons.table.unpin')"
                                    placement="top"
                                >
                                    <el-button
                                        class="compose-pin-button is-pinned"
                                        link
                                        type="warning"
                                        v-permission
                                        @click.stop="changePinned(row)"
                                    >
                                        <svg-icon iconName="p-pushpin" className="compose-pin-icon" />
                                    </el-button>
                                </el-tooltip>
                                <el-tooltip
                                    v-if="!row.composeFileExists"
                                    :content="$t('container.composeFileMissing')"
                                    placement="top"
                                >
                                    <el-icon class="warning-icon"><WarningFilled /></el-icon>
                                </el-tooltip>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column :label="$t('commons.table.description')" prop="description" min-width="110">
                        <template #default="{ row }">
                            <span class="description-text" :title="row.description">{{ row.description || '-' }}</span>
                        </template>
                    </el-table-column>
                    <el-table-column :label="$t('container.composeExternalAccess')" min-width="230">
                        <template #default="{ row }">
                            <div class="ports-cell">
                                <span
                                    v-for="port in visiblePortChips(row)"
                                    :key="port"
                                    class="port-chip"
                                    :class="{ 'table-link': !!hostPortOf(port), 'no-link': !hostPortOf(port) }"
                                    :title="formatPortChip(port)"
                                    @click="hostPortOf(port) && openPortWindow(hostPortOf(port))"
                                >
                                    <el-icon><Link /></el-icon>
                                    <span class="port-chip-text">{{ formatPortChip(port) }}</span>
                                </span>
                                <el-link
                                    v-if="extraPortCount(row) > 0"
                                    type="primary"
                                    class="port-extra"
                                    @click="openPortPopover(row)"
                                >
                                    +{{ extraPortCount(row) }}
                                </el-link>
                                <span v-if="allPorts(row).length === 0">-</span>
                            </div>
                        </template>
                    </el-table-column>
                    <el-table-column :label="$t('container.composeEditDirectory')" width="100">
                        <template #default="{ row }">
                            <el-button
                                link
                                type="primary"
                                icon="FolderOpened"
                                :disabled="!row.workdir"
                                @click="openComposeFolder(row)"
                            />
                        </template>
                    </el-table-column>
                    <el-table-column :label="$t('commons.table.type')" width="110">
                        <template #default="{ row }">
                            <span>
                                {{
                                    row.createdBy === '1Panel'
                                        ? $t('container.composeTypeLocal')
                                        : $t('container.composeTypeExternal')
                                }}
                            </span>
                        </template>
                    </el-table-column>
                    <el-table-column :label="$t('commons.table.status')" width="130">
                        <template #default="{ row }">
                            <span>{{ composeStatusText(row) }}</span>
                        </template>
                    </el-table-column>
                    <el-table-column
                        :label="$t('commons.table.updatedAt')"
                        prop="createdAt"
                        width="160"
                        show-overflow-tooltip
                    />
                    <el-table-column :label="$t('commons.table.operate')" width="160" fixed="right">
                        <template #default="{ row }">
                            <el-button link type="primary" @click="onOpenTerminal(row)">
                                {{ $t('menu.terminal') }}
                            </el-button>
                            <el-button link type="primary" @click="openComposeLog(row)">
                                {{ $t('commons.button.log') }}
                            </el-button>
                            <el-button class="update-btn" link type="primary" size="small" @click="onUpdate(row)">
                                {{ $t('commons.button.update') }}
                            </el-button>
                        </template>
                    </el-table-column>
                </ComplexTable>
            </template>
        </LayoutContent>

        <DrawerPro
            v-model="detailVisible"
            :header="$t('container.compose')"
            :resource="currentCompose?.name || ''"
            size="large"
        >
            <template #content>
                <div class="detail-body">
                    <section class="detail-section">
                        <div class="section-head">
                            <el-icon class="section-icon"><Setting /></el-icon>
                            <span class="section-title">{{ $t('container.containerManage') }}</span>
                        </div>
                        <div class="action-row">
                            <el-button
                                class="danger-ghost"
                                type="danger"
                                plain
                                icon="Refresh"
                                @click="handleComposeOperate('up')"
                            >
                                {{ $t('container.composeRedeploy') }}
                            </el-button>
                            <el-button
                                type="danger"
                                class="delete-solid"
                                icon="Delete"
                                @click="handleComposeOperate('down')"
                            >
                                {{ $t('container.composeDeleteContainer') }}
                            </el-button>
                            <el-button icon="RefreshRight" @click="handleComposeOperate('restart')">
                                {{ $t('commons.operate.restart') }}
                            </el-button>
                            <el-button
                                class="danger-ghost"
                                type="danger"
                                plain
                                icon="VideoPause"
                                @click="handleComposeOperate('stop')"
                            >
                                {{ $t('commons.operate.stop') }}
                            </el-button>
                            <el-button
                                :icon="isComposePaused ? 'VideoPlay' : 'VideoPause'"
                                @click="togglePause(currentCompose)"
                            >
                                {{ isComposePaused ? $t('container.unpause') : $t('container.pause') }}
                            </el-button>
                            <el-button icon="Tickets" @click="openComposeLog(currentCompose)">
                                {{ $t('commons.button.log') }}
                            </el-button>
                            <el-button icon="Monitor" @click="onOpenTerminal(currentCompose)">
                                {{ $t('menu.terminal') }}
                            </el-button>
                            <el-button class="danger-dashed push-right" icon="Delete" @click="onDelete(currentCompose)">
                                {{ $t('commons.operate.delete') }}
                            </el-button>
                        </div>
                    </section>

                    <section class="detail-section">
                        <div class="section-head">
                            <el-icon class="section-icon"><Setting /></el-icon>
                            <span class="section-title">{{ $t('container.composeTaskManage') }}</span>
                        </div>
                        <div class="action-row">
                            <el-button type="primary" icon="Edit" @click="onEditCompose(currentCompose)">
                                {{ $t('container.composeEditTask') }}
                            </el-button>
                            <el-button
                                icon="FolderOpened"
                                :disabled="!currentCompose?.workdir"
                                @click="openComposeFolder(currentCompose)"
                            >
                                {{ $t('home.dir') }}
                            </el-button>
                            <el-button icon="Refresh" @click="refreshCurrentDetail">
                                {{ $t('commons.button.refresh') }}
                            </el-button>
                        </div>
                    </section>

                    <div v-if="!currentCompose?.composeFileExists" class="file-warning">
                        <el-icon><WarningFilled /></el-icon>
                        <span>{{ $t('container.composeFileMissing') }}</span>
                    </div>

                    <section v-if="composeContainers.length > 0" class="detail-section">
                        <div class="section-head">
                            <el-icon class="section-icon"><Document /></el-icon>
                            <span class="section-title">{{ $t('container.containerList') }}</span>
                        </div>
                        <el-table :data="composeContainers" size="small" class="container-table">
                            <el-table-column
                                :label="$t('container.composeContainerIdentify')"
                                prop="name"
                                min-width="180"
                            />
                            <el-table-column :label="$t('commons.table.port')" min-width="230">
                                <template #default="{ row }">
                                    <div class="port-cell">
                                        <template v-if="row.ports && row.ports.length">
                                            <div
                                                v-for="(raw, index) in row.ports"
                                                :key="`${raw}-${index}`"
                                                class="port-line"
                                            >
                                                <span
                                                    v-if="hostPortOf(raw)"
                                                    class="port-link"
                                                    @click="openPortWindow(hostPortOf(raw))"
                                                >
                                                    {{ formatContainerPorts([raw])[0] }}
                                                </span>
                                                <span v-else class="port-plain">
                                                    {{ formatContainerPorts([raw])[0] }}
                                                </span>
                                            </div>
                                        </template>
                                        <span v-else class="port-plain">-</span>
                                    </div>
                                </template>
                            </el-table-column>
                            <el-table-column :label="$t('commons.table.status')" width="140">
                                <template #default="{ row }">
                                    <Status :key="row.state" :status="row.state" />
                                </template>
                            </el-table-column>
                            <el-table-column :label="$t('commons.table.operate')" width="190" align="right">
                                <template #default="{ row }">
                                    <div class="row-actions">
                                        <el-button link type="primary" @click="onInspectContainer(row)">
                                            {{ $t('container.composeViewAction') }}
                                        </el-button>
                                        <el-button link type="primary" @click="onOpenTerminal(row)">
                                            {{ $t('menu.terminal') }}
                                        </el-button>
                                        <el-button
                                            link
                                            type="primary"
                                            :disabled="!row.containerID"
                                            @click="openContainerFolder(row)"
                                        >
                                            {{ $t('home.dir') }}
                                        </el-button>
                                    </div>
                                </template>
                            </el-table-column>
                        </el-table>
                    </section>
                </div>
            </template>
        </DrawerPro>

        <DrawerPro
            v-model="createVisible"
            :header="isEditCompose ? $t('commons.button.edit') : $t('commons.button.create')"
            :resource="$t('container.compose')"
            size="large"
        >
            <template #content>
                <el-form
                    ref="formRef"
                    class="create-form"
                    label-position="top"
                    :model="form"
                    :rules="rules"
                    v-loading="createLoading"
                    @submit.prevent
                >
                    <div class="create-layout">
                        <div class="create-left">
                            <el-form-item :label="$t('app.source')">
                                <el-radio-group
                                    v-model="form.from"
                                    :disabled="isEditCompose"
                                    @change="onEdit('form')"
                                >
                                    <el-radio value="edit">{{ $t('commons.button.edit') }}</el-radio>
                                    <el-radio value="path">{{ $t('container.pathSelect') }}</el-radio>
                                    <el-radio value="template">{{ $t('container.composeTemplate') }}</el-radio>
                                </el-radio-group>
                            </el-form-item>
                            <el-form-item v-if="form.from === 'path'" prop="path">
                                <el-input
                                    v-model="form.path"
                                    :placeholder="$t('commons.example') + '/tmp/docker-compose.yml'"
                                    @change="loadDir(form.path)"
                                >
                                    <template #prepend>
                                        <el-button icon="Folder" @click="fileRef.acceptParams({ dir: false })" />
                                    </template>
                                </el-input>
                            </el-form-item>
                            <el-form-item v-if="form.from === 'template'" prop="template">
                                <el-select v-model="form.template" @change="onEdit('template')">
                                    <template #prefix>{{ $t('container.template') }}</template>
                                    <el-option
                                        v-for="item in templateOptions"
                                        :key="item.id"
                                        :value="item.id"
                                        :label="item.name"
                                    />
                                </el-select>
                            </el-form-item>
                            <el-form-item
                                v-if="form.from === 'edit' || form.from === 'template'"
                                prop="dirName"
                            >
                                <el-input
                                    v-model.trim="form.dirName"
                                    :disabled="isEditCompose"
                                    :placeholder="$t('commons.table.name')"
                                    @input="changePath"
                                    @change="onEdit('')"
                                />
                            </el-form-item>
                            <el-form-item v-if="form.from === 'path'" prop="name">
                                <el-input v-model.trim="form.name" :placeholder="$t('commons.table.name')" />
                            </el-form-item>
                            <el-form-item prop="description">
                                <el-input
                                    v-model="form.description"
                                    type="textarea"
                                    :rows="3"
                                    :placeholder="$t('container.composeDescriptionPlaceholder')"
                                />
                            </el-form-item>
                            <el-form-item :label="$t('container.composeSavePath')">
                                <el-input :model-value="composeFile" readonly />
                            </el-form-item>
                            <el-form-item :label="$t('container.env')">
                                <el-input
                                    v-model="form.env"
                                    type="textarea"
                                    :rows="5"
                                    :placeholder="$t('container.composeEnvPlaceholder')"
                                />
                                <span class="env-notice">{{ $t('container.composeEnvNotice') }}</span>
                                <pre class="env-code">env_file:
  - 1panel.env</pre>
                            </el-form-item>
                        </div>
                        <div class="create-right">
                            <div class="panel-head">
                                <el-icon class="primary-icon"><Document /></el-icon>
                                <span>{{ $t('container.composeFile') }}</span>
                                <el-button
                                    v-if="!isEditCompose"
                                    class="ml-auto"
                                    icon="Upload"
                                    @click="openDockerRun"
                                >
                                    {{ $t('container.dockerRunImport') }}
                                </el-button>
                            </div>
                            <CodemirrorPro
                                v-if="form.from === 'edit' || form.from === 'template'"
                                v-model="form.file"
                                mode="yaml"
                                :heightDiff="250"
                                :placeholder="$t('container.composeContentPlaceholder')"
                            />
                            <el-empty v-else :description="$t('container.pathSelect')" />
                        </div>
                    </div>
                </el-form>
            </template>
            <template #footer>
                <div class="create-footer">
                    <el-button @click="createVisible = false">{{ $t('commons.button.cancel') }}</el-button>
                    <el-button @click="onSubmit(formRef, true)">{{ $t('container.composeOnlySave') }}</el-button>
                    <el-button type="primary" @click="onSubmit(formRef, false)">
                        {{ $t('container.composeSaveAndDeploy') }}
                    </el-button>
                </div>
            </template>
        </DrawerPro>

        <el-dialog
            v-model="dockerRunVisible"
            :title="$t('container.dockerRunTitle')"
            width="640px"
            append-to-body
        >
            <el-input
                type="textarea"
                :rows="8"
                v-model="dockerRunCommand"
                :placeholder="$t('container.dockerRunPlaceholder')"
            />
            <el-alert
                v-if="dockerRunErrors.length > 0"
                class="mt-2"
                type="error"
                :closable="false"
                :title="dockerRunErrors.join('；')"
            />
            <el-alert
                v-if="dockerRunWarnings.length > 0"
                class="mt-2"
                type="warning"
                :closable="false"
                :title="$t('container.dockerRunUnsupported', [dockerRunWarnings.join(', ')])"
            />
            <el-alert
                v-if="dockerRunIgnored.length > 0"
                class="mt-2"
                type="info"
                :closable="false"
                :title="$t('container.dockerRunIgnored', [dockerRunIgnored.join(', ')])"
            />
            <template #footer>
                <el-button @click="dockerRunVisible = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="primary" @click="applyDockerRun">
                    {{ $t('container.dockerRunParse') }}
                </el-button>
            </template>
        </el-dialog>

        <TaskLog ref="taskLogRef" width="70%">
            <template #task-footer>
                <el-button @click="handleClose">{{ $t('commons.table.backToList') }}</el-button>
                <el-button type="primary" @click="closeTask">{{ $t('commons.table.keepEdit') }}</el-button>
            </template>
        </TaskLog>
        <FileList ref="fileRef" @choose="loadDir" />
        <DeleteDialog @search="search()" ref="dialogDelRef" />
        <ContainerInspectDialog ref="containerInspectRef" />
        <TerminalDialog ref="terminalDialogRef" />
        <ContainerFileDrawer ref="fileBrowserRef" />
        <ComposeLogDrawer ref="composeLogRef" />
        <Backups ref="dialogBackupRef" @close="search()" />
        <Uploads ref="uploadRef" @close="search()" />
    </div>
</template>

<script lang="ts" setup>
import { computed, h, reactive, ref } from 'vue';
import CodemirrorPro from '@/components/codemirror-pro/index.vue';
import ComposeLogDrawer from '@/components/log/compose/index.vue';
import TaskLog from '@/components/log/task/index.vue';
import FileList from '@/components/file-list/index.vue';
import ContainerInspectDialog from '@/views/container/container/inspect/index.vue';
import TerminalDialog from '@/views/container/container/terminal/index.vue';
import ContainerFileDrawer from '@/views/container/container/file-browser/index.vue';
import DeleteDialog from '@/views/container/compose/delete/index.vue';
import Backups from '@/components/backup/index.vue';
import Uploads from '@/components/upload/index.vue';
import {
    composeOperate,
    composePin,
    composeUpdate,
    containerOperator,
    inspect,
    listComposeTemplate,
    loadComposeEnv,
    searchCompose,
    testCompose,
    upCompose,
} from '@/api/modules/container';
import DockerStatus from '@/views/container/docker-status/index.vue';
import { useSearchState } from '@/utils/search-reset';
import i18n from '@/lang';
import { Container } from '@/api/interface/container';
import { routerToFileWithPath } from '@/utils/router';
import { MsgError, MsgSuccess } from '@/utils/message';
import { newUUID } from '@/utils/id';
import { parseDockerRun } from '@/utils/docker-run';
import { Rules } from '@/global/form-rules';
import { loadBaseDir, loadHostDataDir } from '@/api/modules/setting';
import { ElCheckbox, ElForm } from 'element-plus';
import { useGlobalStore } from '@/composables/useGlobalStore';

const { currentNode } = useGlobalStore();
const panelHost = window.location.hostname || 'localhost';

const data = ref<any[]>([]);
const loading = ref(false);
const createLoading = ref(false);
const selects = ref<any[]>([]);
const paginationConfig = reactive({
    currentPage: 1,
    pageSize: 20,
    total: 0,
});

const composeTableRef = ref();
const dialogDelRef = ref();
const containerInspectRef = ref();
const terminalDialogRef = ref();
const fileBrowserRef = ref();
const composeLogRef = ref();
const dialogBackupRef = ref();
const uploadRef = ref();
const taskLogRef = ref();
const fileRef = ref();
const formRef = ref<InstanceType<typeof ElForm>>();
type FormInstance = InstanceType<typeof ElForm>;

const searchName = ref('');
useSearchState('container/compose/index', { search: searchName }, { onRevisit: () => search() });
const includeAppStore = ref(localStorage.getItem('includeAppStore') !== 'false');

const detailVisible = ref(false);
const currentCompose = ref<Container.ComposeInfo | null>(null);
const composeContainers = ref<any[]>([]);

const createVisible = ref(false);
const isEditCompose = ref(false);
const templateOptions = ref();
const baseDir = ref();
const hostDataDir = ref('');
const composeFile = ref();
const oldFrom = ref('edit');
const form = reactive({
    taskID: '',
    name: '',
    dirName: '',
    description: '',
    from: 'edit',
    path: '',
    file: '',
    template: null as number,
    env: '',
    forcePull: false,
});
const optionalComposeNameRule = {
    validator: (_rule: unknown, value: string, callback: (error?: Error) => void) => {
        if (!value || /^[a-z0-9][a-z0-9_-]{0,255}$/.test(value)) {
            callback();
            return;
        }
        callback(new Error(i18n.global.t('commons.rule.composeName')));
    },
    trigger: 'blur',
};
const rules = computed(() => ({
    name: [optionalComposeNameRule],
    dirName: [Rules.requiredInput, Rules.composeName],
    path: [Rules.requiredInput],
    template: [Rules.requiredSelect],
}));

const isActive = ref(false);
const isExist = ref(false);
const isComposePaused = computed(() =>
    (currentCompose.value?.containers || []).some((item) => String(item.state).toLowerCase() === 'paused'),
);
const dockerRunVisible = ref(false);
const dockerRunCommand = ref('');
const dockerRunWarnings = ref<string[]>([]);
const dockerRunIgnored = ref<string[]>([]);
const dockerRunErrors = ref<string[]>([]);

const allPorts = (row: Container.ComposeInfo): string[] => {
    const result: string[] = [];
    (row.containers || []).forEach((container) => {
        (container.ports || []).forEach((port) => {
            if (!result.includes(port)) {
                result.push(port);
            }
        });
    });
    return result;
};

const visiblePortChips = (row: Container.ComposeInfo): string[] => allPorts(row).slice(0, 2);

const extraPortCount = (row: Container.ComposeInfo): number => Math.max(allPorts(row).length - 2, 0);

const formatPortChip = (port: string): string => port.replace('->', '→');

const hostPortOf = (port: string): string => {
    const arrow = port.indexOf('->');
    if (arrow === -1) {
        return '';
    }
    const host = port.slice(0, arrow).split(':').pop() || '';
    return /^\d+$/.test(host) ? host : '';
};

const formatContainerPorts = (ports: string[] | undefined): string[] => {
    return (ports || []).map((port) => {
        const arrow = port.indexOf('->');
        if (arrow === -1) {
            return port;
        }
        const host = port.slice(0, arrow).split(':').pop() || '';
        return `${host} → ${port.slice(arrow + 2)}`;
    });
};

const openPortWindow = (port: string) => {
    window.open(`http://${panelHost}:${port}`, '_blank', 'noopener,noreferrer');
};

const openPortPopover = (row: Container.ComposeInfo) => {
    const port = hostPortOf(allPorts(row)[2] || '');
    if (port) {
        openPortWindow(port);
    }
};

const composeStatusText = (row: Container.ComposeInfo) => {
    if (row.containerCount === 0 || row.runningCount === 0) {
        return i18n.global.t('container.exited');
    }
    return i18n.global.t('container.running', [row.runningCount, row.containerCount]);
};

const search = async () => {
    if (!isActive.value || !isExist.value) {
        return;
    }
    localStorage.setItem('includeAppStore', includeAppStore.value ? 'true' : 'false');
    const params = {
        info: searchName.value,
        page: paginationConfig.currentPage,
        pageSize: paginationConfig.pageSize,
        excludeAppStore: !includeAppStore.value,
    };
    loading.value = true;
    await searchCompose(params)
        .then((res) => {
            data.value = res.data.items || [];
            paginationConfig.total = res.data.total || 0;
        })
        .finally(() => {
            loading.value = false;
        });
};

const searchWithAppShow = (item: boolean) => {
    includeAppStore.value = item;
    paginationConfig.currentPage = 1;
    search();
};

const clearSelection = () => {
    composeTableRef.value?.clearSelects();
    selects.value = [];
};

const changePinned = async (row: Container.ComposeInfo) => {
    await composePin({
        name: row.name,
        isPinned: !row.isPinned,
    });
    await search();
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
};

const openDetail = async (row: Container.ComposeInfo) => {
    if (!row) {
        return;
    }
    currentCompose.value = row;
    composeContainers.value = row.containers || [];
    detailVisible.value = true;
};

const refreshCurrentDetail = async () => {
    await search();
    if (!detailVisible.value || !currentCompose.value) {
        return;
    }
    const updated = data.value.find((item) => item.name === currentCompose.value?.name);
    if (!updated) {
        return;
    }
    currentCompose.value = updated;
    composeContainers.value = updated.containers || [];
};

const refreshAfterOperate = async () => {
    if (detailVisible.value) {
        await refreshCurrentDetail();
    } else {
        await search();
    }
};

const operateLabel = (operation: string): string => {
    if (operation === 'up') {
        return i18n.global.t('container.composeRedeploy');
    }
    if (operation === 'rebuild') {
        return i18n.global.t('commons.button.update');
    }
    return i18n.global.t('commons.operate.' + operation);
};

const handleComposeOperate = async (operation: 'up' | 'down' | 'stop' | 'restart' | 'rebuild') => {
    const row = currentCompose.value;
    if (!row) {
        return;
    }
    const mes =
        operation === 'down'
            ? i18n.global.t('container.composeDownHelper', [row.name])
            : i18n.global.t('container.composeOperatorHelper', [row.name, operateLabel(operation)]);
    await ElMessageBox.confirm(mes, operateLabel(operation), {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'info',
    })
        .then(async () => {
            loading.value = true;
            await composeOperate({
                name: row.name,
                path: row.path,
                operation: operation,
                withFile: false,
                force: false,
            })
                .then(async () => {
                    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
                    await refreshAfterOperate();
                })
                .finally(() => {
                    loading.value = false;
                });
        })
        .catch(() => {});
};

const pauseContainers = async (row: Container.ComposeInfo, operation: 'pause' | 'unpause') => {
    const names = (row.containers || []).map((item) => item.name);
    if (names.length === 0) {
        return;
    }
    await containerOperator({
        taskID: newUUID(),
        names: names,
        operation: operation,
    });
};

const togglePause = async (row: Container.ComposeInfo | null) => {
    if (!row) {
        return;
    }
    const paused = (row.containers || []).some((item) => String(item.state).toLowerCase() === 'paused');
    const operation = paused ? 'unpause' : 'pause';
    const mes = i18n.global.t('container.composeOperatorHelper', [
        row.name,
        i18n.global.t('container.' + operation),
    ]);
    await ElMessageBox.confirm(mes, i18n.global.t('container.' + operation), {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'info',
    })
        .then(async () => {
            loading.value = true;
            await pauseContainers(row, operation)
                .then(async () => {
                    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
                    await refreshAfterOperate();
                })
                .finally(() => {
                    loading.value = false;
                });
        })
        .catch(() => {});
};

const onRowCommand = (command: string, row: Container.ComposeInfo) => {
    switch (command) {
        case 'pause':
            togglePause(row);
            break;
        case 'restart':
        case 'stop':
            openOperateConfirm(command, row);
            break;
        case 'view':
            openDetail(row);
            break;
        case 'edit':
            onEditCompose(row);
            break;
        case 'update':
            openOperateConfirm('rebuild', row);
            break;
        case 'log':
            openComposeLog(row);
            break;
        case 'dir':
            openComposeFolder(row);
            break;
        case 'backup':
            onBackupList(row);
            break;
        case 'delete':
            onDelete(row);
            break;
    }
};

const onUpdate = (row: Container.ComposeInfo) => {
    openOperateConfirm('rebuild', row);
};

const openOperateConfirm = async (operation: 'restart' | 'stop' | 'rebuild', row: Container.ComposeInfo) => {
    const mes = i18n.global.t('container.composeOperatorHelper', [row.name, operateLabel(operation)]);
    await ElMessageBox.confirm(mes, operateLabel(operation), {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'info',
    })
        .then(async () => {
            loading.value = true;
            await composeOperate({
                name: row.name,
                path: row.path,
                operation: operation,
                withFile: false,
                force: false,
            })
                .then(async () => {
                    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
                    await refreshAfterOperate();
                })
                .finally(() => {
                    loading.value = false;
                });
        })
        .catch(() => {});
};

const onBatchCommand = async (command: 'pause' | 'restart' | 'stop') => {
    const rows = selects.value as Container.ComposeInfo[];
    if (rows.length === 0) {
        return;
    }
    const label =
        command === 'pause'
            ? i18n.global.t('container.composePauseOrResume')
            : i18n.global.t('commons.operate.' + command);
    const names = rows.map((item) => item.name).join(', ');
    await ElMessageBox.confirm(i18n.global.t('container.composeOperatorHelper', [names, label]), label, {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'info',
    })
        .then(async () => {
            loading.value = true;
            try {
                for (const row of rows) {
                    if (command === 'pause') {
                        const paused = (row.containers || []).some(
                            (item) => String(item.state).toLowerCase() === 'paused',
                        );
                        await pauseContainers(row, paused ? 'unpause' : 'pause');
                    } else {
                        await composeOperate({
                            name: row.name,
                            path: row.path,
                            operation: command,
                            withFile: false,
                            force: false,
                        });
                    }
                }
                MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
            } finally {
                loading.value = false;
            }
            clearSelection();
            await search();
        })
        .catch(() => {});
};

const onBatchDelete = async () => {
    const rows = selects.value as Container.ComposeInfo[];
    if (rows.length === 0) {
        return;
    }
    const deleteFile = ref(false);
    try {
        await ElMessageBox({
            title: i18n.global.t('commons.button.delete'),
            message: h('div', { class: 'w-full' }, [
                h('div', { class: 'mt-1 leading-6' }, i18n.global.t('container.deleteComposeHelper')),
                h(
                    ElCheckbox,
                    {
                        onChange: (value: string | number | boolean) => {
                            deleteFile.value = Boolean(value);
                        },
                    },
                    {
                        default: () => i18n.global.t('container.deleteFile'),
                    },
                ),
            ]),
            showCancelButton: true,
            confirmButtonText: i18n.global.t('commons.button.confirm'),
            cancelButtonText: i18n.global.t('commons.button.cancel'),
            closeOnClickModal: false,
        });
    } catch {
        return;
    }
    loading.value = true;
    try {
        for (const row of rows) {
            await composeOperate({
                name: row.name,
                path: row.path,
                operation: 'delete',
                withFile: deleteFile.value,
                force: false,
            });
        }
        MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
    } finally {
        loading.value = false;
    }
    clearSelection();
    await search();
};

const onDelete = (row: any) => {
    dialogDelRef.value.acceptParams({
        name: row?.name,
        path: row?.path,
    });
};

const onBackupList = (row: Container.ComposeInfo) => {
    dialogBackupRef.value?.acceptParams({
        type: 'compose',
        name: row.name,
        detailName: '',
        node: currentNode.value,
    });
};

const onImportCompose = () => {
    uploadRef.value?.acceptParams({
        type: 'compose',
        name: '',
        detailName: '',
        remark: '.tar.gz',
        node: currentNode.value,
    });
};

const resetForm = () => {
    form.taskID = '';
    form.name = '';
    form.dirName = '';
    form.description = '';
    form.from = 'edit';
    form.path = '';
    form.file = '';
    form.template = null;
    form.env = '';
    form.forcePull = false;
    oldFrom.value = 'edit';
};

const onOpenCreate = async () => {
    isEditCompose.value = false;
    resetForm();
    createVisible.value = true;
    loadTemplates();
    loadPath();
};

const composeDirName = (row: Container.ComposeInfo): string => {
    const primary = (row.path || '').split(',')[0];
    const parts = primary.split('/');
    return parts.length >= 2 ? parts[parts.length - 2] : row.name;
};

const composeParentDir = (row: Container.ComposeInfo): string => {
    const primary = (row.path || '').split(',')[0];
    const index = primary.lastIndexOf('/');
    return index === -1 ? primary : primary.slice(0, index);
};

const onEditCompose = async (row: Container.ComposeInfo | null) => {
    if (!row) {
        return;
    }
    isEditCompose.value = true;
    resetForm();
    form.from = 'edit';
    form.dirName = composeDirName(row);
    form.description = row.description || '';
    form.env = row.env || '';
    form.path = row.path || '';
    createVisible.value = true;
    createLoading.value = true;
    try {
        loadTemplates();
        await loadPath();
        composeFile.value = composeParentDir(row);
        const res = await inspect({
            id: row.name,
            type: 'compose',
            detail: (row.path || '').split(',')[0],
        });
        form.file = res.data || '';
    } finally {
        createLoading.value = false;
    }
};

const loadTemplates = async () => {
    const res = await listComposeTemplate();
    templateOptions.value = res.data;
};

const loadPath = async () => {
    const pathRes = await loadBaseDir();
    baseDir.value = pathRes.data;
    hostDataDir.value = pathRes.data;
    try {
        const hostRes = await loadHostDataDir();
        hostDataDir.value = hostRes.data?.hostDataDir || pathRes.data;
    } catch {
        hostDataDir.value = pathRes.data;
    }
    changePath();
};

const displayDataDir = () => hostDataDir.value || baseDir.value;

// The data directory is a bind mount, so the container path and the host path
// point to the same files. Display and jump with the host visible path.
const toHostDataPath = (path: string) => {
    const currentDir = baseDir.value;
    const hostDir = hostDataDir.value;
    if (!path || !currentDir || !hostDir || currentDir === hostDir) {
        return path;
    }
    if (path === currentDir) {
        return hostDir;
    }
    if (path.startsWith(`${currentDir}/`)) {
        return `${hostDir}${path.slice(currentDir.length)}`;
    }
    return path;
};

const changePath = () => {
    if (isEditCompose.value) {
        return;
    }
    composeFile.value = displayDataDir() + '/docker/compose/' + form.dirName;
};

const loadDir = async (path: string) => {
    form.path = path;
    await loadComposeEnv(path).then((res) => {
        form.env = res.data || '';
    });
};

const onEdit = (item: string) => {
    if (item === 'template') {
        changeTemplate();
    }
    if (item === 'form') {
        changeFrom();
    }
};

const changeTemplate = () => {
    for (const item of templateOptions.value) {
        if (form.template === item.id) {
            form.file = item.content;
            break;
        }
    }
};

const changeFrom = () => {
    if ((oldFrom.value === 'edit' || oldFrom.value === 'template') && form.file) {
        ElMessageBox.confirm(i18n.global.t('container.fromChangeHelper'), i18n.global.t('app.source'), {
            confirmButtonText: i18n.global.t('commons.button.confirm'),
            cancelButtonText: i18n.global.t('commons.button.cancel'),
            type: 'info',
        })
            .then(() => {
                if (oldFrom.value === 'template') {
                    form.template = null;
                    form.file = '';
                }
                if (oldFrom.value === 'edit') {
                    form.file = '';
                }
                oldFrom.value = form.from;
            })
            .catch(() => {
                form.from = oldFrom.value;
            });
    } else {
        oldFrom.value = form.from;
    }
};

const openDockerRun = () => {
    dockerRunCommand.value = '';
    dockerRunWarnings.value = [];
    dockerRunIgnored.value = [];
    dockerRunErrors.value = [];
    dockerRunVisible.value = true;
};

const applyDockerRun = () => {
    const result = parseDockerRun(dockerRunCommand.value);
    dockerRunWarnings.value = result.warnings;
    dockerRunIgnored.value = result.ignored;
    const errors: string[] = [];
    for (const item of result.errors) {
        if (item === 'empty') {
            errors.push(i18n.global.t('container.dockerRunEmpty'));
        } else if (item === 'no-image') {
            errors.push(i18n.global.t('container.dockerRunNoImage'));
        } else if (item.startsWith('missing-value:')) {
            errors.push(i18n.global.t('container.dockerRunMissingValue', [item.split(':')[1]]));
        }
    }
    dockerRunErrors.value = errors;
    if (errors.length > 0 || !result.compose) {
        return;
    }
    form.file = result.compose;
    MsgSuccess(i18n.global.t('container.dockerRunApplied'));
    if (result.warnings.length === 0) {
        dockerRunVisible.value = false;
    }
};

const confirmForcePull = async (): Promise<boolean | null> => {
    const forcePull = ref(false);
    try {
        await ElMessageBox({
            title: i18n.global.t('commons.button.save'),
            message: h('div', { class: 'w-full' }, [
                h(
                    ElCheckbox,
                    {
                        onChange: (value: string | number | boolean) => {
                            forcePull.value = Boolean(value);
                        },
                    },
                    {
                        default: () => i18n.global.t('container.forcePull'),
                    },
                ),
                h('div', { class: 'input-help mt-1' }, i18n.global.t('container.forcePullHelper')),
            ]),
            showCancelButton: true,
            confirmButtonText: i18n.global.t('commons.button.confirm'),
            cancelButtonText: i18n.global.t('commons.button.cancel'),
            closeOnClickModal: false,
        });
        return forcePull.value;
    } catch {
        return null;
    }
};

const onSubmit = (formEl: FormInstance | undefined, onlySave: boolean) => {
    if (!formEl) return;
    formEl.validate(async (valid) => {
        if (!valid) return;
        if ((form.from === 'edit' || form.from === 'template') && form.file.length === 0) {
            MsgError(i18n.global.t('container.contentEmpty'));
            return;
        }
        if (isEditCompose.value) {
            await onSubmitEditCompose(onlySave);
            return;
        }
        let forcePull = false;
        if (!onlySave) {
            const result = await confirmForcePull();
            if (result === null) {
                return;
            }
            forcePull = result;
        }
        loading.value = true;
        await testCompose(form)
            .then(async (res) => {
                loading.value = false;
                if (res.data) {
                    form.taskID = newUUID();
                    form.forcePull = forcePull;
                    await upCompose({ ...form, onlySave: onlySave });
                    createVisible.value = false;
                    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
                    if (!onlySave) {
                        openTaskLog(form.taskID);
                    }
                    await search();
                }
            })
            .catch(() => {
                loading.value = false;
            });
    });
};

const onSubmitEditCompose = async (onlySave: boolean) => {
    const row = currentCompose.value;
    if (!row) {
        return;
    }
    let forcePull = false;
    if (!onlySave) {
        const result = await confirmForcePull();
        if (result === null) {
            return;
        }
        forcePull = result;
    }
    const taskID = newUUID();
    loading.value = true;
    await composeUpdate({
        taskID: taskID,
        name: row.name,
        path: row.path,
        content: form.file,
        env: form.env,
        forcePull: forcePull,
        createdBy: row.createdBy,
        onlySave: onlySave,
        description: form.description,
    })
        .then(async () => {
            createVisible.value = false;
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
            if (!onlySave) {
                openTaskLog(taskID);
            }
            await refreshAfterOperate();
        })
        .finally(() => {
            loading.value = false;
        });
};

const openTaskLog = (taskID: string) => {
    taskLogRef.value.openWithTaskID(taskID);
};

const handleClose = () => {
    search();
    taskLogRef.value?.handleClose();
};

const closeTask = () => {
    taskLogRef.value?.handleClose();
};

const openComposeFolder = (row: any) => {
    if (row?.workdir) {
        routerToFileWithPath(toHostDataPath(row.workdir));
    }
};

// 容器列表「目录」：打开该容器内部文件浏览器（与容器详情页一致），而非宿主机目录
const openContainerFolder = (row: any) => {
    if (!row?.containerID) {
        return;
    }
    fileBrowserRef.value?.acceptParams({
        containerID: row.containerID,
        title: i18n.global.t('menu.container') + ' ' + (row.name || ''),
        workingDir: '/',
    });
};

// compose 日志：使用日志抽屉，替代已移除的「日志」标签页
const openComposeLog = (row: any) => {
    if (!row) {
        return;
    }
    composeLogRef.value?.acceptParams({
        compose: row.path || '',
        resource: row.name || '',
        container: '',
        node: currentNode.value,
    });
};

const onInspectContainer = async (item: any) => {
    if (!item.containerID) {
        return;
    }
    const res = await inspect({ id: item.containerID, type: 'container', detail: '' });
    containerInspectRef.value!.acceptParams({ data: res.data, ports: item.ports || [] });
};

const onOpenTerminal = (row: any) => {
    if (row?.containerID) {
        const title = i18n.global.t('menu.container') + ' ' + row.name;
        terminalDialogRef.value?.acceptParams({ containerID: row.containerID, title });
        return;
    }
    const containers = row?.containers || [];
    if (containers.length === 0) {
        return;
    }
    const title = i18n.global.t('menu.container') + ' ' + containers[0].name;
    terminalDialogRef.value?.acceptParams({
        containerID: containers.map((item: any) => item.containerID).join(','),
        title,
    });
};
</script>

<style scoped lang="scss">
.selection-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 6px 0 10px;
}

.selection-badge {
    :deep(.el-badge__content) {
        margin-top: 4px;
    }
}

.dropdown-group {
    height: 24px;
    line-height: 24px;
    padding: 0 16px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
    cursor: default;
}

.name-cell {
    display: flex;
    align-items: center;
    gap: 2px;
    min-width: 0;

    &:hover .name-more {
        opacity: 1;
    }
}

.name-more {
    padding: 0 2px;
    height: auto;
    opacity: 0.35;
    color: var(--el-text-color-secondary);
}

.warning-icon {
    color: var(--el-color-warning);
    font-size: 14px;
}

.compose-pin-button {
    padding: 0 2px;
    height: auto;

    :deep(.compose-pin-icon) {
        width: 1em;
        height: 1em;
        padding: 0;
        vertical-align: middle;
    }
}

.description-text {
    display: block;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
}

.ports-cell {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 4px;
}

.port-chip {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    max-width: 175px;
    height: 22px;
    padding: 0 6px;
    border: 1px solid var(--el-border-color);
    border-radius: 4px;
    background: transparent;
    color: var(--panel-link-color);
    font-size: 14px;
    line-height: 20px;
    cursor: pointer;

    &.no-link {
        color: var(--el-text-color-regular);
        cursor: default;
    }
}

.port-chip-text {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
}

.port-extra {
    font-size: 14px;
}

.update-btn {
    height: 22px;
    padding: 2px 8px;
    font-size: 12px;
}

// 详情页键值/表头底色：以「弹出窗口背景色」为底，微混「基础文本」色派生。
// 默认浅色下 ≈ DPanel 的 #FAFAFA；修改主题的弹出窗背景色 / 基础文本色时同步变化。
.detail-body {
    --detail-kv-bg: var(--el-fill-color-lighter);
    --detail-kv-bg: color-mix(in srgb, var(--el-bg-color-overlay) 97.5%, var(--el-text-color-primary));
    padding: 4px 8px 32px;
}

.detail-section {
    margin-bottom: 34px;
}

.section-head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-bottom: 14px;
}

.section-icon {
    font-size: 15px;
    color: var(--el-text-color-regular);

    svg {
        width: 1em;
        height: 1em;
    }
}

.section-title {
    font-size: 15px;
    color: var(--el-text-color-primary);
}

.primary-icon {
    color: var(--el-color-primary);
}

.action-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;

    :deep(.el-button + .el-button) {
        margin-left: 0;
    }
}

// 删除：实心红底 + 纯白文字（#FF4D4F），与容器详情页保持一致
.delete-solid.el-button--danger {
    --el-button-bg-color: #ff4d4f;
    --el-button-border-color: #ff4d4f;
    --el-button-text-color: #ffffff;
    --el-button-hover-bg-color: #ff7875;
    --el-button-hover-border-color: #ff7875;
    --el-button-hover-text-color: #ffffff;
    --el-button-active-bg-color: #f5222d;
    --el-button-active-border-color: #f5222d;
    --el-button-active-text-color: #ffffff;
}

// 停止 / 重新部署：描边按钮，文字为 #FF4D4F（与容器详情页一致）
// 需压过 Element Plus 的 .el-button--danger.is-plain，故加同层类提高优先级。
.danger-ghost.el-button--danger.is-plain,
.danger-ghost {
    --el-button-text-color: #ff4d4f;
    --el-button-border-color: #ff4d4f;
    --el-button-hover-text-color: #ff4d4f;
    --el-button-hover-border-color: #ff7875;
    --el-button-hover-bg-color: #fff1f0;
    --el-button-active-text-color: #ff4d4f;
    --el-button-active-border-color: #f5222d;
    --el-button-active-bg-color: #fff1f0;
}

// 末尾「删除」：虚线描边红字
.danger-dashed {
    --el-button-text-color: #ff4d4f;
    --el-button-border-color: #ff4d4f;
    --el-button-hover-text-color: #ff4d4f;
    --el-button-hover-border-color: #ff7875;
    --el-button-hover-bg-color: #fff1f0;
    --el-button-active-text-color: #ff4d4f;
    --el-button-active-border-color: #f5222d;
    --el-button-active-bg-color: #fff1f0;

    border-style: dashed;
}

.file-warning {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 24px;
    padding: 10px 16px;
    border-radius: 6px;
    background: var(--el-color-warning-light-9);
    color: var(--el-color-warning);
    font-size: 13px;
}

.container-table {
    :deep(th) {
        background: var(--detail-kv-bg);
        color: var(--el-text-color-regular);
        font-weight: 400;
    }

    :deep(.el-table__cell) {
        font-size: 14px;
    }

    // 状态列由 Status 组件的 el-tag 渲染，Element Plus 默认 12px，需拉到正文 14px
    :deep(.el-tag) {
        font-size: 14px;
    }
}

.port-cell {
    display: flex;
    flex-direction: column;
    gap: 2px;
}

.port-line {
    line-height: 20px;
    font-size: 14px;
    word-break: break-all;
}

.port-link {
    color: var(--panel-link-text-color, var(--el-color-primary));
    cursor: pointer;

    &:hover {
        text-decoration: underline;
    }
}

.port-plain {
    color: var(--el-text-color-regular);
}

// 末尾「删除」推到最右；需压过上方 :deep(.el-button + .el-button) 的归零规则
.action-row :deep(.el-button.push-right) {
    margin-left: auto;
}

.row-actions {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 12px;

    :deep(.el-button + .el-button) {
        margin-left: 0;
    }
}

.panel-head {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 10px;

    &:empty {
        display: none;
    }
}

.create-form {
    padding: 0;
    container-type: inline-size;
}

.create-layout {
    display: flex;
    gap: 40px;
    padding: 8px 24px 24px;
}

.create-left {
    flex: 0 0 34%;
    min-width: 320px;
}

.create-right {
    flex: 1;
    min-width: 0;
}

.env-notice {
    display: block;
    margin-top: 8px;
    font-size: 12px;
    line-height: 20px;
    color: var(--el-text-color-secondary);
}

.env-code {
    margin-top: 10px;
    padding: 10px 14px;
    border-radius: 6px;
    background: #1e1e2e;
    color: #cdd6f4;
    font-family: monospace;
    font-size: 13px;
    white-space: pre;
}

.create-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
}

@media (max-width: 900px) {
    .create-layout {
        flex-direction: column;
    }

    .create-left {
        flex: none;
        min-width: 0;
    }
}

@container (max-width: 760px) {
    .create-layout {
        flex-direction: column;
        gap: 16px;
    }

    .create-left {
        flex: none;
        min-width: 0;
    }
}
</style>
