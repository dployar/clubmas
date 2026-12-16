<script setup lang="ts">
import PortalLayout from '../../layouts/PortalLayout.vue'
import { Link } from '@inertiajs/vue3'
import { formatGuaranies } from '../../lib/format'

interface CategoryStat {
    name: string
    count: number
    savings: number
}

interface MonthlyStat {
    month: string
    coupons: number
    savings: number
}

interface BenefitStat {
    title: string
    count: number
    savings: number
}

interface OrganizationReport {
    enabled_members: number
    registered_members: number
    members_with_usage: number
    coupons_used: number
    repeat_users: number
    savings: number
    estimated_amount: number
    top_categories: CategoryStat[]
    top_benefits: BenefitStat[]
    monthly: MonthlyStat[]
}

defineProps<{
    organization: { trade_name: string }
    report: OrganizationReport
    from: string
    to: string
}>()

function formatGs(amount: number): string {
    return formatGuaranies(amount)
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-5xl space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 class="text-2xl font-bold text-primary">Informes</h1>
                    <p class="text-sm text-muted-foreground">
                        {{ organization.trade_name }}
                    </p>
                </div>
                <Link
                    href="/organization"
                    class="text-sm text-primary hover:underline"
                    >Volver al panel</Link
                >
            </div>

            <form
                method="get"
                action="/organization/reports"
                class="flex flex-wrap items-end gap-3 rounded-lg bg-surface p-4 shadow"
            >
                <label class="text-sm">
                    <span class="block font-medium text-foreground">Desde</span>
                    <input
                        name="from"
                        type="date"
                        :value="from"
                        class="mt-1 rounded border-border-interactive"
                    />
                </label>
                <label class="text-sm">
                    <span class="block font-medium text-foreground">Hasta</span>
                    <input
                        name="to"
                        type="date"
                        :value="to"
                        class="mt-1 rounded border-border-interactive"
                    />
                </label>
                <button
                    type="submit"
                    class="rounded bg-primary px-4 py-2 text-primary-foreground hover:bg-primary-hover"
                >
                    Filtrar
                </button>
            </form>

            <section class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Beneficiarios habilitados
                    </p>
                    <p class="mt-2 text-3xl font-bold">
                        {{ report.enabled_members }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">Registrados</p>
                    <p class="mt-2 text-3xl font-bold">
                        {{ report.registered_members }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Empleados que canjearon
                    </p>
                    <p class="mt-2 text-3xl font-bold">
                        {{ report.members_with_usage }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Ahorro verificable
                    </p>
                    <p class="mt-2 text-2xl font-bold text-primary">
                        {{ formatGs(report.savings) }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">Canjes</p>
                    <p class="mt-2 text-3xl font-bold">
                        {{ report.coupons_used }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">Uso repetido</p>
                    <p class="mt-2 text-3xl font-bold">
                        {{ report.repeat_users }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Importe estimado
                    </p>
                    <p class="mt-2 text-2xl font-bold text-primary">
                        {{ formatGs(report.estimated_amount) }}
                    </p>
                </article>
            </section>

            <section class="grid gap-4 lg:grid-cols-2">
                <div class="rounded-lg bg-surface p-6 shadow">
                    <h2 class="text-lg font-semibold text-foreground">
                        Categorías más utilizadas
                    </h2>
                    <table class="mt-3 min-w-full text-sm">
                        <thead class="text-left text-muted-foreground">
                            <tr>
                                <th class="py-2">Categoría</th>
                                <th class="py-2">Canjes</th>
                                <th class="py-2">Ahorro</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y">
                            <tr
                                v-for="category in report.top_categories"
                                :key="category.name"
                            >
                                <td class="py-2">{{ category.name }}</td>
                                <td class="py-2">{{ category.count }}</td>
                                <td class="py-2">
                                    {{ formatGs(category.savings) }}
                                </td>
                            </tr>
                            <tr v-if="report.top_categories.length === 0">
                                <td
                                    colspan="3"
                                    class="py-4 text-center text-muted-foreground"
                                >
                                    Sin canjes en el período.
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>

                <div class="rounded-lg bg-surface p-6 shadow">
                    <h2 class="text-lg font-semibold text-foreground">
                        Ofertas más usadas
                    </h2>
                    <table class="mt-3 min-w-full text-sm">
                        <thead class="text-left text-muted-foreground">
                            <tr>
                                <th class="py-2">Oferta</th>
                                <th class="py-2">Canjes</th>
                                <th class="py-2">Ahorro</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y">
                            <tr
                                v-for="benefit in report.top_benefits"
                                :key="benefit.title"
                            >
                                <td class="py-2">{{ benefit.title }}</td>
                                <td class="py-2">{{ benefit.count }}</td>
                                <td class="py-2">
                                    {{ formatGs(benefit.savings) }}
                                </td>
                            </tr>
                            <tr v-if="report.top_benefits.length === 0">
                                <td
                                    colspan="3"
                                    class="py-4 text-center text-muted-foreground"
                                >
                                    Sin canjes en el período.
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>

                <div class="rounded-lg bg-surface p-6 shadow">
                    <h2 class="text-lg font-semibold text-foreground">
                        Evolución mensual
                    </h2>
                    <table class="mt-3 min-w-full text-sm">
                        <thead class="text-left text-muted-foreground">
                            <tr>
                                <th class="py-2">Mes</th>
                                <th class="py-2">Canjes</th>
                                <th class="py-2">Ahorro</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y">
                            <tr
                                v-for="month in report.monthly"
                                :key="month.month"
                            >
                                <td class="py-2">{{ month.month }}</td>
                                <td class="py-2">{{ month.coupons }}</td>
                                <td class="py-2">
                                    {{ formatGs(month.savings) }}
                                </td>
                            </tr>
                            <tr v-if="report.monthly.length === 0">
                                <td
                                    colspan="3"
                                    class="py-4 text-center text-muted-foreground"
                                >
                                    Sin datos en el período.
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </section>
        </div>
    </main>
</template>
