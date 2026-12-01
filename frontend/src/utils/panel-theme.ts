import { onBeforeUnmount, onMounted } from 'vue';
import GlobalStore from '@/store/modules/global';
import { MenuStore } from '@/store/modules/menu';
import {
    defaultPanelCustomTheme,
    defaultPanelTheme,
    NO_CUSTOM_COLOR,
    isSolidDarkBase,
    type PanelCloseLayer,
    type PanelColorMode,
    type PanelCustomThemeSettings,
    type PanelDrawerPosition,
    type PanelFontSize,
    type PanelFooterLink,
    type PanelMenuDefault,
    type PanelOpenMode,
    type PanelOverlayStyle,
    type PanelSkin,
    type PanelTablePageSize,
    type PanelTextLayout,
    type PanelThemeSettings,
} from '@/utils/panel-theme-default';

export { defaultPanelCustomTheme, defaultPanelTheme, NO_CUSTOM_COLOR };
export type {
    PanelCloseLayer,
    PanelColorMode,
    PanelCustomThemeSettings,
    PanelDrawerPosition,
    PanelFontSize,
    PanelFooterLink,
    PanelMenuDefault,
    PanelOpenMode,
    PanelOverlayStyle,
    PanelSkin,
    PanelTablePageSize,
    PanelTextLayout,
    PanelThemeSettings,
} from '@/utils/panel-theme-default';

const skins: PanelSkin[] = ['light', 'dark', 'auto', 'custom'];
const colorModes: PanelColorMode[] = ['dark', 'light', 'solid'];
const textLayouts: PanelTextLayout[] = ['default', 'compact'];
const menuDefaults: PanelMenuDefault[] = ['expand', 'collapse'];
const fontSizes: PanelFontSize[] = ['small', 'standard', 'large', 'xlarge'];
const tablePageSizes: PanelTablePageSize[] = [10, 20, 50, 100];
const overlayStyles: PanelOverlayStyle[] = ['default', 'frosted', 'transparent'];
const closeLayers: PanelCloseLayer[] = ['single', 'double', 'none'];
const openModes: PanelOpenMode[] = ['drawer', 'dialog'];
const drawerPositions: PanelDrawerPosition[] = ['right', 'left', 'top', 'bottom'];

const pick = <T>(value: unknown, options: T[], fallback: T): T => {
    return options.includes(value as T) ? (value as T) : fallback;
};

const colorPattern = /^#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?$/;

const colorValue = (value: unknown, fallback: string): string => {
    return typeof value === 'string' && colorPattern.test(value) ? value : fallback;
};

const textValue = (value: unknown, max: number): string => {
    if (typeof value !== 'string') {
        return '';
    }
    return value.slice(0, max);
};

const normalizeFooterLinks = (value: unknown): PanelFooterLink[] => {
    if (!Array.isArray(value)) {
        return [];
    }
    return value
        .slice(0, 10)
        .map((item) => ({
            label: textValue((item as PanelFooterLink)?.label, 32),
            url: textValue((item as PanelFooterLink)?.url, 512),
        }))
        .filter((item) => item.label || item.url);
};

export const normalizeCustomTheme = (raw: unknown): PanelCustomThemeSettings => {
    const defaults = defaultPanelCustomTheme;
    if (!raw || typeof raw !== 'object') {
        return { ...defaults, footerLinks: [] };
    }
    const source = raw as Partial<PanelCustomThemeSettings>;
    const radius = typeof source.radius === 'number' && source.radius >= 0 && source.radius <= 24 ? source.radius : defaults.radius;
    return {
        colorEnabled: typeof source.colorEnabled === 'boolean' ? source.colorEnabled : defaults.colorEnabled,
        styleEnabled: typeof source.styleEnabled === 'boolean' ? source.styleEnabled : defaults.styleEnabled,
        brandColor: colorValue(source.brandColor, defaults.brandColor),
        mainBgColor: colorValue(source.mainBgColor, defaults.mainBgColor),
        popupBgColor: colorValue(source.popupBgColor, defaults.popupBgColor),
        textColor: colorValue(source.textColor, defaults.textColor),
        linkColor: colorValue(source.linkColor, defaults.linkColor),
        borderColor: colorValue(source.borderColor, defaults.borderColor),
        wireframe: typeof source.wireframe === 'boolean' ? source.wireframe : defaults.wireframe,
        radius,
        title: textValue(source.title, 64),
        description: textValue(source.description, 64),
        logo: textValue(source.logo, 256),
        logoCollapsed: textValue(source.logoCollapsed, 256),
        favicon: textValue(source.favicon, 256),
        bgImage: textValue(source.bgImage, 256),
        bgVideo: textValue(source.bgVideo, 256),
        bgImageUrl: textValue(source.bgImageUrl, 1024),
        bgVideoUrl: textValue(source.bgVideoUrl, 1024),
        footerLinks: normalizeFooterLinks(source.footerLinks),
        copyright: textValue(source.copyright, 256),
        loginLogo: textValue(source.loginLogo, 256),
        loginBgImage: textValue(source.loginBgImage, 256),
        loginBgVideo: textValue(source.loginBgVideo, 256),
        loginBgImageUrl: textValue(source.loginBgImageUrl, 1024),
        loginBgVideoUrl: textValue(source.loginBgVideoUrl, 1024),
    };
};

