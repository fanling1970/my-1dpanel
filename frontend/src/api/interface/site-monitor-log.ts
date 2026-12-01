export interface SiteMonitorLogSetting {
    enabled: boolean;
    retentionDays: number;
    excludeStatus: string;
    excludeExtensions: string;
    excludeUris: string;
    excludeIps: string;
    excludeUserAgents: string;
    cdn: boolean;
}

export interface SiteMonitorLogDay {
    date: string;
    requests: number;
    status4xx: number;
    status5xx: number;
}

export interface SiteMonitorLogSite {
    alias: string;
    requests: number;
}

export interface SiteMonitorLogOverview {
    todayRequests: number;
    today4xx: number;
    today5xx: number;
    todayIps: number;
    trend: SiteMonitorLogDay[];
    topSites: SiteMonitorLogSite[];
}

export interface SiteMonitorLogKV {
    name: string;
    count: number;
}

export interface SiteMonitorLogStatus {
    status: number;
    count: number;
}

export interface SiteMonitorLogStats {
    requests: number;
    status4xx: number;
    status5xx: number;
    bytes: number;
    topUris: SiteMonitorLogKV[];
    topStatus: SiteMonitorLogStatus[];
    topIps: SiteMonitorLogKV[];
    topUserAgents: SiteMonitorLogKV[];
    trend: SiteMonitorLogDay[];
}

export interface SiteMonitorLogEntry {
    id: number;
    websiteId: number;
    websiteAlias: string;
    logTime: string;
    remoteIp: string;
    method: string;
    uri: string;
    status: number;
    bytes: number;
    userAgent: string;
    referer: string;
}

export interface SiteMonitorLogWebsite {
    id: number;
    alias: string;
    name: string;
}

export interface SiteMonitorLogStatsReq {
    days: number;
    websiteId: number;
}

export interface SiteMonitorLogRequestSearch {
    page: number;
    pageSize: number;
    websiteId: number;
    status: number;
    ip: string;
    uri: string;
}
