<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue';
import { router } from '@inertiajs/vue3';

interface Benefit {
    id: number;
    merchant_id: number;
    category_id: number;
    title: string;
    description: string;
    type: string;
    regular_price: number | null;
    discount_value: number | null;
    preferred_price: number | null;
    status: string;
    is_featured: boolean;
}

defineProps<{
    benefits: Benefit[];
    benefit: Benefit | null;
}>();

const labels: Record<string, string> = {
    draft: 'Borrador',
    pending_approval: 'Pendiente de aprobación',
    rejected: 'Rechazado',
    published: 'Publicado',
    suspended: 'Suspendido',
    archived: 'Archivado',
};

function act(benefit: Benefit, action: string) {
    router.post(`/admin/benefits/${benefit.id}/${action}`, {}, { preserveScroll: true });
}

function formatGs(value: number | null): string {
    if (value === null) return '—';
    return 'Gs. ' + new Intl.NumberFormat('es-PY').format(value);
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-5xl mx-auto space-y-4">
            <h1 class="text-2xl font-bold text-green-800">Revisión de beneficios</h1>

            <div class="bg-white shadow rounded-lg overflow-hidden">
                <table class="min-w-full divide-y divide-gray-200 text-sm">
                    <thead class="bg-gray-50 text-left text-gray-600">
                        <tr>
                            <th class="px-4 py-3">Beneficio</th>
                            <th class="px-4 py-3">Precio habitual</th>
                            <th class="px-4 py-3">Descuento</th>
                            <th class="px-4 py-3">Estado</th>
                            <th class="px-4 py-3">Acciones</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        <tr v-for="item in benefits" :key="item.id">
                            <td class="px-4 py-3">
                                <p class="font-medium text-gray-900">{{ item.title }}</p>
                                <p class="text-xs text-gray-500">{{ item.description }}</p>
                            </td>
                            <td class="px-4 py-3 text-gray-600">{{ formatGs(item.regular_price) }}</td>
                            <td class="px-4 py-3 text-gray-600">{{ item.discount_value ?? '—' }}</td>
                            <td class="px-4 py-3">{{ labels[item.status] ?? item.status }}</td>
                            <td class="px-4 py-3 space-x-2">
                                <button v-if="item.status === 'pending_approval'" type="button"
                                    class="text-green-700 hover:underline" @click="act(item, 'aprobar')">
                                    Aprobar
                                </button>
                                <button v-if="item.status === 'pending_approval'" type="button"
                                    class="text-red-600 hover:underline" @click="act(item, 'rechazar')">
                                    Rechazar
                                </button>
                                <button v-if="item.status === 'published'" type="button"
                                    class="text-amber-700 hover:underline" @click="act(item, 'suspender')">
                                    Suspender
                                </button>
                                <button v-if="item.status === 'suspended'" type="button"
                                    class="text-green-700 hover:underline" @click="act(item, 'reactivar')">
                                    Reactivar
                                </button>
                            </td>
                        </tr>
                        <tr v-if="benefits.length === 0">
                            <td colspan="5" class="px-4 py-8 text-center text-gray-500">No hay beneficios.</td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </main>
</template>
