// 路线 B（阶段1 原型）：用 1Panel 自己的 Vue3 + Element Plus 重写容器列表的「信息密度」
// 落位：frontend/src/routers/modules/container-pro.ts
//
// 这个菜单默认 hidden:false 方便你对比；确认好用后，
// 可以把原 container.ts 的容器列表页替换掉，或直接删掉本文件。
import { Layout } from '@/routers/constant';

const containerProRouter = {
    sort: 8,
    path: '/container-pro',
    name: 'ContainerPro-Menu',
    component: Layout,
    redirect: '/container-pro/list',
    meta: {
        icon: 'p-docker1',
        title: 'menu.containerPro',
        permission: 'container_view',
    },
    children: [
        {
            path: 'list',
            name: 'ContainerProList',
            component: () => import('@/views/container-pro/index.vue'),
            meta: {
                activeMenu: '/container-pro',
                parent: 'menu.containerPro',
                title: 'menu.containerPro',
                permission: 'container_view',
            },
        },
    ],
};

export default containerProRouter;
