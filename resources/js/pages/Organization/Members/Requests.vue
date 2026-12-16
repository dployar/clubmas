<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { router } from '@inertiajs/vue3'
import { ref } from 'vue'

interface EnrollmentRequest {
    id: number
    name: string
    email: string
    status: string
    rejection_reason: string | null
    created_at: string
}

const props = defineProps<{
    organization: { trade_name: string }
    requests: EnrollmentRequest[]
    filters: { status: string }
}>()

const status = ref(props.filters.status)
const rejecting = ref<number | null>(null)
const reason = ref('')

const statusLabels: Record<string, string> = {
    pending: 'Pendiente',
    approved: 'Aprobada',
    rejected: 'Rechazada',
}

function filter() {
    router.get(
        '/organization/enrollment-requests',
        { status: status.value },
        { preserveState: true },
    )
}

function approve(id: number) {
    router.post(`/organization/enrollment-requests/${id}/approve`)
}

function reject(id: number) {
    router.post(
        `/organization/enrollment-requests/${id}/reject`,
        { reason: reason.value },
        {
            onSuccess: () => {
                rejecting.value = null
                reason.value = ''
            },
        },
    )
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-5xl mx-auto space-y-4">
            <div>
                <h1 class="text-2xl font-bold text-primary">
                    Solicitudes de afiliación
                </h1>
                <p class="text-sm text-muted-foreground">
                    {{ organization.trade_name }}
                </p>
            </div>

            <form
                class="flex flex-wrap gap-2 rounded-lg bg-surface p-4 shadow"
                @submit.prevent="filter"
            >
                <select
                    v-model="status"
                    class="rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                >
                    <option value="">Todas</option>
                    <option value="pending">Pendientes</option>
                    <option value="approved">Aprobadas</option>
                    <option value="rejected">Rechazadas</option>
                </select>
                <button
                    type="submit"
                    class="rounded bg-primary px-4 py-2 text-primary-foreground hover:bg-primary-hover"
                >
                    Filtrar
                </button>
            </form>

            <div class="overflow-hidden rounded-lg bg-surface shadow">
                <table class="min-w-full divide-y divide-border text-sm">
                    <thead class="bg-surface text-left text-muted-foreground">
                        <tr>
                            <th class="px-4 py-3">Persona</th>
                            <th class="px-4 py-3">Estado</th>
                            <th class="px-4 py-3">Fecha</th>
                            <th class="px-4 py-3 text-right">Acciones</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-border">
                        <tr v-for="request in requests" :key="request.id">
                            <td class="px-4 py-3">
                                <p class="font-medium text-foreground">
                                    {{ request.name }}
                                </p>
                                <p class="text-muted-foreground">
                                    {{ request.email }}
                                </p>
                                <p
                                    v-if="request.rejection_reason"
                                    class="text-xs text-danger"
                                >
                                    {{ request.rejection_reason }}
                                </p>
                            </td>
                            <td class="px-4 py-3">
                                {{
                                    statusLabels[request.status] ||
                                    request.status
                                }}
                            </td>
                            <td class="px-4 py-3 text-muted-foreground">
                                {{
                                    new Date(
                                        request.created_at,
                                    ).toLocaleDateString('es-PY')
                                }}
                            </td>
                            <td class="px-4 py-3 text-right">
                                <template v-if="request.status === 'pending'">
                                    <button
                                        type="button"
                                        class="mr-2 rounded bg-primary px-3 py-1 text-primary-foreground hover:bg-primary-hover"
                                        @click="approve(request.id)"
                                    >
                                        Aprobar
                                    </button>
                                    <button
                                        type="button"
                                        class="rounded bg-danger px-3 py-1 text-primary-foreground hover:bg-danger-hover"
                                        @click="rejecting = request.id"
                                    >
                                        Rechazar
                                    </button>
                                    <div
                                        v-if="rejecting === request.id"
                                        class="mt-2 flex gap-2"
                                    >
                                        <input
                                            v-model="reason"
                                            type="text"
                                            placeholder="Motivo (opcional)"
                                            class="flex-1 rounded border-border-interactive text-sm focus:border-focus-ring focus:ring-focus-ring"
                                        />
                                        <button
                                            type="button"
                                            class="rounded bg-danger px-3 py-1 text-primary-foreground"
                                            @click="reject(request.id)"
                                        >
                                            Confirmar
                                        </button>
                                    </div>
                                </template>
                            </td>
                        </tr>
                        <tr v-if="requests.length === 0">
                            <td
                                colspan="4"
                                class="px-4 py-8 text-center text-muted-foreground"
                            >
                                No hay solicitudes.
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </main>
</template>
