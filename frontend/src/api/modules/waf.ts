import http from '@/api';
import { ResPage } from '../interface';
import {
    WafBlockLog,
    WafBlockLogSearch,
    WafOverview,
    WafRule,
    WafRuleCreate,
    WafRuleSearch,
    WafRuleUpdate,
} from '../interface/waf';

export const searchWafRules = (param: WafRuleSearch) => {
    return http.post<ResPage<WafRule>>('/waf/rules/search', param);
};

export const createWafRule = (param: WafRuleCreate) => {
    return http.post('/waf/rules/create', param);
};

export const updateWafRule = (param: WafRuleUpdate) => {
    return http.post('/waf/rules/update', param);
};

export const deleteWafRule = (id: number) => {
    return http.post('/waf/rules/delete', { id });
};

export const toggleWafRule = (id: number, enabled: boolean) => {
    return http.post('/waf/rules/toggle', { id, enabled });
};

export const getWafOverview = () => {
    return http.get<WafOverview>('/waf/overview');
};

export const searchWafBlockLogs = (param: WafBlockLogSearch) => {
    return http.post<ResPage<WafBlockLog>>('/waf/block/logs', param);
};

export const getWafConfig = () => {
    return http.get<{ content: string }>('/waf/config');
};
