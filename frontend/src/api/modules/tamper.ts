import http from '@/api';
import { ResPage } from '@/api/interface';
import { TamperPreview, TamperRecord, TamperRestoreResult, TamperRule, TamperUsage, TamperWebsiteOption } from '@/api/interface/tamper';

export const searchTamper = (param: { page: number; pageSize: number; name: string }) => {
    return http.post<ResPage<TamperRule>>('/tamper/search', param);
};

export const getTamperWebsites = () => {
    return http.get<TamperWebsiteOption[]>('/tamper/websites');
};

export const createTamper = (param: {
    name: string;
    path: string;
    type: string;
    websiteId: number;
    enabled: boolean;
}) => {
    return http.post('/tamper', param);
};

export const updateTamper = (param: {
    id: number;
    name: string;
    path: string;
    type: string;
    websiteId: number;
    enabled: boolean;
}) => {
    return http.post('/tamper/update', param);
};

export const deleteTamper = (id: number) => {
    return http.post('/tamper/del', { id });
};

export const scanTamper = (id: number) => {
    return http.post<TamperRule>('/tamper/scan', { id });
};

export const searchTamperRecords = (param: { page: number; pageSize: number; ruleId: number }) => {
    return http.post<ResPage<TamperRecord>>('/tamper/records', param);
};

export const previewTamperRestore = (id: number) => {
    return http.post<TamperPreview>('/tamper/restore/preview', { id });
};

export const restoreTamper = (id: number) => {
    return http.post<TamperRestoreResult>('/tamper/restore', { id });
};

export const getTamperUsage = () => {
    return http.post<TamperUsage>('/tamper/usage', {});
};

export const updateTamperLimit = (limitMB: number) => {
    return http.post('/tamper/limit', { limitMB });
};
