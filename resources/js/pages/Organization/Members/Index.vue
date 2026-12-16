<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { router } from '@inertiajs/vue3'
import { ref } from 'vue'

interface Membership {
    id: number
    email: string
    status: string
    activated_at: string | null
    user?: { name: string } | null
}

const props = defineProps<{
    organization: { trade_name: string }
    members: Membership[]
    filters: { search: string; status: string }
}>()

const search = ref(props.filters.search)
const status = ref(props.filters.status)

const statusLabels: Record<string, string> = {
    pending: 'Pendiente',
    active: 'Activa',
    suspended: 'Suspendida',
    deactivated: 'Desactivada',
    expired: 'Vencida',
}

function filter() {
    router.get(
        '/organization/members',
        { search: search.value, status: status.value },
        { preserveState: true },
    )
}

function act(id: number, action: string) {
    router.post(`/organization/members/${id}/${action}`)
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-5xl mx-auto space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 class="text-2xl font-bold text-primary">
                        Beneficiarios
                    </h1>
                    <p class="text-sm text-muted-foreground">
                        {{ organization.trade_name }}
                    </p>
                </div>
                <a
                    href="/organization/invitations/create"
                    class="rounded bg-primary px-4 py-2 text-primary-foreground hover:bg-primary-hover"
                >
                    Invitar beneficiario
                </a>
                <a
                    href="/organization/members/import"
                    class="rounded border border-primary px-4 py-2 text-primary hover:bg-primary/10"
                >
                    Importar
                </a>
                <a
                    href="/organization/members/export"
                    class="rounded border px-4 py-2 text-foreground hover:border-primary"
                >
                    Exportar CSV
                </a>
            </div>

            <form
                class="flex flex-wrap gap-2 rounded-lg bg-surface p-4 shadow"
                @submit.prevent="filter"
            >
                <input
                    v-model="search"
                    type="search"
                    placeholder="Buscar por correo"
                    class="min-w-52 flex-1 rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                />
                <select
                    v-model="status"
                    class="rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                >
                    <option value="">Todos los estados</option>
                    <option value="pending">Pendiente</option>
                    <option value="active">Activa</option>
                    <option value="suspended">Suspendida</option>
                    <option value="deactivated">Desactivada</option>
                    <option value="expired">Vencida</option>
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
                            <th class="px-4 py-3">Beneficiario</th>
                            <th class="px-4 py-3">Estado</th>
                            <th class="px-4 py-3">Alta</th>
                            <th class="px-4 py-3 text-right">Acciones</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-border">
                        <tr v-for="member in members" :key="member.id">
                            <td class="px-4 py-3">
                                <p class="font-medium text-foreground">
                                    {{ member.user?.name || member.email }}
                                </p>
                                <p class="text-muted-foreground">
                                    {{ member.email }}
                                </p>
                            </td>
                            <td class="px-4 py-3">
                                <span
                                    :class="
                                        member.status === 'active'
                                            ? 'text-primary'
                                            : 'text-muted-foreground'
                                    "
                                >
                                    {{
                                        statusLabels[member.status] ||
                                        member.status
                                    }}
                                </span>
                            </td>
                            <td class="px-4 py-3 text-muted-foreground">
                                {{
                                    member.activated_at
                                        ? new Date(
                                              member.activated_at,
                                          ).toLocaleDateString('es-PY')
                                        : '—'
                                }}
                            </td>
                            <td class="px-4 py-3 text-right space-x-2">
                                <button
                                    v-if="member.status !== 'active'"
                                    type="button"
                                    class="rounded bg-primary px-3 py-1 text-primary-foreground hover:bg-primary-hover"
                                    @click="act(member.id, 'activar')"
                                >
                                    Activar
                                </button>
                                <button
                                    v-if="member.status === 'active'"
                                    type="button"
                                    class="rounded bg-warning px-3 py-1 text-foreground hover:bg-warning-hover"
                                    @click="act(member.id, 'suspender')"
                                >
                                    Suspender
                                </button>
                                <button
                                    v-if="member.status !== 'deactivated'"
                                    type="button"
                                    class="rounded border border-border-interactive bg-surface px-3 py-1 text-foreground hover:bg-surface-elevated"
                                    @click="act(member.id, 'desactivar')"
                                >
                                    Desactivar
                                </button>
                            </td>
                        </tr>
                        <tr v-if="members.length === 0">
                            <td
                                colspan="4"
                                class="px-4 py-8 text-center text-muted-foreground"
                            >
                                No hay beneficiarios que coincidan.
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </main>
</template>
