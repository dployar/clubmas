<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';

const form = useForm({
    email: '',
});

function submit() {
    form.post('/recuperar-contrasena');
}
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-md mx-auto">
            <div class="bg-white shadow rounded-lg p-6">
                <h1 class="text-xl font-bold text-green-800">Recuperar contraseña</h1>
                <p class="mt-1 text-sm text-gray-600">
                    Escribí tu correo y te enviaremos un enlace para definir una nueva contraseña.
                </p>

                <form class="mt-6 space-y-4" @submit.prevent="submit">
                    <div>
                        <label for="email" class="block text-sm font-medium text-gray-700">Correo electrónico</label>
                        <input id="email" v-model="form.email" type="email" autocomplete="username" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                        <p v-if="form.errors.email" class="mt-1 text-sm text-red-600">{{ form.errors.email }}</p>
                    </div>

                    <button type="submit" :disabled="form.processing"
                        class="w-full bg-green-800 hover:bg-green-700 disabled:opacity-50 text-white px-4 py-2 rounded">
                        Enviar enlace
                    </button>
                </form>

                <Link href="/ingresar" class="mt-4 inline-block text-sm text-green-800 hover:underline">
                    Volver al acceso
                </Link>
            </div>
        </div>
    </main>
</template>
