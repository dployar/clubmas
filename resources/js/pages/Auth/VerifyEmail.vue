<script setup lang="ts">
import { useForm } from '@inertiajs/vue3'

defineProps<{
    email: string
}>()

const form = useForm({})
const logout = useForm({})

function resend() {
    form.post('/email/verification-notification')
}

function signOut() {
    logout.post('/logout')
}
</script>

<template>
    <main class="min-h-screen bg-background py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-md mx-auto">
            <div class="bg-surface shadow rounded-lg p-6">
                <h1 class="text-xl font-bold text-primary">
                    Verificá tu correo
                </h1>
                <p class="mt-2 text-sm text-muted-foreground">
                    Te enviamos un enlace a <strong>{{ email }}</strong>. Abrilo
                    para activar tu cuenta.
                </p>

                <button
                    type="button"
                    :disabled="form.processing"
                    @click="resend"
                    class="mt-6 w-full bg-primary hover:bg-primary-hover disabled:opacity-50 text-primary-foreground px-4 py-2 rounded"
                >
                    Reenviar el enlace
                </button>

                <button
                    type="button"
                    :disabled="logout.processing"
                    @click="signOut"
                    class="mt-3 w-full border border-border-interactive hover:bg-surface text-foreground px-4 py-2 rounded"
                >
                    Cerrar sesión
                </button>
            </div>
        </div>
    </main>
</template>
