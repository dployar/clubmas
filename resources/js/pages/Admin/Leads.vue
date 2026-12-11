<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { ref } from 'vue';

interface Lead {
    id: number;
    kind: string;
    trade_name: string;
    legal_name: string;
    tax_id: string;
    contact_name: string;
    email: string;
    phone: string;
    approximate_beneficiaries: number | null;
    program_kind: string | null;
    message: string | null;
    status: string;
    rejection_reason: string | null;
    created_at: string;
}

defineProps<{ leads: Lead[] }>();

const rejecting = ref<number | null>(null);
const reason = ref('');

const statusLabels: Record<string, string> = { new: 'Nueva', approved: 'Aprobada', rejected: 'Rechazada' };

function approve(id: number) {
    router.post(`/admin/solicitudes/${id}/aprobar`);
}

function reject(id: number) {
    router.post(`/admin/solicitudes/${id}/rechazar`, { reason: reason.value }, {
        onSuccess: () => {
            rejecting.value = null;
            reason.value = '';
        },
    });
}
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-6xl space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <h1 class="text-2xl font-bold text-green-800">Solicitudes comerciales</h1>
                <a href="/admin/contenido" class="text-sm text-green-800 hover:underline">Contenido público</a>
            </div>

            <div class="overflow-hidden rounded-lg bg-white shadow">
                <table class="min-w-full divide-y divide-gray-200 text-sm">
                    <thead class="bg-gray-50 text-left text-gray-600">
                        <tr>
                            <th class="px-4 py-3">Solicitud</th>
                            <th class="px-4 py-3">Contacto</th>
                            <th class="px-4 py-3">Estado</th>
                            <th class="px-4 py-3 text-right">Acciones</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        <tr v-for="lead in leads" :key="lead.id">
                            <td class="px-4 py-3">
                                <p class="font-medium text-gray-900">{{ lead.trade_name }}</p>
                                <p class="text-gray-500">{{ lead.legal_name }} · RUC {{ lead.tax_id }}</p>
                                <p class="text-xs text-gray-500">{{ lead.kind === 'merchant' ? 'Comercio' : 'Empresa' }}</p>
                            </td>
                            <td class="px-4 py-3">
                                <p>{{ lead.contact_name }}</p>
                                <p class="text-gray-500">{{ lead.email }}</p>
                                <p class="text-gray-500">{{ lead.phone }}</p>
                            </td>
                            <td class="px-4 py-3">
                                {{ statusLabels[lead.status] || lead.status }}
                                <p v-if="lead.rejection_reason" class="text-xs text-red-600">{{ lead.rejection_reason }}</p>
                            </td>
                            <td class="px-4 py-3 text-right">
                                <template v-if="lead.status === 'new'">
                                    <button type="button" class="mr-2 rounded bg-green-800 px-3 py-1 text-white hover:bg-green-700" @click="approve(lead.id)">
                                        Aprobar
                                    </button>
                                    <button type="button" class="rounded bg-red-700 px-3 py-1 text-white hover:bg-red-600" @click="rejecting = lead.id">
                                        Rechazar
                                    </button>
                                    <div v-if="rejecting === lead.id" class="mt-2 flex gap-2">
                                        <input v-model="reason" type="text" placeholder="Motivo"
                                            class="flex-1 rounded border-gray-300 text-sm focus:border-green-700 focus:ring-green-700" />
                                        <button type="button" class="rounded bg-red-700 px-3 py-1 text-white" @click="reject(lead.id)">Confirmar</button>
                                    </div>
                                </template>
                            </td>
                        </tr>
                        <tr v-if="leads.length === 0">
                            <td colspan="4" class="px-4 py-8 text-center text-gray-500">No hay solicitudes.</td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </main>
</template>
