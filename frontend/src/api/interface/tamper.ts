export interface TamperRule {
    id: number;
    name: string;
    path: string;
    type: string;
    websiteId: number;
    websiteAlias: string;
    enabled: boolean;
    status: string;
    fileCount: number;
    totalProtect: number;
    todayProtect: number;
    backupSize: number;
    backedUp: number;
    unbacked: number;
    lastCheckAt: string | null;
    createdAt: string;
}

export interface TamperWebsiteOption {
    id: number;
    name: string;
    alias: string;
    path: string;
}

export interface TamperChange {
    path: string;
    action: string;
}

export interface TamperPreview {
    changes: TamperChange[];
    restorable: number;
    deletable: number;
    unavailable: number;
}

export interface TamperRestoreResult {
    restored: number;
    deleted: number;
    failed: number;
    unavailable: number;
}

export interface TamperUsage {
    usedBytes: number;
    limitMB: number;
}

export interface TamperRecord {
    id: number;
    ruleId: number;
    path: string;
    action: string;
    createdAt: string;
}
