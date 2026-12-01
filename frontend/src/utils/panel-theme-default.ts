export type PanelSkin = 'light' | 'dark' | 'auto' | 'custom';
export type PanelColorMode = 'dark' | 'light' | 'solid';

/**
 * 单色基底下按相对亮度判断深底/浅底（偏保守取 0.6，
 * 让蓝、红、粉等饱和色优先走浅色文本）。
 */
export const isSolidDarkBase = (value: string): boolean => {
    const match = /^#([0-9a-fA-F]{6})$/.exec(value);
    if (!match) {
        return true;
    }
    const hex = match[1];
    const r = parseInt(hex.slice(0, 2), 16);
    const g = parseInt(hex.slice(2, 4), 16);
    const b = parseInt(hex.slice(4, 6), 16);
    return (0.299 * r + 0.587 * g + 0.114 * b) / 255 < 0.6;
};
export type PanelTextLayout = 'default' | 'compact';
export type PanelMenuDefault = 'expand' | 'collapse';
export type PanelFontSize = 'small' | 'standard' | 'large' | 'xlarge';
export type PanelTablePageSize = 10 | 20 | 50 | 100;
export type PanelOverlayStyle = 'default' | 'frosted' | 'transparent';
export type PanelCloseLayer = 'single' | 'double' | 'none';
export type PanelOpenMode = 'drawer' | 'dialog';
export type PanelDrawerPosition = 'right' | 'left' | 'top' | 'bottom';

export interface PanelFooterLink {
    label: string;
    url: string;
}

export interface PanelCustomThemeSettings {
    colorEnabled: boolean;
    styleEnabled: boolean;
    brandColor: string;
    mainBgColor: string;
    popupBgColor: string;
    textColor: string;
    linkColor: string;
    borderColor: string;
    wireframe: boolean;
    radius: number;
    title: string;
    logo: string;
    logoCollapsed: string;
    favicon: string;
    description: string;
    bgImage: string;
    bgVideo: string;
    bgImageUrl: string;
    bgVideoUrl: string;
    footerLinks: PanelFooterLink[];
    copyright: string;
    loginLogo: string;
    loginBgImage: string;
    loginBgVideo: string;
    loginBgImageUrl: string;
    loginBgVideoUrl: string;
}

export interface PanelThemeSettings {
    skin: PanelSkin;
    customColor: string;
    customColorMode: PanelColorMode;
    textLayout: PanelTextLayout;
    menuDefault: PanelMenuDefault;
    fontSize: PanelFontSize;
    tablePageSize: PanelTablePageSize;
    overlayStyle: PanelOverlayStyle;
    closeLayer: PanelCloseLayer;
    escClose: boolean;
    openMode: PanelOpenMode;
    drawerPosition: PanelDrawerPosition;
    custom: PanelCustomThemeSettings;
}

export const NO_CUSTOM_COLOR = '#00000000';

export const defaultPanelCustomTheme: PanelCustomThemeSettings = {
    colorEnabled: false,
    styleEnabled: false,
    brandColor: NO_CUSTOM_COLOR,
    mainBgColor: NO_CUSTOM_COLOR,
    popupBgColor: NO_CUSTOM_COLOR,
    textColor: NO_CUSTOM_COLOR,
    linkColor: NO_CUSTOM_COLOR,
    borderColor: NO_CUSTOM_COLOR,
    wireframe: false,
    radius: 6,
    title: '',
    logo: '',
    logoCollapsed: '',
    favicon: '',
    description: '',
    bgImage: '',
    bgVideo: '',
    bgImageUrl: '',
    bgVideoUrl: '',
    footerLinks: [],
    copyright: '',
    loginLogo: '',
    loginBgImage: '',
    loginBgVideo: '',
    loginBgImageUrl: '',
    loginBgVideoUrl: '',
};

export const defaultPanelTheme: PanelThemeSettings = {
    skin: 'auto',
    customColor: '#3d8eff',
    customColorMode: 'dark',
    textLayout: 'default',
    menuDefault: 'expand',
    fontSize: 'standard',
    tablePageSize: 20,
    overlayStyle: 'default',
    closeLayer: 'single',
    escClose: true,
    openMode: 'drawer',
    drawerPosition: 'right',
    custom: { ...defaultPanelCustomTheme },
};
