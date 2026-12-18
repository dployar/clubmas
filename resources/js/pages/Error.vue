<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import { computed } from 'vue'

interface Props {
    status?: number
    message?: string
}
const props = defineProps<Props>()

const titles: Record<number, string> = {
    403: 'Acceso restringido',
    404: 'Página no encontrada',
    419: 'Sesión expirada',
    429: 'Demasiados intentos',
    500: 'Error interno',
}

const messages: Record<number, string> = {
    403: 'No tenés permiso para acceder a esta sección.',
    404: 'La página que buscás no existe o fue movida.',
    419: 'Tu sesión expiró. Volvé a iniciar sesión para continuar.',
    429: 'Esperá unos minutos antes de volver a intentarlo.',
    500: 'Ocurrió un error inesperado. Intentalo nuevamente en unos minutos.',
}

const status = computed(() => props.status ?? 500)
const title = computed(
    () => titles[status.value] ?? 'No pudimos completar la solicitud',
)
const message = computed(
    () =>
        messages[status.value] ??
        'Ocurrió un error inesperado. Intentalo nuevamente.',
)
</script>

<template>
    <main class="min-h-screen bg-background px-4 py-10 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-md">
            <UCard class="border border-border text-center">
                <p class="text-sm font-semibold text-primary">
                    Código {{ status }}
                </p>
                <h1 class="mt-1 text-xl font-bold text-foreground">
                    {{ title }}
                </h1>
                <p class="mt-2 text-sm text-muted-foreground">
                    {{ message }}
                </p>
                <div class="mt-5 flex justify-center">
                    <Link
                        href="/"
                        class="inline-flex items-center rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary-hover"
                        >Volver al inicio</Link
                    >
                </div>
            </UCard>
        </div>
    </main>
</template>
