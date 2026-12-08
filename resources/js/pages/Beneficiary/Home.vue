<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import BeneficiaryLayout from '../../layouts/Beneficiary.vue';
import Status from '../../components/Status.vue';
import type { Benefit, Category, Membership, Merchant, BeneficiaryUser } from '../../types/catalog';

defineProps<{
    user: BeneficiaryUser;
    membership: Membership;
    categories: Category[];
    merchants: Merchant[];
    featured: Benefit[];
    latest: Benefit[];
}>();
</script>

<template>
    <BeneficiaryLayout>
        <main class="mx-auto max-w-6xl space-y-6 px-4 py-6 sm:px-6">
            <section class="rounded-xl bg-green-800 p-6 text-white">
                <p class="text-sm text-green-100">Hola de nuevo</p>
                <h1 class="text-2xl font-bold">{{ user.name }}</h1>
                <p class="mt-2 text-sm text-green-100">
                    Membresía {{ membership.status === 'active' ? 'activa' : membership.status }}
                    <template v-if="membership.organization"> · {{ membership.organization.trade_name }}</template>
                </p>
                <form action="/app/beneficios" method="get" class="mt-4 flex gap-2">
                    <input name="q" type="search" placeholder="¿Qué beneficio buscás?"
                        class="min-w-0 flex-1 rounded-lg border-0 px-4 py-2 text-gray-900 placeholder:text-gray-400" />
                    <button type="submit" class="rounded-lg bg-white px-4 py-2 font-medium text-green-800">Buscar</button>
                </form>
            </section>

            <section>
                <h2 class="mb-3 text-lg font-semibold text-gray-900">Categorías</h2>
                <div class="flex gap-2 overflow-x-auto pb-1">
                    <Link v-for="category in categories" :key="category.id" :href="`/app/beneficios?categoria=${category.id}`"
                        class="whitespace-nowrap rounded-full border bg-white px-4 py-2 text-sm text-gray-700 hover:border-green-700 hover:text-green-800">
                        {{ category.name }}
                    </Link>
                </div>
            </section>

            <section>
                <div class="mb-3 flex items-center justify-between">
                    <h2 class="text-lg font-semibold text-gray-900">Beneficios destacados</h2>
                    <Link href="/app/beneficios" class="text-sm text-green-800 hover:underline">Ver todos</Link>
                </div>
                <div v-if="featured.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    <Link v-for="benefit in featured" :key="benefit.id" :href="`/app/beneficios/${benefit.id}`"
                        class="rounded-lg bg-white p-4 shadow hover:shadow-md">
                        <p class="text-xs uppercase tracking-wide text-green-700">{{ benefit.category?.name || 'Beneficio' }}</p>
                        <h3 class="mt-1 font-semibold text-gray-900">{{ benefit.title }}</h3>
                        <p class="mt-1 line-clamp-2 text-sm text-gray-600">{{ benefit.description }}</p>
                        <p class="mt-2 text-sm font-medium text-gray-800">{{ benefit.merchant?.name }}</p>
                    </Link>
                </div>
                <Status v-else variant="empty" title="Todavía no hay destacados" message="Explorá el catálogo completo." />
            </section>

            <section>
                <h2 class="mb-3 text-lg font-semibold text-gray-900">Comercios aliados</h2>
                <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                    <Link v-for="merchant in merchants" :key="merchant.id" :href="`/app/comercios/${merchant.id}`"
                        class="rounded-lg bg-white p-4 shadow hover:shadow-md">
                        <p class="font-medium text-gray-900">{{ merchant.name }}</p>
                        <p class="mt-1 line-clamp-2 text-sm text-gray-600">{{ merchant.description }}</p>
                    </Link>
                </div>
            </section>

            <section>
                <h2 class="mb-3 text-lg font-semibold text-gray-900">Nuevas promociones</h2>
                <div v-if="latest.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    <Link v-for="benefit in latest" :key="benefit.id" :href="`/app/beneficios/${benefit.id}`"
                        class="rounded-lg bg-white p-4 shadow hover:shadow-md">
                        <h3 class="font-semibold text-gray-900">{{ benefit.title }}</h3>
                        <p class="mt-1 text-sm text-gray-600">{{ benefit.merchant?.name }}</p>
                    </Link>
                </div>
                <Status v-else variant="empty" title="Sin novedades" message="Volvé pronto para ver nuevas promociones." />
            </section>
        </main>
    </BeneficiaryLayout>
</template>
