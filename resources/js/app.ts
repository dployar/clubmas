import '../css/app.css'
import UApp from '@nuxt/ui/components/App.vue'
import ui from '@nuxt/ui/vue-plugin'
import { createInertiaApp } from '@inertiajs/vue3'
import { createApp, h, type DefineComponent } from 'vue'
import FlashHost from './components/FlashHost.vue'

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#7047C7',
    },
    resolve: (name) => {
        const pages = import.meta.glob<{ default: DefineComponent }>(
            './pages/**/*.vue',
        )
        const page = pages[`./pages/${name}.vue`]
        if (!page) {
            throw new Error(`La página Inertia "${name}" no existe.`)
        }
        return page().then((module) => module.default)
    },
    setup({ el, App, props, plugin }) {
        createApp({
            render: () =>
                h(UApp, null, {
                    default: () =>
                        h(FlashHost, null, { default: () => h(App, props) }),
                }),
        })
            .use(plugin)
            .use(ui)
            .mount(el)
    },
})
