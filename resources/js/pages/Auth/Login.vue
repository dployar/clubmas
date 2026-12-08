<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';

const form = useForm({
    email: '',
    password: '',
    remember: false,
});

function submit() {
    form.post('/ingresar', {
        onFinish: () => form.reset('password'),
    });
}
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-md mx-auto">
            <div class="bg-white shadow rounded-lg p-6">
                <h1 class="text-xl font-bold text-green-800">Iniciar sesión</h1>
                <p class="mt-1 text-sm text-gray-600">Accedé a tu cuenta de Club Más.</p>

                <form class="mt-6 space-y-4" @submit.prevent="submit">
                    <div>
                        <label for="email" class="block text-sm font-medium text-gray-700">Correo electrónico</label>
                        <input id="email" v-model="form.email" type="email" autocomplete="username" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                        <p v-if="form.errors.email" class="mt-1 text-sm text-red-600">{{ form.errors.email }}</p>
                    </div>

                    <div>
                        <label for="password" class="block text-sm font-medium text-gray-700">Contraseña</label>
                        <input id="password" v-model="form.password" type="password" autocomplete="current-password" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                        <p v-if="form.errors.password" class="mt-1 text-sm text-red-600">{{ form.errors.password }}</p>
                    </div>

                    <label class="flex items-center gap-2 text-sm text-gray-700">
                        <input v-model="form.remember" type="checkbox" class="rounded border-gray-300 text-green-700 focus:ring-green-700" />
                        Recordarme
                    </label>

                    <button type="submit" :disabled="form.processing"
                        class="w-full bg-green-800 hover:bg-green-700 disabled:opacity-50 text-white px-4 py-2 rounded">
                        Entrar
                    </button>
                </form>

                <div class="mt-4 flex justify-between text-sm">
                    <Link href="/recuperar-contrasena" class="text-green-800 hover:underline">Olvidé mi contraseña</Link>
                    <Link href="/" class="text-gray-600 hover:underline">Volver al inicio</Link>
                </div>
            </div>
        </div>
    </main>
</template>