export const normalizePanelTheme = (
    raw: string | Partial<PanelThemeSettings> | undefined | null,
): PanelThemeSettings => {
    let source: Partial<PanelThemeSettings> = {};
    if (typeof raw === 'string') {
        try {
            source = JSON.parse(raw) as Partial<PanelThemeSettings>;
        } catch {
            source = {};
        }
    } else if (raw && typeof raw === 'object') {
        source = raw;
    }
    return {
        skin: pick(source.skin, skins, defaultPanelTheme.skin),
        customColor:
            typeof source.customColor === 'string' && /^#[0-9a-fA-F]{6}$/.test(source.customColor)
                ? source.customColor
                : defaultPanelTheme.customColor,
        customColorMode: pick(source.customColorMode, colorModes, defaultPanelTheme.customColorMode),
        textLayout: pick(source.textLayout, textLayouts, defaultPanelTheme.textLayout),
        menuDefault: pick(source.menuDefault, menuDefaults, defaultPanelTheme.menuDefault),
        fontSize: pick(source.fontSize, fontSizes, defaultPanelTheme.fontSize),
        tablePageSize: pick(source.tablePageSize, tablePageSizes, defaultPanelTheme.tablePageSize),
        overlayStyle: pick(source.overlayStyle, overlayStyles, defaultPanelTheme.overlayStyle),
        closeLayer: pick(source.closeLayer, closeLayers, defaultPanelTheme.closeLayer),
        escClose: typeof source.escClose === 'boolean' ? source.escClose : defaultPanelTheme.escClose,
        openMode: pick(source.openMode, openModes, defaultPanelTheme.openMode),
        drawerPosition: pick(source.drawerPosition, drawerPositions, defaultPanelTheme.drawerPosition),
        custom: normalizeCustomTheme(source.custom),
    };
};

const themeStyleProps = [
    '--panel-color-primary',
    '--panel-color-primary-light-1',
    '--panel-color-primary-light-2',
    '--panel-color-primary-light-3',
    '--panel-color-primary-light-4',
    '--panel-color-primary-light-5',
    '--panel-color-primary-light-6',
    '--panel-color-primary-light-7',
    '--panel-color-primary-light-8',
    '--panel-color-primary-light-9',
    '--el-color-primary',
    '--el-color-primary-light-3',
    '--el-color-primary-light-5',
    '--el-color-primary-light-7',
    '--el-color-primary-light-8',
    '--el-color-primary-light-9',
    '--el-color-primary-dark-2',
    '--panel-window-bg-color',
    '--panel-popup-bg-color',
    '--panel-menu-bg-color',
    '--panel-footer-bg',
    '--panel-tabs-bg-color',
    '--panel-button-active',
    '--panel-button-bg-color',
    '--panel-button-text-color',
    '--panel-text-color',
    '--panel-link-text-color',
    '--panel-border-color',
    '--panel-radius',
    '--el-border-color',
    '--el-border-color-light',
    '--el-border-color-lighter',
];

const themeDatasets = [
    'panelColorEnabled',
    'panelStyleEnabled',
    'panelWireframe',
    'panelWindowBg',
    'panelPopupBg',
    'panelTextColor',
    'panelLinkColor',
    'panelBorderColor',
    'panelCustomBg',
];

interface RgbaColor {
    r: number;
    g: number;
    b: number;
    a: number;
}

const parseHexColor = (value: string): RgbaColor | null => {
    if (!colorPattern.test(value)) {
        return null;
    }
    const hex = value.slice(1);
    return {
        r: parseInt(hex.slice(0, 2), 16),
        g: parseInt(hex.slice(2, 4), 16),
        b: parseInt(hex.slice(4, 6), 16),
        a: hex.length === 8 ? parseInt(hex.slice(6, 8), 16) : 255,
    };
};

const toCssColor = (color: RgbaColor): string => {
    return `rgba(${color.r}, ${color.g}, ${color.b}, ${(color.a / 255).toFixed(3)})`;
};

const mixWith = (channel: number, target: number, weight: number): number => {
    return Math.round(channel + (target - channel) * weight);
};

