<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-md mx-auto">
            <div class="bg-white shadow rounded-lg p-6">
                <h1 class="text-xl font-bold text-green-800">Club Más</h1>
                <p class="mt-2 text-gray-600">
                    Bienvenido a Club Más — beneficios corporativos y fidelización.
                </p>
                <nav class="mt-6 space-y-2">
                    <Link :href="route('login')" class="block w-full text-center bg-green-800 hover:bg-green-700 text-white px-4 py-2 rounded">
                        Iniciar sesión
                    </Link>
                </nav>
            </div>
        </div>
    </main>
</template>
