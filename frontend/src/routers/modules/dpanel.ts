// 路线 A：在 1Panel 侧边栏新增「DPanel 容器」入口
// 落位：frontend/src/routers/modules/dpanel.ts
// 说明：1Panel 的 router.ts 会自动 glob 聚合 ./modules/*.ts 的 default 导出，
//       新增文件即自动挂载，无需改动现有路由文件。
import { Layout } from '@/routers/constant';

const dpanelRouter = {
    // sort 决定菜单顺序；6 是原「容器」的位置，这里取 7 紧随其后
    sort: 7,
    path: '/dpanel',
    name: 'DPanel-Menu',
    component: Layout,
    redirect: '/dpanel/index',
    meta: {
        icon: 'p-docker1',
        title: 'menu.dpanel',
        // 复用容器权限，避免额外的权限点配置
        permission: 'container_view',
    },
    children: [
        {
            path: 'index',
            name: 'DPanelIndex',
            component: () => import('@/views/dpanel/index.vue'),
            meta: {
                activeMenu: '/dpanel',
                parent: 'menu.dpanel',
                title: 'menu.dpanel',
                permission: 'container_view',
            },
        },
    ],
};

export default dpanelRouter;