let derivedProps: string[] = [];

interface HslColor {
    h: number;
    s: number;
    l: number;
}

const clampNumber = (value: number, min: number, max: number): number => Math.min(max, Math.max(min, value));

const hexToHsl = (value: string): HslColor | null => {
    const color = parseHexColor(value);
    if (!color) {
        return null;
    }
    const r = color.r / 255;
    const g = color.g / 255;
    const b = color.b / 255;
    const max = Math.max(r, g, b);
    const min = Math.min(r, g, b);
    const l = (max + min) / 2;
    const delta = max - min;
    let h = 0;
    let s = 0;
    if (delta !== 0) {
        s = l > 0.5 ? delta / (2 - max - min) : delta / (max + min);
        switch (max) {
            case r:
                h = (g - b) / delta + (g < b ? 6 : 0);
                break;
            case g:
                h = (b - r) / delta + 2;
                break;
            default:
                h = (r - g) / delta + 4;
                break;
        }
        h *= 60;
    }
    return { h, s: s * 100, l: l * 100 };
};

const hslToHex = ({ h, s, l }: HslColor): string => {
    const hue = (((h % 360) + 360) % 360) / 360;
    const sat = clampNumber(s, 0, 100) / 100;
    const light = clampNumber(l, 0, 100) / 100;
    const hue2rgb = (p: number, q: number, t: number): number => {
        let tmp = t;
        if (tmp < 0) tmp += 1;
        if (tmp > 1) tmp -= 1;
        if (tmp < 1 / 6) return p + (q - p) * 6 * tmp;
        if (tmp < 1 / 2) return q;
        if (tmp < 2 / 3) return p + (q - p) * (2 / 3 - tmp) * 6;
        return p;
    };
    const q = light < 0.5 ? light * (1 + sat) : light + sat - light * sat;
    const p = 2 * light - q;
    const channel = (t: number): string => {
        const value = Math.round(hue2rgb(p, q, t) * 255);
        return value.toString(16).padStart(2, '0');
    };
    return `#${channel(hue + 1 / 3)}${channel(hue)}${channel(hue - 1 / 3)}`;
};

const mixHexColor = (from: string, to: string, weight: number): string => {
    const a = parseHexColor(from);
    const b = parseHexColor(to);
    if (!a || !b) {
        return from;
    }
    const w = clampNumber(weight, 0, 1);
    return toCssColor({
        r: mixWith(a.r, b.r, w),
        g: mixWith(a.g, b.g, w),
        b: mixWith(a.b, b.b, w),
        // 保留前景色透明度：自定义色支持 8 位 #RRGGBBAA，混白不应把 alpha 拍平成 255
        a: a.a,
    });
};

/**
 * 由单个基色派生一整套暗色风格的根节点令牌：
 * 中性面跟随基色色相、语义色保留可识别色相并与基色饱和度协调。
 */
