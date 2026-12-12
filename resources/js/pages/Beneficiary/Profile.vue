<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import type { ProfileProps } from '../../types/profile';
import BeneficiaryLayout from '../../layouts/Beneficiary.vue';
import AvatarField from '../../components/AvatarField.vue';

const props = defineProps<ProfileProps>();

const profile = useForm({
    name: props.user.name,
    email: props.user.email,
});


const password = useForm({
    current_password: '',
    password: '',
    password_confirmation: '',
});

function saveProfile() {
    profile.put('/app/profile', {
        preserveScroll: true,
    });
}

function savePassword() {
    password.put('/app/profile/password', {
        preserveScroll: true,
        onFinish: () => password.reset(),
    });
}

function closeSession(id: string) {
    router.post(`/app/sessions/${id}/logout`, {}, { preserveScroll: true });
}

function signOut() {
    router.post('/logout');
}

function formatDate(value: string): string {
    return new Date(value).toLocaleString('es-PY', { timeZone: 'America/Asuncion' });
}

defineOptions({ layout: BeneficiaryLayout });
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-3xl mx-auto space-y-6">
            <div class="flex items-center justify-between">
                <h1 class="text-2xl font-bold text-green-800">Mi perfil</h1>
                <button type="button" class="text-sm text-gray-600 hover:underline" @click="signOut">Cerrar sesión</button>
            </div>

            <AvatarField :avatar="props.avatar" upload-url="/app/profile/avatar" label="Foto de perfil" />

            <section class="bg-white shadow rounded-lg p-6">
                <h2 class="text-lg font-semibold text-gray-900">Datos personales</h2>

                <form class="mt-4 space-y-4" @submit.prevent="saveProfile">
                    <div>
                        <label for="name" class="block text-sm font-medium text-gray-700">Nombre</label>
                        <input id="name" v-model="profile.name" type="text" autocomplete="name" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                        <p v-if="profile.errors.name" class="mt-1 text-sm text-red-600">{{ profile.errors.name }}</p>
                    </div>

                    <div>
                        <label for="email" class="block text-sm font-medium text-gray-700">Correo electrónico</label>
                        <input id="email" v-model="profile.email" type="email" autocomplete="username" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                        <p v-if="profile.errors.email" class="mt-1 text-sm text-red-600">{{ profile.errors.email }}</p>
                    </div>

                    <button type="submit" :disabled="profile.processing"
                        class="bg-green-800 hover:bg-green-700 disabled:opacity-50 text-white px-4 py-2 rounded">
                        Guardar datos
                    </button>
                </form>
            </section>

            <section class="bg-white shadow rounded-lg p-6">
                <h2 class="text-lg font-semibold text-gray-900">Contraseña</h2>

                <form class="mt-4 space-y-4" @submit.prevent="savePassword">
                    <div>
                        <label for="current_password" class="block text-sm font-medium text-gray-700">Contraseña actual</label>
                        <input id="current_password" v-model="password.current_password" type="password"
                            autocomplete="current-password" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                        <p v-if="password.errors.current_password" class="mt-1 text-sm text-red-600">
                            {{ password.errors.current_password }}
                        </p>
                    </div>

                    <div>
                        <label for="password" class="block text-sm font-medium text-gray-700">Contraseña nueva</label>
                        <input id="password" v-model="password.password" type="password" autocomplete="new-password" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                        <p v-if="password.errors.password" class="mt-1 text-sm text-red-600">{{ password.errors.password }}</p>
                    </div>

                    <div>
                        <label for="password_confirmation" class="block text-sm font-medium text-gray-700">
                            Confirmá la contraseña
                        </label>
                        <input id="password_confirmation" v-model="password.password_confirmation" type="password"
                            autocomplete="new-password" required
                            class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                    </div>

                    <button type="submit" :disabled="password.processing"
                        class="bg-green-800 hover:bg-green-700 disabled:opacity-50 text-white px-4 py-2 rounded">
                        Cambiar contraseña
                    </button>
                </form>
            </section>

            <section class="bg-white shadow rounded-lg p-6">
                <h2 class="text-lg font-semibold text-gray-900">Sesiones activas</h2>
                <p class="mt-1 text-sm text-gray-600">Si ves un dispositivo que no reconocés, cerrá esa sesión.</p>

                <ul class="mt-4 divide-y divide-gray-200">
                    <li v-for="session in sessions" :key="session.id" class="flex items-center justify-between py-3">
                        <div>
                            <p class="text-sm font-medium text-gray-900">
                                {{ session.user_agent || 'Dispositivo desconocido' }}
                                <span v-if="session.current" class="ml-2 text-xs text-green-700">(esta sesión)</span>
                            </p>
                            <p class="text-xs text-gray-500">
                                {{ session.ip_address || 'IP desconocida' }} · {{ formatDate(session.last_activity) }}
                            </p>
                        </div>
                        <button v-if="!session.current" type="button" class="text-sm text-red-600 hover:underline"
                            @click="closeSession(session.id)">
                            Cerrar
                        </button>
                    </li>
                </ul>
            </section>
        </div>
    </main>
</template>
