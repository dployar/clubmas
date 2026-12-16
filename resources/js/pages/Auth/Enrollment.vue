<script setup lang="ts">
import { useForm } from '@inertiajs/vue3'

const props = defineProps<{
    token: string
    organizationName: string
    submitted: boolean
}>()

const form = useForm({
    name: '',
    email: '',
})

function submit() {
    form.post(`/enroll/${props.token}`)
}
</script>

<template>
    <main class="min-h-screen bg-background py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-md space-y-4">
            <h1 class="text-2xl font-bold text-primary">Solicitar acceso</h1>
            <p class="text-sm text-muted-foreground">
                Completá tus datos para pedir acceso a {{ organizationName }}.
                Un administrador revisará tu solicitud.
            </p>

            <div
                v-if="submitted"
                class="rounded bg-primary/10 px-4 py-3 text-sm text-primary"
            >
                Tu solicitud quedó pendiente de aprobación. Te avisaremos por
                correo cuando sea revisada.
            </div>

            <form
                v-else
                class="space-y-4 rounded-lg bg-surface p-6 shadow"
                @submit.prevent="submit"
            >
                <div>
                    <label
                        for="name"
                        class="block text-sm font-medium text-foreground"
                        >Nombre y apellido</label
                    >
                    <input
                        id="name"
                        v-model="form.name"
                        type="text"
                        required
                        autocomplete="name"
                        class="mt-1 block w-full rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                    />
                    <p v-if="form.errors.name" class="mt-1 text-sm text-danger">
                        {{ form.errors.name }}
                    </p>
                </div>

                <div>
                    <label
                        for="email"
                        class="block text-sm font-medium text-foreground"
                        >Correo electrónico</label
                    >
                    <input
                        id="email"
                        v-model="form.email"
                        type="email"
                        required
                        autocomplete="email"
                        class="mt-1 block w-full rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                    />
                    <p
                        v-if="form.errors.email"
                        class="mt-1 text-sm text-danger"
                    >
                        {{ form.errors.email }}
                    </p>
                </div>

                <button
                    type="submit"
                    :disabled="form.processing"
                    class="w-full rounded bg-primary px-4 py-2 text-primary-foreground hover:bg-primary-hover disabled:opacity-50"
                >
                    Enviar solicitud
                </button>
            </form>
        </div>
    </main>
</template>
