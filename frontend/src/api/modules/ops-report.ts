import http from '@/api';
import { OpsReportSummary } from '@/api/interface/ops-report';

export const getOpsReportSummary = () => {
    return http.post<OpsReportSummary>('/ops-reports/summary', {});
};
