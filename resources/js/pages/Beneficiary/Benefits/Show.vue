<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import BeneficiaryLayout from '../../../layouts/Beneficiary.vue';
import { formatAsuncionDate, formatGuaranies } from '../../../lib/format';
import type { Benefit, MerchantBranch } from '../../../types/catalog';

const props = defineProps<{
    benefit: Benefit;
    branches: MerchantBranch[];
    isFavorite: boolean;
}>();

const typeLabels: Record<string, string> = {
    percentage: 'Descuento',
    fixed_amount: 'Monto fijo',
    preferred_price: 'Precio preferencial',
    promotion: 'Promoción',
    free: 'Gratis',
    courtesy: 'Cortesía',
};

function toggleFavorite() {
    if (props.isFavorite) {
        router.delete(`/app/favoritos/${props.benefit.id}`, { preserveScroll: true });
        return;
    }
    router.post(`/app/favoritos/${props.benefit.id}`, {}, { preserveScroll: true });
}

function obtain() {
    router.post(`/app/beneficios/${props.benefit.id}/obtener`);
}
</script>

<template>
    <BeneficiaryLayout>
        <main class="mx-auto max-w-4xl space-y-4 px-4 py-6 sm:px-6">
            <Link href="/app/beneficios" class="text-sm text-green-800 hover:underline">← Volver al catálogo</Link>

            <article class="rounded-lg bg-white p-6 shadow">
                <div class="flex flex-wrap items-start justify-between gap-3">
                    <div>
                        <p class="text-xs uppercase tracking-wide text-green-700">{{ benefit.category?.name || 'Beneficio' }}</p>
                        <h1 class="mt-1 text-2xl font-bold text-gray-900">{{ benefit.title }}</h1>
                        <Link v-if="benefit.merchant" :href="`/app/comercios/${benefit.merchant.id}`" class="text-sm font-medium text-green-800 hover:underline">
                            {{ benefit.merchant.name }}
                        </Link>
                    </div>
                    <button type="button" class="rounded-full border px-4 py-2 text-sm hover:border-green-700"
                        :class="isFavorite ? 'border-green-700 text-green-800' : 'text-gray-600'" @click="toggleFavorite">
                        {{ isFavorite ? '♥ Guardado' : '♡ Guardar' }}
                    </button>
                </div>

                <p class="mt-4 whitespace-pre-line text-gray-700">{{ benefit.description }}</p>

                <dl class="mt-6 grid gap-4 sm:grid-cols-2">
                    <div>
                        <dt class="text-xs uppercase text-gray-500">Tipo</dt>
                        <dd class="font-medium text-gray-900">{{ typeLabels[benefit.type] || benefit.type }}</dd>
                    </div>
                    <div v-if="benefit.regular_price !== null">
                        <dt class="text-xs uppercase text-gray-500">Precio habitual</dt>
                        <dd class="font-medium text-gray-900">{{ formatGuaranies(benefit.regular_price) }}</dd>
                    </div>
                    <div v-if="benefit.preferred_price !== null">
                        <dt class="text-xs uppercase text-gray-500">Precio preferencial</dt>
                        <dd class="font-medium text-green-700">{{ formatGuaranies(benefit.preferred_price) }}</dd>
                    </div>
                    <div v-if="benefit.discount_value !== null">
                        <dt class="text-xs uppercase text-gray-500">Descuento</dt>
                        <dd class="font-medium text-gray-900">
                            {{ benefit.type === 'percentage' ? `${benefit.discount_value}%` : formatGuaranies(benefit.discount_value) }}
                        </dd>
                    </div>
                    <div>
                        <dt class="text-xs uppercase text-gray-500">Vigencia</dt>
                        <dd class="font-medium text-gray-900">
                            {{ formatAsuncionDate(benefit.starts_at) }} — {{ formatAsuncionDate(benefit.ends_at) }}
                        </dd>
                    </div>
                </dl>

                <section class="mt-6">
                    <h2 class="font-semibold text-gray-900">Condiciones</h2>
                    <p class="mt-1 whitespace-pre-line text-sm text-gray-700">{{ benefit.conditions }}</p>
                </section>

                <button type="button"
                    class="mt-6 w-full rounded bg-green-800 px-4 py-3 font-medium text-white hover:bg-green-700 sm:w-auto"
                    @click="obtain">
                    Obtener beneficio
                </button>
            </article>

            <section class="rounded-lg bg-white p-6 shadow">
                <h2 class="text-lg font-semibold text-gray-900">Sucursales participantes</h2>
                <ul v-if="branches.length" class="mt-3 divide-y">
                    <li v-for="branch in branches" :key="branch.id" class="py-3">
                        <p class="font-medium text-gray-900">{{ branch.name }}</p>
                        <p class="text-sm text-gray-600">{{ branch.address }} · {{ branch.city }}</p>
                        <p v-for="(hours, day) in branch.weekly_schedule" :key="day" class="text-xs text-gray-500">
                            {{ day }}: {{ hours }}
                        </p>
                    </li>
                </ul>
                <p v-else class="mt-2 text-sm text-gray-500">Sin sucursales informadas.</p>
            </section>
        </main>
    </BeneficiaryLayout>
</template>
