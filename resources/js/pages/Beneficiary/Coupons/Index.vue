<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import BeneficiaryLayout from '../../../layouts/Beneficiary.vue';
import Status from '../../../components/Status.vue';
import { formatAsuncionDate } from '../../../lib/format';
import type { CouponListItem } from '../../../types/coupon';

defineProps<{
    coupons: CouponListItem[];
    filter: string;
}>();

const tabs = [
    { value: '', label: 'Todos' },
    { value: 'generated', label: 'Disponibles' },
    { value: 'used', label: 'Utilizados' },
    { value: 'expired', label: 'Vencidos' },
    { value: 'cancelled', label: 'Cancelados' },
];

const statusLabels: Record<string, string> = {
    generated: 'Disponible',
    used: 'Utilizado',
    expired: 'Vencido',
    cancelled: 'Cancelado',
};

const statusClasses: Record<string, string> = {
    generated: 'bg-green-100 text-green-800',
    used: 'bg-gray-100 text-gray-700',
    expired: 'bg-amber-100 text-amber-800',
    cancelled: 'bg-red-100 text-red-700',
};
</script>

<template>
    <BeneficiaryLayout>
        <main class="mx-auto max-w-6xl space-y-4 px-4 py-6 sm:px-6">
            <h1 class="text-2xl font-bold text-green-800">Mis cupones</h1>

            <nav class="flex gap-2 overflow-x-auto pb-1 text-sm">
                <Link v-for="tab in tabs" :key="tab.value" :href="`/app/coupons${tab.value ? `?status=${tab.value}` : ''}`"
                    :class="['whitespace-nowrap rounded-full px-4 py-2', filter === tab.value ? 'bg-green-800 text-white' : 'bg-white text-gray-700 hover:bg-green-50']">
                    {{ tab.label }}
                </Link>
            </nav>

            <div v-if="coupons.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                <Link v-for="coupon in coupons" :key="coupon.id" :href="`/app/coupons/${coupon.id}`"
                    class="rounded-lg bg-white p-4 shadow hover:shadow-md">
                    <div class="flex items-start justify-between gap-2">
                        <p class="font-semibold text-gray-900">{{ coupon.benefit?.title || 'Cupón' }}</p>
                        <span :class="['rounded-full px-2 py-0.5 text-xs', statusClasses[coupon.status] || 'bg-gray-100 text-gray-700']">
                            {{ statusLabels[coupon.status] || coupon.status }}
                        </span>
                    </div>
                    <p class="mt-1 text-sm text-gray-600">{{ coupon.benefit?.merchant?.name }}</p>
                    <p class="mt-2 text-xs text-gray-500">Vence: {{ formatAsuncionDate(coupon.expires_at) }}</p>
                </Link>
            </div>
            <Status v-else variant="empty" title="No hay cupones" message="Generá un cupón desde el catálogo de beneficios." />
        </main>
    </BeneficiaryLayout>
</template>