export const deriveThemePalette = (
    baseValue: string,
    mode: PanelColorMode = 'dark',
): Record<string, string> => {
    const baseHsl = hexToHsl(baseValue) || { h: 220, s: 80, l: 55 };
    const isSolid = mode === 'solid';
    const solidDark = isSolid && isSolidDarkBase(baseValue);
    const isLight = mode === 'light' || (isSolid && !solidDark);
    const neutralSat = isLight
        ? clampNumber(baseHsl.s * 0.1, 3, 12)
        : clampNumber(baseHsl.s * 0.22, 6, 30);
    const textSat = isLight ? clampNumber(baseHsl.s * 0.08, 2, 10) : clampNumber(baseHsl.s * 0.1, 3, 14);
    const brand = isSolid
        ? hslToHex({
              h: baseHsl.h,
              s: baseHsl.s < 8 ? 0 : clampNumber(baseHsl.s, 25, 85),
              l: solidDark
                  ? clampNumber(baseHsl.l + 35, 58, 80)
                  : clampNumber(baseHsl.l - 30, 24, 46),
          })
        : isLight
          ? hslToHex({
                h: baseHsl.h,
                s: clampNumber(baseHsl.s, 0, 85),
                l: clampNumber(baseHsl.l > 62 ? 45 : baseHsl.l, 36, 58),
            })
          : hslToHex({ h: baseHsl.h, s: clampNumber(baseHsl.s, 30, 95), l: clampNumber(baseHsl.l, 45, 65) });
    const surface = (l: number): string => hslToHex({ h: baseHsl.h, s: neutralSat, l });
    const text = (l: number): string => hslToHex({ h: baseHsl.h, s: textSat, l });
    // 单色基底：所有背景面都使用基色本身，不做明暗/层次推导。
    const solidSurface = (weight: number): string =>
        mixHexColor(baseValue, solidDark ? '#ffffff' : '#000000', weight);

    // 浅色模式：文字由深到浅（18 -> 68），背景由浅到白（97 -> 100）；暗色模式相反。
    const bg1 = isLight ? text(18) : text(93);
    const bg2 = isLight ? text(28) : text(84);
    const bg3 = isLight ? text(42) : text(72);
    const bg4 = isLight ? text(58) : text(60);
    const bg5 = isLight ? text(68) : text(48);
    const bg6 = isLight ? text(76) : text(38);
    const bg7 = isSolid ? solidSurface(0.12) : isLight ? surface(80) : surface(30);
    const bg8 = isSolid ? solidSurface(0.22) : isLight ? surface(86) : surface(22);
    const bg9 = isSolid ? baseValue : isLight ? surface(97) : surface(9);
    const bg10 = isSolid ? baseValue : isLight ? surface(100) : surface(13);
    const bg11 = isSolid ? solidSurface(0.3) : isLight ? surface(52) : surface(42);
    const bg12 = isSolid ? solidSurface(0.08) : isLight ? surface(12) : surface(6);
    const bg13 = '#000000';
    const popup = isSolid ? baseValue : isLight ? surface(100) : surface(16);
    const link = isSolid
        ? hslToHex({
              h: baseHsl.h,
              s: baseHsl.s < 8 ? 0 : clampNumber(baseHsl.s, 40, 85),
              l: solidDark
                  ? clampNumber(baseHsl.l + 28, 62, 85)
                  : clampNumber(baseHsl.l - 28, 26, 44),
          })
        : isLight
          ? hslToHex({
                h: baseHsl.h,
                s: baseHsl.s < 8 ? 0 : clampNumber(baseHsl.s, 40, 85),
                l: clampNumber(baseHsl.l - 18, 32, 46),
            })
          : hslToHex({
                h: baseHsl.h,
                s: clampNumber(baseHsl.s, 40, 85),
                l: clampNumber(baseHsl.l + 18, 58, 78),
            });
    const success = isLight
        ? hslToHex({ h: 140, s: clampNumber(baseHsl.s, 40, 65), l: 42 })
        : hslToHex({ h: 140, s: clampNumber(baseHsl.s, 35, 60), l: 52 });
    const warning = isLight
        ? hslToHex({ h: 40, s: clampNumber(baseHsl.s, 65, 90), l: 42 })
        : hslToHex({ h: 40, s: clampNumber(baseHsl.s, 60, 90), l: 60 });
    const danger = isLight
        ? hslToHex({ h: 356, s: clampNumber(baseHsl.s, 60, 80), l: 52 })
        : hslToHex({ h: 356, s: clampNumber(baseHsl.s, 55, 75), l: 58 });

    const primaryLight1 = isLight ? mixHexColor(brand, '#ffffff', 0.1) : mixHexColor(brand, '#ffffff', 0.45);
    const primaryLight2 = isLight ? mixHexColor(brand, '#ffffff', 0.2) : mixHexColor(brand, '#ffffff', 0.3);
    const primaryLight3 = isLight ? mixHexColor(brand, '#ffffff', 0.3) : mixHexColor(brand, '#ffffff', 0.18);
    const primaryLight4 = isLight ? mixHexColor(brand, '#ffffff', 0.4) : brand;
    const primaryLight5 = isLight ? mixHexColor(brand, '#ffffff', 0.5) : mixHexColor(brand, bg10, 0.5);
    const primaryLight6 = isLight ? mixHexColor(brand, '#ffffff', 0.6) : mixHexColor(brand, bg10, 0.6);
    const primaryLight7 = isLight ? mixHexColor(brand, '#ffffff', 0.7) : mixHexColor(brand, bg10, 0.7);
    const primaryLight8 = isLight ? mixHexColor(brand, '#ffffff', 0.8) : mixHexColor(brand, bg10, 0.8);
    const primaryLight9 = isLight ? mixHexColor(brand, '#ffffff', 0.9) : mixHexColor(brand, bg10, 0.9);
    const primaryDark2 = mixHexColor(brand, '#000000', 0.2);

    return {
        '--panel-color-primary': brand,
        '--panel-color-primary-light-1': primaryLight1,
        '--panel-color-primary-light-2': primaryLight2,
        '--panel-color-primary-light-3': primaryLight3,
        '--panel-color-primary-light-4': primaryLight4,
        '--panel-color-primary-light-5': primaryLight5,
        '--panel-color-primary-light-6': primaryLight6,
        '--panel-color-primary-light-7': primaryLight7,
        '--panel-color-primary-light-8': primaryLight8,
        '--panel-color-primary-light-9': primaryLight9,
        '--el-color-primary': brand,
        '--el-color-primary-light-1': primaryLight1,
        '--el-color-primary-light-2': primaryLight2,
        '--el-color-primary-light-3': primaryLight3,
        '--el-color-primary-light-4': primaryLight4,
        '--el-color-primary-light-5': primaryLight5,
        '--el-color-primary-light-6': primaryLight6,
        '--el-color-primary-light-7': primaryLight7,
        '--el-color-primary-light-8': primaryLight8,
        '--el-color-primary-light-9': primaryLight9,
        '--el-color-primary-dark-2': primaryDark2,
        '--panel-main-bg-color-1': bg1,
        '--panel-main-bg-color-2': bg2,
        '--panel-main-bg-color-3': bg3,
        '--panel-main-bg-color-4': bg4,
        '--panel-main-bg-color-5': bg5,
        '--panel-main-bg-color-6': bg6,
        '--panel-main-bg-color-7': bg7,
        '--panel-main-bg-color-8': bg8,
        '--panel-main-bg-color-9': bg9,
        '--panel-main-bg-color-10': bg10,
        '--panel-main-bg-color-11': bg11,
        '--panel-main-bg-color-12': bg12,
        '--panel-main-bg-color-13': bg13,
        '--panel-project-bg-color': bg9,
        '--panel-window-bg-color': bg10,
        '--panel-popup-bg-color': popup,
        '--panel-text-color': bg1,
        '--panel-link-text-color': link,
        '--panel-menu-text-color': bg2,
        '--panel-menu-bg-color': bg10,
        '--panel-border-color': bg8,
        '--panel-border': `1px solid ${bg8}`,
        '--panel-button-active': bg10,
        '--panel-button-text-color': bg10,
        '--panel-button-bg-color': brand,
        '--panel-footer-bg': bg9,
        '--panel-footer-border': bg7,
        '--panel-terminal-bg-color': bg10,
        '--panel-terminal-tag-bg-color': bg10,
        '--panel-terminal-tag-active-bg-color': bg10,
        '--panel-terminal-tag-active-text-color': brand,
        '--panel-terminal-tag-hover-text-color': brand,
        '--panel-terminal-tag-text-color': bg2,
        '--panel-logs-bg-color': isSolid ? solidSurface(0.06) : isLight ? surface(94) : surface(7),
        '--panel-alert-bg-color': bg10,
        '--panel-node-card-bg-color': isSolid ? bg8 : isLight ? bg10 : bg8,
        '--panel-pie-bg-color': bg8,
        '--panel-code-header-footer-color': isSolid ? solidSurface(0.08) : isLight ? surface(92) : bg12,
        '--panel-alert-error-bg-color': isSolid
            ? mixHexColor(danger, baseValue, 0.85)
            : isLight
              ? mixHexColor(danger, '#ffffff', 0.9)
              : mixHexColor(danger, bg9, 0.85),
        '--panel-alert-error-text-color': danger,
        '--panel-alert-error-hover-bg-color': isLight
            ? mixHexColor(danger, '#000000', 0.15)
            : mixHexColor(danger, '#ffffff', 0.2),
        '--panel-alert-success-bg-color': isSolid
            ? mixHexColor(success, baseValue, 0.85)
            : isLight
              ? mixHexColor(success, '#ffffff', 0.9)
              : mixHexColor(success, bg9, 0.85),
        '--panel-alert-success-text-color': success,
        '--panel-alert-success-hover-bg-color': isLight
            ? mixHexColor(success, '#000000', 0.15)
            : mixHexColor(success, '#ffffff', 0.2),
        '--panel-alert-warning-bg-color': isSolid
            ? mixHexColor(warning, baseValue, 0.85)
            : isLight
              ? mixHexColor(warning, '#ffffff', 0.9)
              : mixHexColor(warning, bg9, 0.85),
        '--panel-alert-warning-text-color': warning,
        '--panel-alert-warning-hover-bg-color': isLight
            ? mixHexColor(warning, '#000000', 0.15)
            : mixHexColor(warning, '#ffffff', 0.2),
        '--panel-alert-info-bg-color': isSolid ? solidSurface(0.06) : isLight ? surface(94) : bg8,
        '--panel-alert-info-text-color': bg2,
        '--panel-alert-info-hover-bg-color': bg7,
        '--el-color-success': success,
        '--el-color-success-light-5': isLight
            ? mixHexColor(success, '#ffffff', 0.5)
            : mixHexColor(success, bg10, 0.35),
        '--el-color-success-light-8': isLight
            ? mixHexColor(success, '#ffffff', 0.8)
            : mixHexColor(success, bg10, 0.75),
        '--el-color-success-light-9': isLight ? mixHexColor(success, '#ffffff', 0.92) : bg9,
        '--el-color-warning': warning,
        '--el-color-warning-light-5': isLight
            ? mixHexColor(warning, '#ffffff', 0.5)
            : mixHexColor(warning, bg10, 0.35),
        '--el-color-warning-light-8': isLight
            ? mixHexColor(warning, '#ffffff', 0.8)
            : mixHexColor(warning, bg10, 0.75),
        '--el-color-warning-light-9': isLight ? mixHexColor(warning, '#ffffff', 0.92) : bg9,
        '--el-color-danger': danger,
        '--el-color-danger-light-5': isLight
            ? mixHexColor(danger, '#ffffff', 0.5)
            : mixHexColor(danger, bg10, 0.35),
        '--el-color-danger-light-8': isLight
            ? mixHexColor(danger, '#ffffff', 0.8)
            : mixHexColor(danger, bg10, 0.75),
        '--el-color-danger-light-9': isLight ? mixHexColor(danger, '#ffffff', 0.92) : bg9,
        '--el-color-error': danger,
        '--el-color-error-light-5': isLight
            ? mixHexColor(danger, '#ffffff', 0.5)
            : mixHexColor(danger, bg10, 0.35),
        '--el-color-error-light-8': isLight
            ? mixHexColor(danger, '#ffffff', 0.8)
            : mixHexColor(danger, bg10, 0.75),
        '--el-color-error-light-9': isLight ? mixHexColor(danger, '#ffffff', 0.92) : bg9,
        '--el-color-info': bg3,
        '--el-color-info-light-5': bg3,
        '--el-color-info-light-8': bg3,
        '--el-color-info-light-9': bg9,
        '--el-bg-color': bg9,
        '--el-bg-color-overlay': popup,
        '--el-dialog-bg-color': popup,
        '--el-fill-color-blank': bg10,
        '--el-fill-color': bg9,
        '--el-fill-color-light': isSolid ? solidSurface(0.06) : isLight ? bg9 : bg10,
        '--el-fill-color-lighter': isSolid ? solidSurface(0.04) : isLight ? bg10 : bg9,
        '--el-fill-color-extra-light': isSolid ? solidSurface(0.02) : isLight ? bg10 : bg9,
        '--el-fill-color-dark': isSolid ? solidSurface(0.1) : isLight ? surface(91) : bg8,
        '--el-fill-color-darker': isSolid ? solidSurface(0.16) : isLight ? surface(88) : bg7,
        '--el-border-color': bg8,
        '--el-border-color-light': isSolid ? solidSurface(0.14) : isLight ? surface(90) : bg8,
        '--el-border-color-lighter': isSolid ? solidSurface(0.08) : isLight ? surface(93) : bg8,
        '--el-border-color-darker': isSolid ? solidSurface(0.3) : isLight ? surface(78) : bg6,
        '--el-text-color-primary': isLight ? bg1 : bg2,
        '--el-text-color-regular': bg2,
        '--el-text-color-secondary': isLight ? bg4 : bg3,
        '--el-text-color-placeholder': isLight ? bg5 : bg4,
        '--el-text-color-disabled': bg5,
        '--el-menu-item-bg-color': bg9,
        '--el-menu-item-bg-color-active': bg8,
        '--el-menu-hover-bg-color': bg8,
        '--el-menu-text-color': bg2,
        '--el-scrollbar-bg-color': bg8,
    };
};

