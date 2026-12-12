<script setup lang="ts">
import { Link } from '@inertiajs/vue3';

interface Merchant {
    id: number;
    name: string;
    slug: string;
    status: string;
    contact_email: string | null;
}

defineProps<{
    merchants: Merchant[];
}>();
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-5xl mx-auto space-y-4">
            <div class="flex items-center justify-between">
                <h1 class="text-2xl font-bold text-green-800">Comercios</h1>
                <Link href="/admin/merchants/create" class="bg-green-800 hover:bg-green-700 text-white px-4 py-2 rounded">
                    Nuevo comercio
                </Link>
            </div>

            <div class="bg-white shadow rounded-lg overflow-hidden">
                <table class="min-w-full divide-y divide-gray-200 text-sm">
                    <thead class="bg-gray-50 text-left text-gray-600">
                        <tr>
                            <th class="px-4 py-3">Nombre</th>
                            <th class="px-4 py-3">Slug</th>
                            <th class="px-4 py-3">Estado</th>
                            <th class="px-4 py-3">Contacto</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        <tr v-for="merchant in merchants" :key="merchant.id">
                            <td class="px-4 py-3">
                                <Link :href="`/admin/merchants/${merchant.id}`" class="text-green-800 hover:underline">
                                    {{ merchant.name }}
                                </Link>
                            </td>
                            <td class="px-4 py-3 text-gray-600">{{ merchant.slug }}</td>
                            <td class="px-4 py-3">
                                <span :class="merchant.status === 'active' ? 'text-green-700' : 'text-gray-500'">
                                    {{ merchant.status === 'active' ? 'Activo' : 'Inactivo' }}
                                </span>
                            </td>
                            <td class="px-4 py-3 text-gray-600">{{ merchant.contact_email || '—' }}</td>
                        </tr>
                        <tr v-if="merchants.length === 0">
                            <td colspan="4" class="px-4 py-8 text-center text-gray-500">No hay comercios cargados.</td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </main>
</template>
