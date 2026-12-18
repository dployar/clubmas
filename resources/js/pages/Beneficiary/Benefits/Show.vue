<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3'
import BeneficiaryLayout from '../../../layouts/Beneficiary.vue'
import { formatAsuncionDate, formatGuaranies } from '../../../lib/format'
import { benefitTypeLabel } from '../../../lib/labels'
import { formatScheduleSegments } from '../../../lib/schedule'
import type { Benefit, MerchantBranch } from '../../../types/catalog'

const props = defineProps<{
    benefit: Benefit
    branches: MerchantBranch[]
    isFavorite: boolean
}>()

function toggleFavorite() {
    if (props.isFavorite) {
        router.delete(`/app/favorites/${props.benefit.id}`, {
            preserveScroll: true,
        })
        return
    }
    router.post(
        `/app/favorites/${props.benefit.id}`,
        {},
        { preserveScroll: true },
    )
}

function obtain() {
    router.post(`/app/benefits/${props.benefit.id}/claim`)
}
</script>

<template>
    <BeneficiaryLayout>
        <main class="mx-auto max-w-4xl space-y-4 px-4 py-6 sm:px-6">
            <Link
                href="/app/benefits"
                class="text-sm text-primary hover:underline"
                >← Volver al catálogo</Link
            >

            <article class="rounded-lg bg-surface p-6 shadow">
                <div class="flex flex-wrap items-start justify-between gap-3">
                    <div>
                        <p class="text-xs uppercase tracking-wide text-primary">
                            {{ benefit.category?.name || 'Beneficio' }}
                        </p>
                        <h1 class="mt-1 text-2xl font-bold text-foreground">
                            {{ benefit.title }}
                        </h1>
                        <Link
                            v-if="benefit.merchant"
                            :href="`/app/merchants/${benefit.merchant.id}`"
                            class="text-sm font-medium text-primary hover:underline"
                        >
                            {{ benefit.merchant.name }}
                        </Link>
                    </div>
                    <button
                        type="button"
                        class="rounded-full border px-4 py-2 text-sm hover:border-primary"
                        :class="
                            isFavorite
                                ? 'border-primary text-primary'
                                : 'text-muted-foreground'
                        "
                        @click="toggleFavorite"
                    >
                        {{ isFavorite ? '♥ Guardado' : '♡ Guardar' }}
                    </button>
                </div>

                <p class="mt-4 whitespace-pre-line text-foreground">
                    {{ benefit.description }}
                </p>

                <dl class="mt-6 grid gap-4 sm:grid-cols-2">
                    <div>
                        <dt class="text-xs uppercase text-muted-foreground">
                            Tipo
                        </dt>
                        <dd class="font-medium text-foreground">
                            {{ benefitTypeLabel(benefit.type) }}
                        </dd>
                    </div>
                    <div v-if="benefit.regular_price != null">
                        <dt class="text-xs uppercase text-muted-foreground">
                            Precio habitual
                        </dt>
                        <dd class="font-medium text-foreground">
                            {{ formatGuaranies(benefit.regular_price) }}
                        </dd>
                    </div>
                    <div v-if="benefit.preferred_price != null">
                        <dt class="text-xs uppercase text-muted-foreground">
                            Precio preferencial
                        </dt>
                        <dd class="font-medium text-primary">
                            {{ formatGuaranies(benefit.preferred_price) }}
                        </dd>
                    </div>
                    <div v-if="benefit.discount_value != null">
                        <dt class="text-xs uppercase text-muted-foreground">
                            Descuento
                        </dt>
                        <dd class="font-medium text-foreground">
                            {{
                                benefit.type === 'percentage'
                                    ? `${benefit.discount_value}%`
                                    : formatGuaranies(benefit.discount_value)
                            }}
                        </dd>
                    </div>
                    <div>
                        <dt class="text-xs uppercase text-muted-foreground">
                            Vigencia
                        </dt>
                        <dd class="font-medium text-foreground">
                            {{ formatAsuncionDate(benefit.starts_at) }} —
                            {{ formatAsuncionDate(benefit.ends_at) }}
                        </dd>
                    </div>
                </dl>

                <section class="mt-6">
                    <h2 class="font-semibold text-foreground">Condiciones</h2>
                    <p class="mt-1 whitespace-pre-line text-sm text-foreground">
                        {{ benefit.conditions }}
                    </p>
                </section>

                <button
                    type="button"
                    class="mt-6 w-full rounded bg-primary px-4 py-3 font-medium text-primary-foreground hover:bg-primary-hover sm:w-auto"
                    @click="obtain"
                >
                    Obtener beneficio
                </button>
            </article>

            <section class="rounded-lg bg-surface p-6 shadow">
                <h2 class="text-lg font-semibold text-foreground">
                    Sucursales participantes
                </h2>
                <ul v-if="branches.length" class="mt-3 divide-y">
                    <li
                        v-for="branch in branches"
                        :key="branch.id"
                        class="py-3"
                    >
                        <p class="font-medium text-foreground">
                            {{ branch.name }}
                        </p>
                        <p class="text-sm text-muted-foreground">
                            {{ branch.address }} · {{ branch.city }}
                        </p>
                        <p
                            v-for="segment in formatScheduleSegments(
                                branch.weekly_schedule,
                            )"
                            :key="segment.label"
                            class="text-xs text-muted-foreground"
                        >
                            {{ segment.label }}: {{ segment.hours }}
                        </p>
                        <p
                            v-if="
                                formatScheduleSegments(branch.weekly_schedule)
                                    .length === 0
                            "
                            class="text-xs text-muted-foreground"
                        >
                            Horario no definido
                        </p>
                    </li>
                </ul>
                <p v-else class="mt-2 text-sm text-muted-foreground">
                    Sin sucursales informadas.
                </p>
            </section>
        </main>
    </BeneficiaryLayout>
</template>
