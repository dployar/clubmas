<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue';
import { router } from '@inertiajs/vue3';
import { ref } from 'vue';

interface Membership {
    id: number;
    email: string;
    status: string;
    activated_at: string | null;
    user?: { name: string } | null;
}

const props = defineProps<{
    organization: { trade_name: string };
    members: Membership[];
    filters: { search: string; status: string };
}>();

const search = ref(props.filters.search);
const status = ref(props.filters.status);

const statusLabels: Record<string, string> = {
    pending: 'Pendiente',
    active: 'Activa',
    suspended: 'Suspendida',
    deactivated: 'Desactivada',
    expired: 'Vencida',
};

function filter() {
    router.get('/organization/members', { search: search.value, status: status.value }, { preserveState: true });
}

function act(id: number, action: string) {
    router.post(`/organization/members/${id}/${action}`);
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-5xl mx-auto space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 class="text-2xl font-bold text-green-800">Beneficiarios</h1>
                    <p class="text-sm text-gray-600">{{ organization.trade_name }}</p>
                </div>
                <a href="/organization/invitations/create" class="rounded bg-green-800 px-4 py-2 text-white hover:bg-green-700">
                    Invitar beneficiario
                </a>
                <a href="/organization/members/import" class="rounded border border-green-800 px-4 py-2 text-green-800 hover:bg-green-50">
                    Importar
                </a>
                <a href="/organization/members/export" class="rounded border px-4 py-2 text-gray-700 hover:border-green-700">
                    Exportar CSV
                </a>
            </div>

            <form class="flex flex-wrap gap-2 rounded-lg bg-white p-4 shadow" @submit.prevent="filter">
                <input v-model="search" type="search" placeholder="Buscar por correo"
                    class="min-w-52 flex-1 rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                <select v-model="status" class="rounded border-gray-300 focus:border-green-700 focus:ring-green-700">
                    <option value="">Todos los estados</option>
                    <option value="pending">Pendiente</option>
                    <option value="active">Activa</option>
                    <option value="suspended">Suspendida</option>
                    <option value="deactivated">Desactivada</option>
                    <option value="expired">Vencida</option>
                </select>
                <button type="submit" class="rounded bg-green-800 px-4 py-2 text-white hover:bg-green-700">Filtrar</button>
            </form>

            <div class="overflow-hidden rounded-lg bg-white shadow">
                <table class="min-w-full divide-y divide-gray-200 text-sm">
                    <thead class="bg-gray-50 text-left text-gray-600">
                        <tr>
                            <th class="px-4 py-3">Beneficiario</th>
                            <th class="px-4 py-3">Estado</th>
                            <th class="px-4 py-3">Alta</th>
                            <th class="px-4 py-3 text-right">Acciones</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        <tr v-for="member in members" :key="member.id">
                            <td class="px-4 py-3">
                                <p class="font-medium text-gray-900">{{ member.user?.name || member.email }}</p>
                                <p class="text-gray-500">{{ member.email }}</p>
                            </td>
                            <td class="px-4 py-3">
                                <span :class="member.status === 'active' ? 'text-green-700' : 'text-gray-600'">
                                    {{ statusLabels[member.status] || member.status }}
                                </span>
                            </td>
                            <td class="px-4 py-3 text-gray-600">
                                {{ member.activated_at ? new Date(member.activated_at).toLocaleDateString('es-PY') : '—' }}
                            </td>
                            <td class="px-4 py-3 text-right space-x-2">
                                <button v-if="member.status !== 'active'" type="button"
                                    class="rounded bg-green-800 px-3 py-1 text-white hover:bg-green-700" @click="act(member.id, 'activar')">
                                    Activar
                                </button>
                                <button v-if="member.status === 'active'" type="button"
                                    class="rounded bg-amber-600 px-3 py-1 text-white hover:bg-amber-500" @click="act(member.id, 'suspender')">
                                    Suspender
                                </button>
                                <button v-if="member.status !== 'deactivated'" type="button"
                                    class="rounded bg-gray-700 px-3 py-1 text-white hover:bg-gray-600" @click="act(member.id, 'desactivar')">
                                    Desactivar
                                </button>
                            </td>
                        </tr>
                        <tr v-if="members.length === 0">
                            <td colspan="4" class="px-4 py-8 text-center text-gray-500">No hay beneficiarios que coincidan.</td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </main>
</template>
