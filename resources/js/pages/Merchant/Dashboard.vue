<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import type { Merchant } from '../../types/catalog';

defineProps<{ merchant: Merchant }>();
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-4xl space-y-4">
            <header>
                <h1 class="text-2xl font-bold text-green-800">{{ merchant.name }}</h1>
                <p class="text-sm text-gray-600">Portal de comercio</p>
            </header>

            <Link href="/comercio/cupones" class="block rounded-lg bg-white p-6 shadow hover:shadow-md">
                <h2 class="text-lg font-semibold text-gray-900">Validar cupones</h2>
                <p class="mt-1 text-sm text-gray-600">Escaneá el QR o ingresá el código alfanumérico para consultar y confirmar un canje.</p>
            </Link>
        </div>
    </main>
</template>
