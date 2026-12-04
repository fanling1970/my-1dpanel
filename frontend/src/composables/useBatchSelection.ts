import { computed, ref, type ComputedRef, type Ref } from 'vue';

export interface UseBatchSelectionReturn<T = any> {
    selects: Ref<T[]>;
    tableRef: Ref<any>;
    singleItem: ComputedRef<T | null>;
    hasSelection: ComputedRef<boolean>;
    clearSelection: () => void;
}

/**
 * Shared selection state + table handle for list pages that use the
 * <ComplexTable> multi-select together with the <BatchSelectionBar> toolbar.
 *
 * `selects` is bound to the table via `v-model:selects`, `tableRef` is bound
 * via `ref`, and `clearSelection()` delegates to the table's `clearSelects()`.
 */
export function useBatchSelection<T = any>(): UseBatchSelectionReturn<T> {
    const selects = ref<T[]>([]) as Ref<T[]>;
    const tableRef = ref<any>();
    const singleItem = computed<T | null>(() => (selects.value.length === 1 ? selects.value[0] : null));
    const hasSelection = computed<boolean>(() => selects.value.length > 0);
    const clearSelection = () => {
        tableRef.value?.clearSelects();
    };
    return { selects, tableRef, singleItem, hasSelection, clearSelection };
}
