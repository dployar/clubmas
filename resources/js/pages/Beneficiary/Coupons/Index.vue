<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import BeneficiaryLayout from '../../../layouts/Beneficiary.vue'
import Pagination from '../../../components/Pagination.vue'
import { formatAsuncionDate } from '../../../lib/format'
import { statusLabel } from '../../../lib/labels'
import type { CouponListItem } from '../../../types/coupon'

defineProps<{
    coupons: CouponListItem[]
    filter: string
    next_cursor?: string | null
    previous_cursor?: string | null
    per_page?: number
}>()

const tabs = [
    { value: '', label: 'Todos' },
    { value: 'generated', label: 'Disponibles' },
    { value: 'used', label: 'Utilizados' },
    { value: 'expired', label: 'Vencidos' },
    { value: 'cancelled', label: 'Cancelados' },
]

const statusLabels: Record<string, string> = {
    generated: 'Disponible',
    used: 'Utilizado',
    expired: 'Vencido',
    cancelled: 'Cancelado',
}

const statusClasses: Record<string, string> = {
    generated: 'cm-badge-success',
    used: 'cm-badge-neutral',
    expired: 'cm-badge-warning',
    cancelled: 'cm-badge-danger',
}
</script>

<template>
    <BeneficiaryLayout>
        <div class="flex flex-col gap-7 pb-24 lg:pb-0">
            <h1 class="text-[32px] font-bold leading-tight">Mis cupones</h1>

            <nav class="flex flex-wrap items-center gap-2.5">
                <Link
                    v-for="tab in tabs"
                    :key="tab.value"
                    :href="`/app/coupons${tab.value ? `?status=${tab.value}` : ''}`"
                    :class="[
                        'whitespace-nowrap rounded-full border-[1.5px] px-[18px] py-[9px] text-sm font-medium',
                        filter === tab.value
                            ? 'border-primary bg-primary text-primary-foreground'
                            : 'border-border-interactive bg-surface text-foreground hover:border-focus-ring',
                    ]"
                >
                    {{ tab.label }}
                </Link>
            </nav>

            <Pagination
                :next-cursor="next_cursor"
                :previous-cursor="previous_cursor"
                :per-page="per_page"
                :base-url="`/app/coupons${filter ? `?status=${filter}` : ''}`"
            />

            <div
                v-if="coupons.length"
                class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
            >
                <Link
                    v-for="coupon in coupons"
                    :key="coupon.id"
                    :href="`/app/coupons/${coupon.id}`"
                    class="flex flex-col gap-2.5 rounded-2xl bg-surface px-[22px] py-5 shadow-soft transition hover:shadow-md"
                >
                    <div class="flex items-center justify-between gap-2">
                        <b class="text-[17px]">{{
                            coupon.benefit?.title || 'Cupón'
                        }}</b>
                        <span
                            :class="[
                                'cm-badge',
                                statusClasses[coupon.status] ||
                                    'cm-badge-neutral',
                            ]"
                        >
                            {{ statusLabel(coupon.status) }}
                        </span>
                    </div>
                    <p class="text-sm text-muted-foreground">
                        {{ coupon.benefit?.merchant?.name }}
                    </p>
                    <p class="text-sm text-muted-foreground">
                        Vence: {{ formatAsuncionDate(coupon.expires_at) }}
                    </p>
                    <div v-if="coupon.status === 'generated'" class="mt-1">
                        <span class="cm-btn cm-btn-sm">Ver código</span>
                    </div>
                </Link>
            </div>
            <div
                v-else
                class="flex flex-col items-center gap-2 rounded-2xl bg-surface px-6 py-8 text-center shadow-soft"
            >
                <span
                    class="h-9 w-9 rounded-full border-2 border-border-interactive"
                ></span>
                <b class="text-base">No hay cupones</b>
                <span class="text-sm text-muted-foreground"
                    >Generá un cupón desde el catálogo de beneficios.</span
                >
            </div>
        </div>
    </BeneficiaryLayout>
</template>
