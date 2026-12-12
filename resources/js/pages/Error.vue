<script setup lang="ts">
import { Link } from '@inertiajs/vue3';

interface Props {
    status?: number;
    message?: string;
}
const props = defineProps<Props>();
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-md mx-auto">
            <div class="bg-white shadow rounded-lg p-6">
                <h1 class="text-xl font-bold text-red-800">
                    {{ props.status ? 'Error ' + props.status : 'Error' }}
                </h1>
                <p class="mt-2 text-gray-600">{{ props.message || 'Ocurrió un error inesperado.' }}</p>
                <Link class="mt-4 inline-block text-green-800 hover:underline" href="/">Volver al inicio</Link>
            </div>
        </div>
    </main>
</template>
