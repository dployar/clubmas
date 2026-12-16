<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3'
import BeneficiaryLayout from '../../../layouts/Beneficiary.vue'
import { formatAsuncionDate } from '../../../lib/format'
import { statusLabel } from '../../../lib/labels'
import type { CouponProps } from '../../../types/coupon'

const props = defineProps<CouponProps>()

const statusLabels: Record<string, string> = {
    generated: 'Disponible',
    used: 'Utilizado',
    expired: 'Vencido',
    cancelled: 'Cancelado',
}

function cancel() {
    router.post(`/app/coupons/${props.coupon.id}/cancel`)
}
</script>

<template>
    <BeneficiaryLayout>
        <main class="mx-auto max-w-2xl space-y-4 px-4 py-6 sm:px-6">
            <Link
                href="/app/coupons"
                class="text-sm text-primary hover:underline"
                >← Volver a Mis cupones</Link
            >

            <article class="rounded-lg bg-surface p-6 shadow">
                <div class="flex items-start justify-between gap-3">
                    <div>
                        <h1 class="text-xl font-bold text-foreground">
                            {{ coupon.benefit?.title || 'Cupón' }}
                        </h1>
                        <p class="text-sm text-muted-foreground">
                            {{ coupon.benefit?.merchant?.name }}
                        </p>
                    </div>
                    <span
                        class="rounded-full bg-brand-primary/20 px-3 py-1 text-sm text-primary"
                    >
                        {{ statusLabel(status) }}
                    </span>
                </div>

                <div
                    class="mt-6 flex flex-col items-center gap-4 rounded-lg border border-dashed p-4"
                >
                    <img
                        :src="qrURL"
                        alt="Código QR del cupón"
                        class="h-56 w-56"
                    />
                    <div class="text-center">
                        <p
                            class="text-xs uppercase tracking-wide text-muted-foreground"
                        >
                            Código alternativo
                        </p>
                        <p
                            class="mt-1 font-mono text-lg font-semibold tracking-wider text-foreground"
                        >
                            {{ code }}
                        </p>
                    </div>
                </div>

                <dl class="mt-6 grid gap-3 text-sm sm:grid-cols-2">
                    <div>
                        <dt class="text-muted-foreground">Generado</dt>
                        <dd class="font-medium text-foreground">
                            {{ formatAsuncionDate(coupon.generated_at) }}
                        </dd>
                    </div>
                    <div>
                        <dt class="text-muted-foreground">Vence</dt>
                        <dd class="font-medium text-foreground">
                            {{ formatAsuncionDate(coupon.expires_at) }}
                        </dd>
                    </div>
                </dl>

                <section v-if="coupon.benefit?.conditions" class="mt-6">
                    <h2 class="font-semibold text-foreground">Condiciones</h2>
                    <p class="mt-1 whitespace-pre-line text-sm text-foreground">
                        {{ coupon.benefit.conditions }}
                    </p>
                </section>

                <a
                    :href="voucherURL"
                    class="mt-6 block rounded bg-primary px-4 py-3 text-center font-medium text-primary-foreground hover:bg-primary-hover"
                >
                    Descargar voucher PDF
                </a>

                <button
                    v-if="status === 'generated'"
                    type="button"
                    class="mt-3 w-full rounded border border-danger px-4 py-2 text-sm text-danger hover:bg-danger/10"
                    @click="cancel"
                >
                    Cancelar cupón
                </button>
            </article>
        </main>
    </BeneficiaryLayout>
</template>