const applyDerivedPalette = (root: HTMLElement, baseValue: string, mode: PanelColorMode) => {
    const palette = deriveThemePalette(baseValue, mode);
    derivedProps = Object.keys(palette);
    Object.entries(palette).forEach(([prop, value]) => root.style.setProperty(prop, value));
    // 派生模式同时启用主窗口/弹窗背景层，保证卡片与弹层使用派生色。
    root.dataset.panelWindowBg = 'true';
    root.dataset.panelPopupBg = 'true';
};

const isVisibleColor = (value: string): boolean => {
    const color = parseHexColor(value);
    return !!color && color.a > 0;
};

const applyBrandColor = (root: HTMLElement, value: string) => {
    const color = parseHexColor(value);
    if (!color) {
        return;
    }
    root.style.setProperty('--panel-color-primary', toCssColor(color));
    root.style.setProperty('--el-color-primary', toCssColor(color));
    for (let level = 1; level <= 9; level++) {
        const mixed: RgbaColor = {
            r: mixWith(color.r, 255, level / 10),
            g: mixWith(color.g, 255, level / 10),
            b: mixWith(color.b, 255, level / 10),
            a: color.a,
        };
        root.style.setProperty(`--panel-color-primary-light-${level}`, toCssColor(mixed));
    }
    root.style.setProperty('--el-color-primary-light-3', `var(--panel-color-primary-light-1)`);
    root.style.setProperty('--el-color-primary-light-5', `var(--panel-color-primary-light-5)`);
    root.style.setProperty('--el-color-primary-light-7', `var(--panel-color-primary-light-7)`);
    root.style.setProperty('--el-color-primary-light-8', `var(--panel-color-primary-light-8)`);
    root.style.setProperty('--el-color-primary-light-9', `var(--panel-color-primary-light-9)`);
    const dark: RgbaColor = {
        r: mixWith(color.r, 0, 0.2),
        g: mixWith(color.g, 0, 0.2),
        b: mixWith(color.b, 0, 0.2),
        a: color.a,
    };
    root.style.setProperty('--el-color-primary-dark-2', toCssColor(dark));
};

