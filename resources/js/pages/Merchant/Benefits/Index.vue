<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue';
import { Link, router } from '@inertiajs/vue3';
import type { Merchant } from '../../types/catalog';

interface Benefit {
    id: number;
    title: string;
    type: string;
    status: string;
    starts_at: string;
    ends_at: string;
    category?: { name: string } | null;
}

defineProps<{
    merchant: Merchant;
    benefits: Benefit[];
    filter: string;
}>();

const statusLabels: Record<string, string> = {
    draft: 'Borrador',
    pending_approval: 'En revisión',
    rejected: 'Rechazado',
    published: 'Publicado',
    suspended: 'Suspendido',
    archived: 'Archivado',
};

function suspend(id: number) {
    router.post(`/merchant/benefits/${id}/suspend`);
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-5xl space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 class="text-2xl font-bold text-green-800">Mis beneficios</h1>
                    <p class="text-sm text-gray-600">{{ merchant.name }}</p>
                </div>
                <div class="flex gap-2 text-sm">
                    <Link href="/merchant" class="rounded bg-white px-3 py-2 shadow hover:bg-green-50">Inicio</Link>
                    <Link href="/merchant/benefits/create" class="rounded bg-green-800 px-3 py-2 text-white hover:bg-green-700">Nuevo beneficio</Link>
                </div>
            </div>

            <form method="get" action="/merchant/benefits" class="flex gap-2 rounded-lg bg-white p-4 shadow">
                <select name="status" class="rounded border-gray-300 text-sm" :value="filter">
                    <option value="">Todos los estados</option>
                    <option value="pending_approval">En revisión</option>
                    <option value="published">Publicados</option>
                    <option value="suspended">Suspendidos</option>
                    <option value="rejected">Rechazados</option>
                </select>
                <button type="submit" class="rounded bg-green-800 px-4 py-2 text-sm text-white">Filtrar</button>
            </form>

            <div class="overflow-hidden rounded-lg bg-white shadow">
                <table class="min-w-full divide-y divide-gray-200 text-sm">
                    <thead class="bg-gray-50 text-left text-gray-600">
                        <tr><th class="px-4 py-3">Beneficio</th><th class="px-4 py-3">Estado</th><th class="px-4 py-3">Vigencia</th><th class="px-4 py-3 text-right">Acciones</th></tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        <tr v-for="benefit in benefits" :key="benefit.id">
                            <td class="px-4 py-3">
                                <p class="font-medium text-gray-900">{{ benefit.title }}</p>
                                <p class="text-gray-500">{{ benefit.category?.name }}</p>
                            </td>
                            <td class="px-4 py-3">{{ statusLabels[benefit.status] || benefit.status }}</td>
                            <td class="px-4 py-3 text-gray-600">{{ benefit.starts_at.slice(0, 10) }} al {{ benefit.ends_at.slice(0, 10) }}</td>
                            <td class="px-4 py-3 text-right">
                                <Link :href="`/merchant/benefits/${benefit.id}/edit`" class="mr-3 text-green-800 hover:underline">Editar</Link>
                                <button v-if="benefit.status === 'published'" type="button" class="text-amber-700 hover:underline" @click="suspend(benefit.id)">Suspender</button>
                            </td>
                        </tr>
                        <tr v-if="benefits.length === 0"><td colspan="4" class="px-4 py-8 text-center text-gray-500">No hay beneficios.</td></tr>
                    </tbody>
                </table>
            </div>
        </div>
    </main>
</template>
