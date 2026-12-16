<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import { computed, ref } from 'vue'
import PortalLayout from '../../../layouts/PortalLayout.vue'

interface Merchant {
    id: number
    name: string
    slug: string
    status: string
    contact_email: string | null
}

const props = defineProps<{
    merchants: Merchant[]
}>()

const search = ref('')
const status = ref('all')

const filtered = computed(() => {
    const term = search.value.trim().toLowerCase()

    return props.merchants.filter((merchant) => {
        const matchesStatus =
            status.value === 'all' || merchant.status === status.value
        const matchesTerm =
            term === '' ||
            merchant.name.toLowerCase().includes(term) ||
            merchant.slug.toLowerCase().includes(term) ||
            (merchant.contact_email ?? '').toLowerCase().includes(term)

        return matchesStatus && matchesTerm
    })
})

const activeCount = computed(
    () =>
        props.merchants.filter((merchant) => merchant.status === 'active')
            .length,
)

defineOptions({ layout: PortalLayout })
</script>

<template>
    <header class="cm-page-header">
        <div>
            <h1 class="cm-title">Comercios</h1>
            <p class="cm-subtitle">
                {{ activeCount }} comercios aliados activos
            </p>
        </div>
        <Link href="/admin/merchants/create" class="cm-btn"
            >+ Nuevo comercio</Link
        >
    </header>

    <div class="cm-toolbar">
        <input
            v-model="search"
            type="search"
            class="cm-input"
            style="max-width: 320px"
            placeholder="Buscar comercio…"
            aria-label="Buscar comercio"
        />
        <select
            v-model="status"
            class="cm-input"
            style="max-width: 180px"
            aria-label="Filtrar por estado"
        >
            <option value="all">Estado: Todos</option>
            <option value="active">Activos</option>
            <option value="inactive">Inactivos</option>
        </select>
    </div>

    <section class="cm-card">
        <table class="cm-table">
            <thead>
                <tr>
                    <th>Nombre</th>
                    <th>Slug</th>
                    <th>Estado</th>
                    <th>Contacto</th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="merchant in filtered" :key="merchant.id">
                    <td>
                        <Link
                            :href="`/admin/merchants/${merchant.id}`"
                            class="cm-link"
                            >{{ merchant.name }}</Link
                        >
                    </td>
                    <td>{{ merchant.slug }}</td>
                    <td>
                        <span
                            :class="[
                                'cm-badge',
                                merchant.status === 'active'
                                    ? 'cm-badge-success'
                                    : 'cm-badge-neutral',
                            ]"
                        >
                            {{
                                merchant.status === 'active'
                                    ? 'Activo'
                                    : 'Inactivo'
                            }}
                        </span>
                    </td>
                    <td>{{ merchant.contact_email || '—' }}</td>
                </tr>
                <tr v-if="filtered.length === 0">
                    <td colspan="4" class="cm-empty">
                        No hay comercios que coincidan con el filtro.
                    </td>
                </tr>
            </tbody>
        </table>
    </section>
</template>
