import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import { createApp, h, type DefineComponent } from 'vue';
import FlashHost from './components/FlashHost.vue';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#1a7a3d',
    },
    resolve: (name) => {
        const pages = import.meta.glob<{ default: DefineComponent }>('../js/pages/**/*.vue', { eager: true });
        const page = pages[`../js/pages/${name}.vue`];
        if (!page) {
            throw new Error(`La página Inertia "${name}" no existe.`);
        }
        return page;
    },
    setup({ el, App, props, plugin }) {
        createApp({ render: () => h(FlashHost, null, { default: () => h(App, props) }) })
            .use(plugin)
            .mount(el);
    },
});
