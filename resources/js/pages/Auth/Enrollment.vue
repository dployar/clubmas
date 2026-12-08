<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

const props = defineProps<{
    token: string;
    organizationName: string;
    submitted: boolean;
}>();

const form = useForm({
    name: '',
    email: '',
});

function submit() {
    form.post(`/afiliar/${props.token}`);
}
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-md space-y-4">
            <h1 class="text-2xl font-bold text-green-800">Solicitar acceso</h1>
            <p class="text-sm text-gray-600">
                Completá tus datos para pedir acceso a {{ organizationName }}. Un administrador revisará tu solicitud.
            </p>

            <div v-if="submitted" class="rounded bg-green-50 px-4 py-3 text-sm text-green-800">
                Tu solicitud quedó pendiente de aprobación. Te avisaremos por correo cuando sea revisada.
            </div>

            <form v-else class="space-y-4 rounded-lg bg-white p-6 shadow" @submit.prevent="submit">
                <div>
                    <label for="name" class="block text-sm font-medium text-gray-700">Nombre y apellido</label>
                    <input id="name" v-model="form.name" type="text" required autocomplete="name"
                        class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                    <p v-if="form.errors.name" class="mt-1 text-sm text-red-600">{{ form.errors.name }}</p>
                </div>

                <div>
                    <label for="email" class="block text-sm font-medium text-gray-700">Correo electrónico</label>
                    <input id="email" v-model="form.email" type="email" required autocomplete="email"
                        class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                    <p v-if="form.errors.email" class="mt-1 text-sm text-red-600">{{ form.errors.email }}</p>
                </div>

                <button type="submit" :disabled="form.processing"
                    class="w-full rounded bg-green-800 px-4 py-2 text-white hover:bg-green-700 disabled:opacity-50">
                    Enviar solicitud
                </button>
            </form>
        </div>
    </main>
</template>
