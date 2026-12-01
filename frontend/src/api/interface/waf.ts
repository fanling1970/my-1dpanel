export interface WafRule {
    id: number;
    kind: string;
    type: string;
    rule: string;
    remark: string;
    enabled: boolean;
    createdAt: string;
}

export interface WafBlockLog {
    id: number;
    logTime: string;
    websiteAlias: string;
    remoteIp: string;
    uri: string;
    method: string;
    userAgent: string;
    ruleType: string;
    rule: string;
    action: string;
}

export interface WafOverview {
    totalRules: number;
    enabledRules: number;
    blackRules: number;
    whiteRules: number;
    blockCount: number;
}

export interface WafRuleSearch {
    page: number;
    pageSize: number;
    kind: string;
    type: string;
    rule: string;
}

export interface WafRuleCreate {
    kind: string;
    type: string;
    rule: string;
    remark: string;
    enabled: boolean;
}

export interface WafRuleUpdate extends WafRuleCreate {
    id: number;
}

export interface WafBlockLogSearch {
    page: number;
    pageSize: number;
    ip: string;
    rule: string;
}
