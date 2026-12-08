<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import BeneficiaryLayout from '../../../layouts/Beneficiary.vue';
import Status from '../../../components/Status.vue';
import type { Benefit, Merchant, MerchantBranch } from '../../../types/catalog';

defineProps<{
    merchant: Merchant;
    branches: MerchantBranch[];
    benefits: Benefit[];
}>();
</script>

<template>
    <BeneficiaryLayout>
        <main class="mx-auto max-w-4xl space-y-4 px-4 py-6 sm:px-6">
            <Link href="/app/beneficios" class="text-sm text-green-800 hover:underline">← Volver al catálogo</Link>

            <header class="rounded-lg bg-white p-6 shadow">
                <div class="flex items-center gap-4">
                    <img v-if="merchant.logo_path" :src="`/storage/${merchant.logo_path}`" :alt="merchant.name" class="h-16 w-16 rounded object-cover" />
                    <div v-else class="flex h-16 w-16 items-center justify-center rounded bg-green-100 text-2xl text-green-800">
                        {{ merchant.name.charAt(0) }}
                    </div>
                    <div>
                        <h1 class="text-2xl font-bold text-gray-900">{{ merchant.name }}</h1>
                        <p class="text-sm text-gray-600">{{ merchant.description }}</p>
                    </div>
                </div>

                <dl class="mt-4 grid gap-2 text-sm sm:grid-cols-2">
                    <div v-if="merchant.contact_phone"><dt class="inline text-gray-500">Teléfono: </dt><dd class="inline">{{ merchant.contact_phone }}</dd></div>
                    <div v-if="merchant.contact_email"><dt class="inline text-gray-500">Correo: </dt><dd class="inline">{{ merchant.contact_email }}</dd></div>
                </dl>
            </header>

            <section class="rounded-lg bg-white p-6 shadow">
                <h2 class="text-lg font-semibold text-gray-900">Sucursales</h2>
                <ul v-if="branches.length" class="mt-3 divide-y">
                    <li v-for="branch in branches" :key="branch.id" class="py-3">
                        <p class="font-medium text-gray-900">{{ branch.name }}</p>
                        <p class="text-sm text-gray-600">{{ branch.address }} · {{ branch.city }}</p>
                        <p v-for="(hours, day) in branch.weekly_schedule" :key="day" class="text-xs text-gray-500">{{ day }}: {{ hours }}</p>
                    </li>
                </ul>
                <p v-else class="mt-2 text-sm text-gray-500">Sin sucursales informadas.</p>
            </section>

            <section class="rounded-lg bg-white p-6 shadow">
                <h2 class="text-lg font-semibold text-gray-900">Beneficios disponibles</h2>
                <div v-if="benefits.length" class="mt-3 grid gap-3 sm:grid-cols-2">
                    <Link v-for="benefit in benefits" :key="benefit.id" :href="`/app/beneficios/${benefit.id}`"
                        class="rounded border p-4 hover:border-green-700">
                        <p class="font-medium text-gray-900">{{ benefit.title }}</p>
                        <p class="mt-1 line-clamp-2 text-sm text-gray-600">{{ benefit.description }}</p>
                    </Link>
                </div>
                <Status v-else variant="empty" title="Sin beneficios por ahora" />
            </section>
        </main>
    </BeneficiaryLayout>
</template>
