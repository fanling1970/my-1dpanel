export interface OpsReportSummary {
    generatedAt: string;
    hostname: string;
    os: string;
    arch: string;
    version: string;
    counts: {
        websites: number;
        databases: number;
        apps: number;
        cronjobs: number;
    };
    siteMonitors: {
        total: number;
        healthy: number;
        unhealthy: number;
    };
    recentAlerts: Array<{
        type: string;
        status: string;
        alertDetail: string;
        createdAt: string;
    }>;
}
