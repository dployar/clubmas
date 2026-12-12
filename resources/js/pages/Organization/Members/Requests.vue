<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue';
import { router } from '@inertiajs/vue3';
import { ref } from 'vue';

interface EnrollmentRequest {
    id: number;
    name: string;
    email: string;
    status: string;
    rejection_reason: string | null;
    created_at: string;
}

const props = defineProps<{
    organization: { trade_name: string };
    requests: EnrollmentRequest[];
    filters: { status: string };
}>();

const status = ref(props.filters.status);
const rejecting = ref<number | null>(null);
const reason = ref('');

const statusLabels: Record<string, string> = {
    pending: 'Pendiente',
    approved: 'Aprobada',
    rejected: 'Rechazada',
};

function filter() {
    router.get('/organization/enrollment-requests', { status: status.value }, { preserveState: true });
}

function approve(id: number) {
    router.post(`/organization/enrollment-requests/${id}/approve`);
}

function reject(id: number) {
    router.post(`/organization/enrollment-requests/${id}/reject`, { reason: reason.value }, {
        onSuccess: () => {
            rejecting.value = null;
            reason.value = '';
        },
    });
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-5xl mx-auto space-y-4">
            <div>
                <h1 class="text-2xl font-bold text-green-800">Solicitudes de afiliación</h1>
                <p class="text-sm text-gray-600">{{ organization.trade_name }}</p>
            </div>

            <form class="flex flex-wrap gap-2 rounded-lg bg-white p-4 shadow" @submit.prevent="filter">
                <select v-model="status" class="rounded border-gray-300 focus:border-green-700 focus:ring-green-700">
                    <option value="">Todas</option>
                    <option value="pending">Pendientes</option>
                    <option value="approved">Aprobadas</option>
                    <option value="rejected">Rechazadas</option>
                </select>
                <button type="submit" class="rounded bg-green-800 px-4 py-2 text-white hover:bg-green-700">Filtrar</button>
            </form>

            <div class="overflow-hidden rounded-lg bg-white shadow">
                <table class="min-w-full divide-y divide-gray-200 text-sm">
                    <thead class="bg-gray-50 text-left text-gray-600">
                        <tr>
                            <th class="px-4 py-3">Persona</th>
                            <th class="px-4 py-3">Estado</th>
                            <th class="px-4 py-3">Fecha</th>
                            <th class="px-4 py-3 text-right">Acciones</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        <tr v-for="request in requests" :key="request.id">
                            <td class="px-4 py-3">
                                <p class="font-medium text-gray-900">{{ request.name }}</p>
                                <p class="text-gray-500">{{ request.email }}</p>
                                <p v-if="request.rejection_reason" class="text-xs text-red-600">{{ request.rejection_reason }}</p>
                            </td>
                            <td class="px-4 py-3">{{ statusLabels[request.status] || request.status }}</td>
                            <td class="px-4 py-3 text-gray-600">{{ new Date(request.created_at).toLocaleDateString('es-PY') }}</td>
                            <td class="px-4 py-3 text-right">
                                <template v-if="request.status === 'pending'">
                                    <button type="button" class="mr-2 rounded bg-green-800 px-3 py-1 text-white hover:bg-green-700"
                                        @click="approve(request.id)">
                                        Aprobar
                                    </button>
                                    <button type="button" class="rounded bg-red-700 px-3 py-1 text-white hover:bg-red-600"
                                        @click="rejecting = request.id">
                                        Rechazar
                                    </button>
                                    <div v-if="rejecting === request.id" class="mt-2 flex gap-2">
                                        <input v-model="reason" type="text" placeholder="Motivo (opcional)"
                                            class="flex-1 rounded border-gray-300 text-sm focus:border-green-700 focus:ring-green-700" />
                                        <button type="button" class="rounded bg-red-700 px-3 py-1 text-white"
                                            @click="reject(request.id)">
                                            Confirmar
                                        </button>
                                    </div>
                                </template>
                            </td>
                        </tr>
                        <tr v-if="requests.length === 0">
                            <td colspan="4" class="px-4 py-8 text-center text-gray-500">No hay solicitudes.</td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </main>
</template>
