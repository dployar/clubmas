<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import BeneficiaryLayout from '../../layouts/Beneficiary.vue';
import type { Benefit } from '../../types/catalog';

defineProps<{
    benefits: Benefit[];
}>();

function remove(id: number) {
    router.delete(`/app/favorites/${id}`, { preserveScroll: true });
}
</script>

<template>
    <BeneficiaryLayout>
        <div class="flex flex-col gap-7 pb-24 lg:pb-0">
            <h1 class="text-[32px] font-bold leading-tight">Favoritos</h1>

            <div v-if="benefits.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                <article v-for="benefit in benefits" :key="benefit.id"
                    class="flex flex-col gap-2 rounded-2xl bg-white px-[22px] py-5 shadow-[0_1px_3px_#1018281a]">
                    <Link :href="`/app/benefits/${benefit.id}`" class="text-[19px] font-bold leading-snug hover:text-[#9A3412]">
                        {{ benefit.title }}
                    </Link>
                    <p class="font-semibold">{{ benefit.merchant?.name }}</p>
                    <p class="line-clamp-2 text-sm text-[#475467]">{{ benefit.description }}</p>
                    <button type="button" class="mt-2 w-fit text-sm font-semibold text-[#B42318] hover:underline"
                        @click="remove(benefit.id)">
                        Quitar de favoritos
                    </button>
                </article>
            </div>
            <div v-else
                class="mt-2 flex flex-col items-center gap-2 rounded-2xl bg-white px-8 py-16 text-center shadow-[0_1px_3px_#1018281a]">
                <span class="mb-1 h-12 w-12 rounded-full border-2 border-[#98A2B3]"></span>
                <b class="text-xl">Sin favoritos</b>
                <span class="text-sm text-[#475467]">Guardá beneficios desde el catálogo para encontrarlos acá.</span>
                <Link href="/app/benefits" class="cm-btn mt-3">Explorar beneficios</Link>
            </div>
        </div>
    </BeneficiaryLayout>
</template>