const applyCustomColors = (root: HTMLElement, custom: PanelCustomThemeSettings) => {
    if (!custom.colorEnabled) {
        return;
    }
    if (isVisibleColor(custom.brandColor)) {
        applyBrandColor(root, custom.brandColor);
    }
    if (isVisibleColor(custom.mainBgColor)) {
        root.style.setProperty('--panel-window-bg-color', custom.mainBgColor);
        root.style.setProperty('--el-fill-color-blank', custom.mainBgColor);
        // 底部说明行跟随主窗口背景色，对齐 DPanel 的底部条
        root.style.setProperty('--panel-footer-bg', custom.mainBgColor);
        // 顶部菜单栏取主窗口色向白混合，形成 DPanel 的浅色顶栏
        const tabsBg = mixHexColor(custom.mainBgColor, '#ffffff', 0.6);
        root.style.setProperty('--panel-tabs-bg-color', tabsBg);
        // 顶部模块按钮组：未选中态与顶栏同底色，选中态用主窗口原色，对齐 DPanel
        root.style.setProperty('--panel-button-active', tabsBg);
        root.style.setProperty('--panel-button-bg-color', custom.mainBgColor);
        // 选中态底色是主窗口原色，文字取同色相的深色版，避免浅色底上出现浅色字
        root.style.setProperty('--panel-button-text-color', mixHexColor(custom.mainBgColor, '#000000', 0.65));
        root.dataset.panelWindowBg = 'true';
    }
    if (isVisibleColor(custom.popupBgColor)) {
        root.style.setProperty('--panel-popup-bg-color', custom.popupBgColor);
        root.style.setProperty('--el-bg-color-overlay', custom.popupBgColor);
        root.style.setProperty('--el-dialog-bg-color', custom.popupBgColor);
        // 左侧菜单列跟随「弹出窗口背景色」，向其混白形成 DPanel 的浅色侧栏
        root.style.setProperty('--panel-menu-bg-color', mixHexColor(custom.popupBgColor, '#ffffff', 0.4));
        if (!isVisibleColor(custom.mainBgColor)) {
            // 未设置主窗口色时，顶栏与侧栏共用「弹窗色混白」的浅色层
            const popupTabsBg = mixHexColor(custom.popupBgColor, '#ffffff', 0.4);
            root.style.setProperty('--panel-tabs-bg-color', popupTabsBg);
            root.style.setProperty('--panel-button-active', popupTabsBg);
            root.style.setProperty('--panel-button-bg-color', custom.popupBgColor);
            root.style.setProperty('--panel-button-text-color', mixHexColor(custom.popupBgColor, '#000000', 0.65));
        }
        root.dataset.panelPopupBg = 'true';
    }
    if (isVisibleColor(custom.textColor)) {
        root.style.setProperty('--panel-text-color', custom.textColor);
        root.style.setProperty('--el-text-color-primary', custom.textColor);
        root.style.setProperty('--el-text-color-regular', custom.textColor);
        root.dataset.panelTextColor = 'true';
    }
    if (isVisibleColor(custom.linkColor)) {
        root.style.setProperty('--panel-link-text-color', custom.linkColor);
        root.dataset.panelLinkColor = 'true';
    }
    if (isVisibleColor(custom.borderColor)) {
        root.style.setProperty('--panel-border-color', custom.borderColor);
        root.style.setProperty('--panel-border', `1px solid ${custom.borderColor}`);
        root.style.setProperty('--el-border-color', custom.borderColor);
        root.style.setProperty('--el-border-color-light', custom.borderColor);
        root.style.setProperty('--el-border-color-lighter', custom.borderColor);
        root.style.setProperty('--el-border-color-darker', custom.borderColor);
        root.dataset.panelBorderColor = 'true';
    }
};

