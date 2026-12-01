import http from '@/api';
import { ResPage } from '@/api/interface';
import { SiteMonitor, SiteMonitorCreate, SiteMonitorRecord, SiteMonitorRecordSearch, SiteMonitorSearch, SiteMonitorUpdate } from '@/api/interface/site-monitor';

export const searchSiteMonitors = (param: SiteMonitorSearch) => {
    return http.post<ResPage<SiteMonitor>>('/site-monitors/search', param);
};

export const createSiteMonitor = (param: SiteMonitorCreate) => {
    return http.post('/site-monitors', param);
};

export const updateSiteMonitor = (param: SiteMonitorUpdate) => {
    return http.post('/site-monitors/update', param);
};

export const deleteSiteMonitor = (id: number) => {
    return http.post('/site-monitors/del', { id });
};

export const checkSiteMonitor = (id: number) => {
    return http.post<SiteMonitor>('/site-monitors/check', { id });
};

export const searchSiteMonitorRecords = (param: SiteMonitorRecordSearch) => {
    return http.post<ResPage<SiteMonitorRecord>>('/site-monitors/records', param);
};
