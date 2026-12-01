/**
 * 容器运行时长 / 健康状态的展示格式化。
 *
 * 代码抽取自 container/index.vue，实现原样保留，未做行为变更。
 */
export const runTimeUnitZh: Record<string, string> = {
    second: '秒',
    seconds: '秒',
    minute: '分钟',
    minutes: '分钟',
    hour: '小时',
    hours: '小时',
    day: '天',
    days: '天',
    week: '周',
    weeks: '周',
    month: '月',
    months: '月',
    year: '年',
    years: '年',
};
export const formatRunTime = (value?: string) => {
    if (!value) return '';
    let text = value.trim();
    text = text.replace(/^Up\s+/i, '已运行 ');
    text = text.replace(
        /(\d+(?:\.\d+)?)\s+(seconds?|minutes?|hours?|days?|weeks?|months?|years?)/gi,
        (_, num: string, unit: string) => `${num} ${runTimeUnitZh[unit.toLowerCase()]}`,
    );
    text = text
        .replace(/About a minute/i, '约 1 分钟')
        .replace(/About an hour/i, '约 1 小时')
        .replace(/Less than a second/i, '不到 1 秒')
        .replace(/Less than a minute/i, '不到 1 分钟')
        .replace(/\(healthy\)/i, '（健康）')
        .replace(/\(unhealthy\)/i, '（不健康）')
        .replace(/\(health: starting\)/i, '（健康检查中）');
    return text;
};
