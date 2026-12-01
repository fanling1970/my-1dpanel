import http from '@/api';
import { ResPage } from '../interface';
import {
    SiteMonitorLogEntry,
    SiteMonitorLogOverview,
    SiteMonitorLogRequestSearch,
    SiteMonitorLogSetting,
    SiteMonitorLogStats,
    SiteMonitorLogStatsReq,
    SiteMonitorLogWebsite,
} from '../interface/site-monitor-log';

export const getSiteMonitorLogSetting = () => {
    return http.get<SiteMonitorLogSetting>('/site-monitors/log/setting');
};

export const updateSiteMonitorLogSetting = (param: SiteMonitorLogSetting) => {
    return http.post('/site-monitors/log/setting', param);
};

export const getSiteMonitorLogOverview = () => {
    return http.get<SiteMonitorLogOverview>('/site-monitors/log/overview');
};

export const getSiteMonitorLogStats = (param: SiteMonitorLogStatsReq) => {
    return http.post<SiteMonitorLogStats>('/site-monitors/log/stats', param);
};

export const searchSiteMonitorLogRequests = (param: SiteMonitorLogRequestSearch) => {
    return http.post<ResPage<SiteMonitorLogEntry>>('/site-monitors/log/requests', param);
};

export const collectSiteMonitorLogs = () => {
    return http.post('/site-monitors/log/collect');
};

export const getSiteMonitorLogWebsites = () => {
    return http.get<SiteMonitorLogWebsite[]>('/site-monitors/log/websites');
};
