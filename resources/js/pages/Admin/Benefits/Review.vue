<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { statusLabel } from '../../../lib/labels'
import { formatGuaranies } from '../../../lib/format'
import { router } from '@inertiajs/vue3'

interface Benefit {
    id: number
    merchant_id: number
    category_id: number
    title: string
    description: string
    type: string
    regular_price: number | null
    discount_value: number | null
    preferred_price: number | null
    status: string
    is_featured: boolean
}

defineProps<{
    benefits: Benefit[]
    benefit: Benefit | null
}>()

const labels: Record<string, string> = {
    draft: 'Borrador',
    pending_approval: 'Pendiente de aprobación',
    rejected: 'Rechazado',
    published: 'Publicado',
    suspended: 'Suspendido',
    archived: 'Archivado',
}

function act(benefit: Benefit, action: string) {
    router.post(
        `/admin/benefits/${benefit.id}/${action}`,
        {},
        { preserveScroll: true },
    )
}

function formatGs(value: number | null): string {
    return value === null ? '—' : formatGuaranies(value)
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-5xl mx-auto space-y-4">
            <h1 class="text-2xl font-bold text-primary">
                Revisión de beneficios
            </h1>
            <p class="mt-2 text-sm text-muted-foreground">
                Este beneficio se publica en el catálogo compartido. Las
                condiciones no deben prometer exclusividad por organización.
            </p>

            <div class="bg-surface shadow rounded-lg overflow-hidden">
                <table class="min-w-full divide-y divide-border text-sm">
                    <thead class="bg-surface text-left text-muted-foreground">
                        <tr>
                            <th class="px-4 py-3">Beneficio</th>
                            <th class="px-4 py-3">Precio habitual</th>
                            <th class="px-4 py-3">Descuento</th>
                            <th class="px-4 py-3">Estado</th>
                            <th class="px-4 py-3">Acciones</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-border">
                        <tr v-for="item in benefits" :key="item.id">
                            <td class="px-4 py-3">
                                <p class="font-medium text-foreground">
                                    {{ item.title }}
                                </p>
                                <p class="text-xs text-muted-foreground">
                                    {{ item.description }}
                                </p>
                            </td>
                            <td class="px-4 py-3 text-muted-foreground">
                                {{ formatGs(item.regular_price) }}
                            </td>
                            <td class="px-4 py-3 text-muted-foreground">
                                {{ item.discount_value ?? '—' }}
                            </td>
                            <td class="px-4 py-3">
                                {{ statusLabel(item.status) }}
                            </td>
                            <td class="px-4 py-3 space-x-2">
                                <button
                                    v-if="item.status === 'pending_approval'"
                                    type="button"
                                    class="text-primary hover:underline"
                                    @click="act(item, 'aprobar')"
                                >
                                    Aprobar
                                </button>
                                <button
                                    v-if="item.status === 'pending_approval'"
                                    type="button"
                                    class="text-danger hover:underline"
                                    @click="act(item, 'rechazar')"
                                >
                                    Rechazar
                                </button>
                                <button
                                    v-if="item.status === 'published'"
                                    type="button"
                                    class="text-warning hover:underline"
                                    @click="act(item, 'suspender')"
                                >
                                    Suspender
                                </button>
                                <button
                                    v-if="item.status === 'suspended'"
                                    type="button"
                                    class="text-primary hover:underline"
                                    @click="act(item, 'reactivar')"
                                >
                                    Reactivar
                                </button>
                            </td>
                        </tr>
                        <tr v-if="benefits.length === 0">
                            <td
                                colspan="5"
                                class="px-4 py-8 text-center text-muted-foreground"
                            >
                                No hay beneficios.
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </main>
</template>