export const resolveAssetUrl = (local: string, remote: string): string => {
    if (local) {
        return `/api/v2/images/${local}`;
    }
    return remote || '';
};

export const applyPanelTitle = (custom?: PanelCustomThemeSettings) => {
    const title = custom?.title || GlobalStore().themeConfig?.panelName;
    if (title) {
        document.title = title;
    }
};

let panelFaviconLink: HTMLLinkElement | null = null;

const faviconMime = (name: string) => {
    const ext = name.split('?')[0].split('.').pop()?.toLowerCase();
    switch (ext) {
        case 'svg':
            return 'image/svg+xml';
        case 'png':
            return 'image/png';
        case 'jpg':
        case 'jpeg':
            return 'image/jpeg';
        default:
            return 'image/x-icon';
    }
};

export const applyPanelFavicon = (favicon?: string) => {
    if (!favicon) {
        if (panelFaviconLink?.parentNode) {
            panelFaviconLink.parentNode.removeChild(panelFaviconLink);
        }
        panelFaviconLink = null;
        return;
    }
    if (!panelFaviconLink) {
        document.querySelectorAll("link[rel='icon'], link[rel='shortcut icon']").forEach((item) => {
            if (item !== panelFaviconLink) {
                item.parentNode?.removeChild(item);
            }
        });
        panelFaviconLink = document.createElement('link');
        panelFaviconLink.rel = 'icon';
        document.head.appendChild(panelFaviconLink);
    }
    panelFaviconLink.type = faviconMime(favicon);
    panelFaviconLink.href = `/api/v2/images/${favicon}`;
};

