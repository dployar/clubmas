<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import BeneficiaryLayout from '../../../layouts/Beneficiary.vue';
import Status from '../../../components/Status.vue';
import type { Benefit, CatalogFilters, Category, Merchant } from '../../../types/catalog';

defineProps<{
    benefits: Benefit[];
    categories: Category[];
    merchants: Merchant[];
    cities: string[];
    filters: CatalogFilters;
}>();

const typeLabels: Record<string, string> = {
    percentage: 'Descuento',
    fixed_amount: 'Monto fijo',
    preferred_price: 'Precio preferencial',
    promotion: 'Promoción',
    free: 'Gratis',
    courtesy: 'Cortesía',
};
</script>

<template>
    <BeneficiaryLayout>
        <main class="mx-auto max-w-6xl space-y-4 px-4 py-6 sm:px-6">
            <h1 class="text-2xl font-bold text-green-800">Beneficios</h1>

            <form method="get" action="/app/beneficios" class="grid gap-3 rounded-lg bg-white p-4 shadow sm:grid-cols-2 lg:grid-cols-3">
                <input name="q" :value="filters.q" type="search" placeholder="Buscar por nombre"
                    class="rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                <select name="categoria" :value="filters.categoria" class="rounded border-gray-300 focus:border-green-700 focus:ring-green-700">
                    <option value="">Todas las categorías</option>
                    <option v-for="category in categories" :key="category.id" :value="category.id">{{ category.name }}</option>
                </select>
                <select name="comercio" :value="filters.comercio" class="rounded border-gray-300 focus:border-green-700 focus:ring-green-700">
                    <option value="">Todos los comercios</option>
                    <option v-for="merchant in merchants" :key="merchant.id" :value="merchant.id">{{ merchant.name }}</option>
                </select>
                <select name="ciudad" :value="filters.ciudad" class="rounded border-gray-300 focus:border-green-700 focus:ring-green-700">
                    <option value="">Todas las ciudades</option>
                    <option v-for="city in cities" :key="city" :value="city">{{ city }}</option>
                </select>
                <select name="tipo" :value="filters.tipo" class="rounded border-gray-300 focus:border-green-700 focus:ring-green-700">
                    <option value="">Todos los tipos</option>
                    <option v-for="(label, value) in typeLabels" :key="value" :value="value">{{ label }}</option>
                </select>
                <select name="disponibilidad" :value="filters.disponibilidad" class="rounded border-gray-300 focus:border-green-700 focus:ring-green-700">
                    <option value="">Disponibles</option>
                    <option value="con_stock">Con stock</option>
                </select>
                <button type="submit" class="rounded bg-green-800 px-4 py-2 text-white hover:bg-green-700 sm:col-span-2 lg:col-span-3">
                    Aplicar filtros
                </button>
            </form>

            <div v-if="benefits.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                <Link v-for="benefit in benefits" :key="benefit.id" :href="`/app/beneficios/${benefit.id}`"
                    class="rounded-lg bg-white p-4 shadow hover:shadow-md">
                    <div class="flex items-start justify-between gap-2">
                        <p class="text-xs uppercase tracking-wide text-green-700">{{ benefit.category?.name || 'Beneficio' }}</p>
                        <span v-if="benefit.is_featured" class="rounded-full bg-amber-100 px-2 py-0.5 text-xs text-amber-800">Destacado</span>
                    </div>
                    <h2 class="mt-1 font-semibold text-gray-900">{{ benefit.title }}</h2>
                    <p class="mt-1 line-clamp-2 text-sm text-gray-600">{{ benefit.description }}</p>
                    <p class="mt-2 text-sm font-medium text-gray-800">{{ benefit.merchant?.name }}</p>
                    <p class="mt-1 text-xs text-gray-500">{{ typeLabels[benefit.type] || benefit.type }}</p>
                </Link>
            </div>
            <Status v-else variant="empty" title="No encontramos beneficios" message="Probá con otros filtros o una búsqueda distinta." />
        </main>
    </BeneficiaryLayout>
</template>
