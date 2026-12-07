import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import { createApp, h } from 'vue';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#1a7a3d',
    },
    resolve: (name) => {
        const pages = import.meta.glob('../js/pages/**/*.vue', { eager: true });
        return pages[`../js/pages/${name}.vue`];
    },
    setup({ el, App, props, plugin }) {
        createApp({ render: () => h(App, props) })
            .use(plugin)
            .mount(el);
    },
});
