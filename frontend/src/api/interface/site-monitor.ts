export interface SiteMonitor {
    id: number;
    name: string;
    url: string;
    interval: number;
    timeout: number;
    enabled: boolean;
    status: string;
    statusCode: number;
    latency: number;
    message: string;
    lastCheckAt: string | null;
    total: number;
    success: number;
    uptime: number;
    createdAt: string;
}

export interface SiteMonitorCreate {
    name: string;
    url: string;
    interval: number;
    timeout: number;
    enabled: boolean;
}

export interface SiteMonitorUpdate extends SiteMonitorCreate {
    id: number;
}

export interface SiteMonitorRecord {
    id: number;
    monitorId: number;
    success: boolean;
    statusCode: number;
    latency: number;
    message: string;
    createdAt: string;
}

export interface SiteMonitorSearch {
    page: number;
    pageSize: number;
    name: string;
}

export interface SiteMonitorRecordSearch {
    page: number;
    pageSize: number;
    monitorId: number;
}