export const applyPanelTheme = (theme: PanelThemeSettings) => {
    const root = document.documentElement;
    root.dataset.panelFontSize = theme.fontSize;
    root.dataset.panelTextLayout = theme.textLayout;
    root.dataset.panelOverlay = theme.overlayStyle;
    root.dataset.panelOpenMode = theme.openMode;

    const custom = normalizeCustomTheme(theme.custom);
    [...themeStyleProps, ...derivedProps].forEach((prop) => root.style.removeProperty(prop));
    derivedProps = [];
    themeDatasets.forEach((key) => delete root.dataset[key]);

    const derivedMode = theme.skin === 'custom';
    root.dataset.panelColorEnabled = custom.colorEnabled ? 'true' : 'false';
    root.dataset.panelStyleEnabled = custom.styleEnabled ? 'true' : 'false';
    if (derivedMode) {
        // 自定义颜色模式：先由基色派生整套令牌，再用手填颜色按语义族覆盖。
        applyDerivedPalette(root, theme.customColor, theme.customColorMode);
        applyCustomColors(root, custom);
    } else {
        applyCustomColors(root, custom);
    }

    if (custom.styleEnabled) {
        root.style.setProperty('--panel-radius', `${custom.radius}px`);
        root.dataset.panelWireframe = custom.wireframe ? 'true' : 'false';
    }

    if (custom.bgVideo || custom.bgVideoUrl || custom.bgImage || custom.bgImageUrl) {
        root.dataset.panelCustomBg = 'true';
    }
    applyPanelFavicon(custom.favicon);
};

export const applyPanelThemeSetting = (raw: string | undefined): PanelThemeSettings => {
    const theme = normalizePanelTheme(raw);
    GlobalStore().panelTheme = theme;
    applyPanelTheme(theme);
    applyPanelTitle(theme.custom);
    return theme;
};

export const applyMenuDefault = (theme: PanelThemeSettings) => {
    const store = MenuStore();
    store.isCollapse = theme.menuDefault === 'collapse';
    store.withoutAnimation = true;
};

export const getPanelTheme = (): PanelThemeSettings => {
    return normalizePanelTheme(GlobalStore().panelTheme);
};

export const getPanelPageSize = (): number => {
    return GlobalStore().panelTheme?.tablePageSize || defaultPanelTheme.tablePageSize;
};

export const useDoubleClickModalClose = (
    isOpen: () => boolean,
    onClose: () => void,
    getCloseLayer: () => PanelCloseLayer = () => getPanelTheme().closeLayer,
) => {
    let lastClick = 0;
    const handler = (event: MouseEvent) => {
        if (!isOpen()) return;
        const target = event.target as HTMLElement | null;
        if (!target) return;
        const isMask = target.classList.contains('el-overlay') || target.classList.contains('el-overlay-dialog');
        if (!isMask) return;
        if (getCloseLayer() !== 'double') return;
        const now = Date.now();
        if (now - lastClick <= 400) {
            lastClick = 0;
            onClose();
        } else {
            lastClick = now;
        }
    };
    onMounted(() => document.addEventListener('click', handler, true));
    onBeforeUnmount(() => document.removeEventListener('click', handler, true));
};
