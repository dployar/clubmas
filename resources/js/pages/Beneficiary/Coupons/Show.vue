<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import BeneficiaryLayout from '../../../layouts/Beneficiary.vue';
import { formatAsuncionDate } from '../../../lib/format';
import type { CouponProps } from '../../../types/coupon';

const props = defineProps<CouponProps>();

const statusLabels: Record<string, string> = {
    generated: 'Disponible',
    used: 'Utilizado',
    expired: 'Vencido',
    cancelled: 'Cancelado',
};

function cancel() {
    router.post(`/app/coupons/${props.coupon.id}/cancel`);
}
</script>

<template>
    <BeneficiaryLayout>
        <main class="mx-auto max-w-2xl space-y-4 px-4 py-6 sm:px-6">
            <Link href="/app/coupons" class="text-sm text-green-800 hover:underline">← Volver a Mis cupones</Link>

            <article class="rounded-lg bg-white p-6 shadow">
                <div class="flex items-start justify-between gap-3">
                    <div>
                        <h1 class="text-xl font-bold text-gray-900">{{ coupon.benefit?.title || 'Cupón' }}</h1>
                        <p class="text-sm text-gray-600">{{ coupon.benefit?.merchant?.name }}</p>
                    </div>
                    <span class="rounded-full bg-green-100 px-3 py-1 text-sm text-green-800">
                        {{ statusLabels[status] || status }}
                    </span>
                </div>

                <div class="mt-6 flex flex-col items-center gap-4 rounded-lg border border-dashed p-4">
                    <img :src="qrURL" alt="Código QR del cupón" class="h-56 w-56" />
                    <div class="text-center">
                        <p class="text-xs uppercase tracking-wide text-gray-500">Código alternativo</p>
                        <p class="mt-1 font-mono text-lg font-semibold tracking-wider text-gray-900">{{ code }}</p>
                    </div>
                </div>

                <dl class="mt-6 grid gap-3 text-sm sm:grid-cols-2">
                    <div>
                        <dt class="text-gray-500">Generado</dt>
                        <dd class="font-medium text-gray-900">{{ formatAsuncionDate(coupon.generated_at) }}</dd>
                    </div>
                    <div>
                        <dt class="text-gray-500">Vence</dt>
                        <dd class="font-medium text-gray-900">{{ formatAsuncionDate(coupon.expires_at) }}</dd>
                    </div>
                </dl>

                <section v-if="coupon.benefit?.conditions" class="mt-6">
                    <h2 class="font-semibold text-gray-900">Condiciones</h2>
                    <p class="mt-1 whitespace-pre-line text-sm text-gray-700">{{ coupon.benefit.conditions }}</p>
                </section>

                <a :href="voucherURL" class="mt-6 block rounded bg-green-800 px-4 py-3 text-center font-medium text-white hover:bg-green-700">
                    Descargar voucher PDF
                </a>

                <button v-if="status === 'generated'" type="button" class="mt-3 w-full rounded border border-red-700 px-4 py-2 text-sm text-red-700 hover:bg-red-50" @click="cancel">
                    Cancelar cupón
                </button>
            </article>
        </main>
    </BeneficiaryLayout>
</template>
