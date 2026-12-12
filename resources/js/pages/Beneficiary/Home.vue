<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import BeneficiaryLayout from '../../layouts/Beneficiary.vue';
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
        <div class="flex flex-col gap-7 pb-24 lg:pb-0">
            <header class="flex flex-col gap-4 rounded-[20px] bg-[#101828] px-6 py-6 text-white sm:px-8 sm:py-7">
                <div>
                    <p class="text-sm text-[#CBD5E1]">Hola de nuevo</p>
                    <h1 class="mt-0.5 text-[26px] font-bold leading-tight sm:text-[28px]">{{ user.name }}</h1>
                    <p class="mt-1.5 text-sm font-semibold text-[#FF8A6B]">
                        Membresía {{ membership.status === 'active' ? 'activa' : membership.status }}
                        <template v-if="membership.organization"> · {{ membership.organization.trade_name }}</template>
                    </p>
                </div>
                <form action="/app/benefits" method="get" class="flex flex-col gap-3 sm:flex-row">
                    <input name="q" type="search" placeholder="¿Qué beneficio buscás?"
                        class="min-w-0 flex-1 rounded-[10px] border-0 bg-white px-[18px] py-3.5 text-[15px] text-[#475467] placeholder:text-[#98A2B3]" />
                    <button type="submit" class="rounded-full bg-[#FF8A6B] px-7 py-3.5 font-semibold text-[#101828]">
                        Buscar
                    </button>
                </form>
            </header>

            <section class="flex flex-col gap-3.5">
                <h2 class="text-xl font-bold">Categorías</h2>
                <div class="flex flex-wrap items-center gap-2.5">
                    <Link v-for="category in categories" :key="category.id" :href="`/app/benefits?category=${category.id}`"
                        class="whitespace-nowrap rounded-full border-[1.5px] border-[#D0D5DD] bg-white px-[18px] py-[9px] text-sm font-medium text-[#101828] hover:border-[#101828]">
                        {{ category.name }}
                    </Link>
                </div>
            </section>

            <section class="flex flex-col gap-3">
                <div class="flex items-center justify-between">
                    <h2 class="text-xl font-bold">Beneficios destacados</h2>
                    <Link href="/app/benefits" class="text-sm font-semibold text-[#9A3412]">Ver todos</Link>
                </div>
                <div v-if="featured.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    <Link v-for="benefit in featured" :key="benefit.id" :href="`/app/benefits/${benefit.id}`"
                        class="flex flex-col gap-2 rounded-2xl bg-white px-[22px] py-5 shadow-[0_1px_3px_#1018281a] transition hover:shadow-md">
                        <p class="text-xs font-bold uppercase tracking-[0.06em] text-[#9A3412]">
                            {{ benefit.category?.name || 'Beneficio' }}
                        </p>
                        <h3 class="text-[19px] font-bold">{{ benefit.title }}</h3>
                        <p class="line-clamp-2 text-sm text-[#475467]">{{ benefit.description }}</p>
                        <p class="mt-1 font-semibold">{{ benefit.merchant?.name }}</p>
                    </Link>
                </div>
                <div v-else class="flex flex-col items-center gap-2 rounded-2xl bg-white px-6 py-8 text-center shadow-[0_1px_3px_#1018281a]">
                    <span class="h-9 w-9 rounded-full border-2 border-[#98A2B3]"></span>
                    <b class="text-base">Todavía no hay destacados</b>
                    <span class="text-sm text-[#475467]">Explorá el catálogo completo.</span>
                </div>
            </section>

            <section class="flex flex-col gap-3">
                <h2 class="text-xl font-bold">Comercios aliados</h2>
                <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    <Link v-for="merchant in merchants" :key="merchant.id" :href="`/app/merchants/${merchant.id}`"
                        class="flex flex-col gap-1.5 rounded-2xl bg-white px-[22px] py-5 shadow-[0_1px_3px_#1018281a] transition hover:shadow-md">
                        <p class="text-[17px] font-bold">{{ merchant.name }}</p>
                        <p class="line-clamp-2 text-sm text-[#475467]">{{ merchant.description }}</p>
                    </Link>
                </div>
            </section>

            <section class="flex flex-col gap-3">
                <h2 class="text-xl font-bold">Nuevas promociones</h2>
                <div v-if="latest.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    <Link v-for="benefit in latest" :key="benefit.id" :href="`/app/benefits/${benefit.id}`"
                        class="flex flex-col gap-1.5 rounded-2xl bg-white px-[22px] py-5 shadow-[0_1px_3px_#1018281a] transition hover:shadow-md">
                        <h3 class="text-[17px] font-bold">{{ benefit.title }}</h3>
                        <p class="text-sm text-[#475467]">{{ benefit.merchant?.name }}</p>
                    </Link>
                </div>
                <div v-else class="flex flex-col items-center gap-2 rounded-2xl bg-white px-6 py-8 text-center shadow-[0_1px_3px_#1018281a]">
                    <span class="h-9 w-9 rounded-full border-2 border-[#98A2B3]"></span>
                    <b class="text-base">Sin novedades</b>
                    <span class="text-sm text-[#475467]">Volvé pronto para ver nuevas promociones.</span>
                </div>
            </section>
        </div>
    </BeneficiaryLayout>
</template>
