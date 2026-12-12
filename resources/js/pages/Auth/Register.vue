<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';

const props = defineProps<{
    token: string;
    email: string;
}>();

const form = useForm({
    token: props.token,
    name: '',
    email: props.email,
    password: '',
    password_confirmation: '',
});

function submit() {
    form.post('/register', {
        onFinish: () => form.reset('password', 'password_confirmation'),
    });
}
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-md mx-auto">
            <div class="bg-white shadow rounded-lg p-6">
                <div v-if="!token">
                    <h1 class="text-xl font-bold text-green-800">Registro por invitación</h1>
                    <p class="mt-1 text-sm text-gray-600">
                        El registro en Club Más es solo por invitación. Revisá el enlace de tu correo de invitación o
                        iniciá sesión si ya tenés cuenta.
                    </p>
                    <Link href="/login" class="mt-6 inline-block rounded bg-green-800 px-4 py-2 text-white hover:bg-green-700">
                        Ir a iniciar sesión
                    </Link>
                </div>

                <template v-else>
                <h1 class="text-xl font-bold text-green-800">Crear cuenta</h1>
                <p class="mt-1 text-sm text-gray-600">Fuiste invitado a Club Más. Completá tus datos para empezar.</p>

                <form class="mt-6 space-y-4" @submit.prevent="submit">
                    <input v-model="form.token" type="hidden" />

                    <div>
                        <label for="name" class="block text-sm font-medium text-gray-700">Nombre</label>
                        <input id="name" v-model="form.name" type="text" autocomplete="name" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                        <p v-if="form.errors.name" class="mt-1 text-sm text-red-600">{{ form.errors.name }}</p>
                    </div>

                    <div>
                        <label for="email" class="block text-sm font-medium text-gray-700">Correo electrónico</label>
                        <input id="email" v-model="form.email" type="email" autocomplete="username" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                        <p v-if="form.errors.email" class="mt-1 text-sm text-red-600">{{ form.errors.email }}</p>
                        <p v-if="form.errors.token" class="mt-1 text-sm text-red-600">{{ form.errors.token }}</p>
                    </div>

                    <div>
                        <label for="password" class="block text-sm font-medium text-gray-700">Contraseña</label>
                        <input id="password" v-model="form.password" type="password" autocomplete="new-password" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                        <p v-if="form.errors.password" class="mt-1 text-sm text-red-600">{{ form.errors.password }}</p>
                    </div>

                    <div>
                        <label for="password_confirmation" class="block text-sm font-medium text-gray-700">
                            Confirmá la contraseña
                        </label>
                        <input id="password_confirmation" v-model="form.password_confirmation" type="password"
                            autocomplete="new-password" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                    </div>

                    <button type="submit" :disabled="form.processing"
                        class="w-full bg-green-800 hover:bg-green-700 disabled:opacity-50 text-white px-4 py-2 rounded">
                        Crear cuenta
                    </button>
                </form>

                <Link href="/login" class="mt-4 inline-block text-sm text-green-800 hover:underline">
                    Ya tengo cuenta
                </Link>
                </template>
            </div>
        </div>
    </main>
</template>
