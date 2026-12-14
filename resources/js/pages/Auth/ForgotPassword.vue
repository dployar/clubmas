<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';

const form = useForm({
    email: '',
});

function submit() {
    form.post('/forgot-password');
}
</script>

<template>
    <main class="min-h-screen bg-bg py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-md mx-auto">
            <div class="bg-surface shadow rounded-lg p-6">
                <h1 class="text-xl font-bold text-brand-light">Recuperar contraseña</h1>
                <p class="mt-1 text-sm text-muted">
                    Escribí tu correo y te enviaremos un enlace para definir una nueva contraseña.
                </p>

                <form class="mt-6 space-y-4" @submit.prevent="submit">
                    <div>
                        <label for="email" class="block text-sm font-medium text-text">Correo electrónico</label>
                        <input id="email" v-model="form.email" type="email" autocomplete="username" required
                            class="mt-1 block w-full rounded border-border-strong focus:border-brand-light focus:ring-brand-light" />
                        <p v-if="form.errors.email" class="mt-1 text-sm text-danger">{{ form.errors.email }}</p>
                    </div>

                    <button type="submit" :disabled="form.processing"
                        class="w-full bg-brand hover:bg-brand-hover disabled:opacity-50 text-on-brand px-4 py-2 rounded">
                        Enviar enlace
                    </button>
                </form>

                <Link href="/login" class="mt-4 inline-block text-sm text-brand-light hover:underline">
                    Volver al acceso
                </Link>
            </div>
        </div>
    </main>
</template>
