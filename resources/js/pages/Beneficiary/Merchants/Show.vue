<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import BeneficiaryLayout from '../../../layouts/Beneficiary.vue'
import Status from '../../../components/Status.vue'
import { formatScheduleSegments } from '../../../lib/schedule'
import type { Benefit, Merchant, MerchantBranch } from '../../../types/catalog'

defineProps<{
    merchant: Merchant
    branches: MerchantBranch[]
    benefits: Benefit[]
}>()
</script>

<template>
    <BeneficiaryLayout>
        <main class="mx-auto max-w-4xl space-y-4 px-4 py-6 sm:px-6">
            <Link
                href="/app/benefits"
                class="text-sm text-primary hover:underline"
                >← Volver al catálogo</Link
            >

            <header class="rounded-lg bg-surface p-6 shadow">
                <div class="flex items-center gap-4">
                    <img
                        v-if="merchant.logo_path"
                        :src="`/storage/${merchant.logo_path}`"
                        :alt="merchant.name"
                        class="h-16 w-16 rounded object-cover"
                    />
                    <div
                        v-else
                        class="flex h-16 w-16 items-center justify-center rounded bg-brand-primary/20 text-2xl text-primary"
                    >
                        {{ merchant.name.charAt(0) }}
                    </div>
                    <div>
                        <h1 class="text-2xl font-bold text-foreground">
                            {{ merchant.name }}
                        </h1>
                        <p class="text-sm text-muted-foreground">
                            {{ merchant.description }}
                        </p>
                    </div>
                </div>

                <dl class="mt-4 grid gap-2 text-sm sm:grid-cols-2">
                    <div v-if="merchant.contact_phone">
                        <dt class="inline text-muted-foreground">Teléfono:</dt>
                        <dd class="inline">{{ merchant.contact_phone }}</dd>
                    </div>
                    <div v-if="merchant.contact_email">
                        <dt class="inline text-muted-foreground">Correo:</dt>
                        <dd class="inline">{{ merchant.contact_email }}</dd>
                    </div>
                </dl>
            </header>

            <section class="rounded-lg bg-surface p-6 shadow">
                <h2 class="text-lg font-semibold text-foreground">
                    Sucursales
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

            <section class="rounded-lg bg-surface p-6 shadow">
                <h2 class="text-lg font-semibold text-foreground">
                    Beneficios disponibles
                </h2>
                <div
                    v-if="benefits.length"
                    class="mt-3 grid gap-3 sm:grid-cols-2"
                >
                    <Link
                        v-for="benefit in benefits"
                        :key="benefit.id"
                        :href="`/app/benefits/${benefit.id}`"
                        class="rounded border p-4 hover:border-primary"
                    >
                        <p class="font-medium text-foreground">
                            {{ benefit.title }}
                        </p>
                        <p
                            class="mt-1 line-clamp-2 text-sm text-muted-foreground"
                        >
                            {{ benefit.description }}
                        </p>
                    </Link>
                </div>
                <Status
                    v-else
                    variant="empty"
                    title="Sin beneficios por ahora"
                />
            </section>
        </main>
    </BeneficiaryLayout>
</template>
