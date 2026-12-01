import { nextTick, onActivated, onBeforeUnmount, onMounted, ref, type Ref } from 'vue';

const BASE_HEIGHT_DIFF = 300;

/** 让表格恰好填满 app-main 剩余高度，页面不整体滚动，仅表格内部滚动。 */
export const useFitTableHeight = (tableRef: Ref<any>, viewMode?: Ref<string>) => {
    const heightDiff = ref(BASE_HEIGHT_DIFF);
    let frame = 0;

    const adjustTableHeight = () => {
        cancelAnimationFrame(frame);
        frame = requestAnimationFrame(() => {
            if (viewMode && viewMode.value !== 'table') return;
            const tableEl = tableRef.value?.$el as HTMLElement | undefined;
            const appMain = tableEl?.closest('.app-main') as HTMLElement | null;
            if (!tableEl || !appMain) return;
            const appStyle = getComputedStyle(appMain);
            const appRect = appMain.getBoundingClientRect();
            const tableContentTop =
                tableEl.getBoundingClientRect().top - (appRect.top + appMain.clientTop) + appMain.scrollTop;
            const available =
                appMain.clientHeight -
                parseFloat(appStyle.paddingTop || '0') -
                parseFloat(appStyle.paddingBottom || '0') -
                tableContentTop;
            const cardBody = tableEl.closest('.el-card__body') as HTMLElement | null;
            const cardInset = cardBody ? parseFloat(getComputedStyle(cardBody).paddingBottom || '0') + 1 : 0;
            const overflow = tableEl.offsetHeight - (available - cardInset);
            if (overflow > 1) {
                heightDiff.value = Math.min(600, heightDiff.value + Math.ceil(overflow));
            }
        });
    };

    const resetTableHeight = () => {
        heightDiff.value = BASE_HEIGHT_DIFF;
        nextTick(adjustTableHeight);
    };

    onMounted(() => {
        nextTick(adjustTableHeight);
        window.addEventListener('resize', resetTableHeight);
    });
    onActivated(() => nextTick(adjustTableHeight));
    onBeforeUnmount(() => {
        cancelAnimationFrame(frame);
        window.removeEventListener('resize', resetTableHeight);
    });

    return { heightDiff, adjustTableHeight, resetTableHeight };
};
