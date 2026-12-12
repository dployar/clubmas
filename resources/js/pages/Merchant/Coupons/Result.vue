<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue';
import { Link, router } from '@inertiajs/vue3';
import { formatAsuncionDate, formatGuaranies } from '../../../lib/format';
import type { RedemptionResult } from '../../../types/redemption';

const props = defineProps<{
    result: RedemptionResult;
    redeemed: boolean;
}>();

const reasonLabels: Record<string, string> = {
    not_found: 'El código no corresponde a ningún cupón.',
    used: 'El cupón ya fue utilizado.',
    expired: 'El cupón está vencido.',
    cancelled: 'El cupón fue cancelado.',
    wrong_merchant: 'El cupón pertenece a otro comercio.',
    wrong_branch: 'La sucursal no está habilitada para este beneficio.',
    membership_inactive: 'La membresía del beneficiario no está activa.',
    benefit_unavailable: 'El beneficio no está disponible.',
    merchant_inactive: 'El comercio está inactivo.',
};

function confirm() {
    if (!props.result.branch) {
        return;
    }
    router.post('/merchant/coupons/redeem', {
        code: props.result.code,
        branch_id: props.result.branch.id,
    });
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-2xl space-y-4">
            <Link href="/merchant/coupons" class="text-sm text-green-800 hover:underline">← Validar otro cupón</Link>

            <section v-if="redeemed" class="rounded-lg bg-green-50 p-6 text-green-900">
                <h1 class="text-xl font-bold">Canje confirmado</h1>
                <p class="mt-1 text-sm">El cupón quedó utilizado de forma permanente.</p>
            </section>

            <section v-else-if="result.valid" class="rounded-lg bg-white p-6 shadow">
                <h1 class="text-xl font-bold text-gray-900">Cupón válido</h1>
                <p class="mt-1 text-sm text-gray-600">Revisá los datos antes de confirmar.</p>
            </section>

            <section v-else class="rounded-lg bg-red-50 p-6 text-red-800">
                <h1 class="text-xl font-bold">Cupón no válido</h1>
                <p class="mt-1 text-sm">{{ reasonLabels[result.reason || ''] || result.reason }}</p>
            </section>

            <section v-if="result.benefit" class="space-y-4 rounded-lg bg-white p-6 shadow">
                <div>
                    <h2 class="text-lg font-semibold text-gray-900">{{ result.benefit.title }}</h2>
                    <p class="text-sm text-gray-600">{{ result.merchant?.name }}</p>
                </div>

                <dl class="grid gap-3 text-sm sm:grid-cols-2">
                    <div v-if="result.discount.regular_price !== null">
                        <dt class="text-gray-500">Precio habitual</dt>
                        <dd class="font-medium">{{ formatGuaranies(result.discount.regular_price) }}</dd>
                    </div>
                    <div v-if="result.discount.final_price !== null">
                        <dt class="text-gray-500">Precio final</dt>
                        <dd class="font-medium text-green-700">{{ formatGuaranies(result.discount.final_price) }}</dd>
                    </div>
                    <div>
                        <dt class="text-gray-500">Ahorro</dt>
                        <dd class="font-medium">{{ formatGuaranies(result.discount.saved) }}</dd>
                    </div>
                    <div v-if="result.expires_at">
                        <dt class="text-gray-500">Vence</dt>
                        <dd class="font-medium">{{ formatAsuncionDate(result.expires_at) }}</dd>
                    </div>
                    <div v-if="result.branch">
                        <dt class="text-gray-500">Sucursal</dt>
                        <dd class="font-medium">{{ result.branch.name }} · {{ result.branch.city }}</dd>
                    </div>
                </dl>

                <p v-if="result.conditions" class="whitespace-pre-line text-sm text-gray-700">{{ result.conditions }}</p>

                <button v-if="result.valid && !redeemed" type="button"
                    class="w-full rounded bg-green-800 px-4 py-3 font-medium text-white hover:bg-green-700"
                    @click="confirm">
                    Confirmar canje
                </button>
            </section>
        </div>
    </main>
</template>
