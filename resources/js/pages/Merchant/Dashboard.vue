<script setup lang="ts">
import PortalLayout from '../../layouts/PortalLayout.vue'
import { formatGuaranies } from '../../lib/format'
import { Link } from '@inertiajs/vue3'
import type { Merchant } from '../../types/catalog'
import LogoutButton from '../../components/LogoutButton.vue'

interface MerchantStats {
    active_benefits: number
    coupons_generated: number
    coupons_used: number
    redemption_rate: number
    monthly: { month: string; coupons: number; savings: number }[]
}

defineProps<{ merchant: Merchant; stats: MerchantStats }>()

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-4xl space-y-4">
            <header class="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 class="text-2xl font-bold text-primary">
                        {{ merchant.name }}
                    </h1>
                    <p class="text-sm text-muted-foreground">
                        Portal de comercio
                    </p>
                </div>
                <LogoutButton />
            </header>

            <section class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Beneficios activos
                    </p>
                    <p class="mt-2 text-3xl font-bold">
                        {{ stats.active_benefits }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Cupones generados
                    </p>
                    <p class="mt-2 text-3xl font-bold">
                        {{ stats.coupons_generated }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Cupones utilizados
                    </p>
                    <p class="mt-2 text-3xl font-bold text-primary">
                        {{ stats.coupons_used }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">Tasa de canje</p>
                    <p class="mt-2 text-3xl font-bold">
                        {{ stats.redemption_rate.toFixed(1) }}%
                    </p>
                </article>
            </section>

            <section class="rounded-lg bg-surface p-6 shadow">
                <h2 class="text-lg font-semibold text-foreground">
                    Estadísticas por período
                </h2>
                <table class="mt-3 min-w-full text-sm">
                    <thead class="text-left text-muted-foreground">
                        <tr>
                            <th class="py-2">Mes</th>
                            <th class="py-2">Canjes</th>
                            <th class="py-2">Ahorro otorgado</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y">
                        <tr v-for="month in stats.monthly" :key="month.month">
                            <td class="py-2">{{ month.month }}</td>
                            <td class="py-2">{{ month.coupons }}</td>
                            <td class="py-2">
                                {{ formatGuaranies(month.savings) }}
                            </td>
                        </tr>
                        <tr v-if="stats.monthly.length === 0">
                            <td
                                colspan="3"
                                class="py-4 text-center text-muted-foreground"
                            >
                                Sin canjes este mes.
                            </td>
                        </tr>
                    </tbody>
                </table>
            </section>

            <Link
                href="/merchant/coupons"
                class="block rounded-lg bg-surface p-6 shadow hover:shadow-md"
            >
                <h2 class="text-lg font-semibold text-foreground">
                    Validar cupones
                </h2>
                <p class="mt-1 text-sm text-muted-foreground">
                    Escaneá el QR o ingresá el código alfanumérico para
                    consultar y confirmar un canje.
                </p>
            </Link>
        </div>
    </main>
</template>
