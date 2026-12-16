<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3'

const props = defineProps<{
    token: string
    email: string
}>()

const form = useForm({
    token: props.token,
    email: props.email,
    password: '',
    password_confirmation: '',
})

function submit() {
    form.post('/reset-password', {
        onFinish: () => form.reset('password', 'password_confirmation'),
    })
}
</script>

<template>
    <main class="min-h-screen bg-background py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-md mx-auto">
            <div class="bg-surface shadow rounded-lg p-6">
                <h1 class="text-xl font-bold text-primary">Nueva contraseña</h1>

                <form class="mt-6 space-y-4" @submit.prevent="submit">
                    <input v-model="form.token" type="hidden" />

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
                            autocomplete="username"
                            readonly
                            class="mt-1 block w-full rounded border-border-interactive bg-background"
                        />
                        <p
                            v-if="form.errors.email"
                            class="mt-1 text-sm text-danger"
                        >
                            {{ form.errors.email }}
                        </p>
                    </div>

                    <div>
                        <label
                            for="password"
                            class="block text-sm font-medium text-foreground"
                            >Contraseña nueva</label
                        >
                        <input
                            id="password"
                            v-model="form.password"
                            type="password"
                            autocomplete="new-password"
                            required
                            class="mt-1 block w-full rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                        />
                        <p
                            v-if="form.errors.password"
                            class="mt-1 text-sm text-danger"
                        >
                            {{ form.errors.password }}
                        </p>
                    </div>

                    <div>
                        <label
                            for="password_confirmation"
                            class="block text-sm font-medium text-foreground"
                        >
                            Confirmá la contraseña
                        </label>
                        <input
                            id="password_confirmation"
                            v-model="form.password_confirmation"
                            type="password"
                            autocomplete="new-password"
                            required
                            class="mt-1 block w-full rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                        />
                    </div>

                    <button
                        type="submit"
                        :disabled="form.processing"
                        class="w-full bg-primary hover:bg-primary-hover disabled:opacity-50 text-primary-foreground px-4 py-2 rounded"
                    >
                        Guardar contraseña
                    </button>
                </form>

                <Link
                    href="/login"
                    class="mt-4 inline-block text-sm text-primary hover:underline"
                >
                    Volver al acceso
                </Link>
            </div>
        </div>
    </main>
</template>
