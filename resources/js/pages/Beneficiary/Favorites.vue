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
                    class="flex flex-col gap-2 rounded-2xl bg-surface px-[22px] py-5 shadow-[0_1px_3px_#00000066]">
                    <Link :href="`/app/benefits/${benefit.id}`" class="text-[19px] font-bold leading-snug hover:text-[#FBBF24]">
                        {{ benefit.title }}
                    </Link>
                    <p class="font-semibold">{{ benefit.merchant?.name }}</p>
                    <p class="line-clamp-2 text-sm text-[#A1A1AA]">{{ benefit.description }}</p>
                    <button type="button" class="mt-2 w-fit text-sm font-semibold text-[#F87171] hover:underline"
                        @click="remove(benefit.id)">
                        Quitar de favoritos
                    </button>
                </article>
            </div>
            <div v-else
                class="mt-2 flex flex-col items-center gap-2 rounded-2xl bg-surface px-8 py-16 text-center shadow-[0_1px_3px_#00000066]">
                <span class="mb-1 h-12 w-12 rounded-full border-2 border-[#A1A1AA]"></span>
                <b class="text-xl">Sin favoritos</b>
                <span class="text-sm text-[#A1A1AA]">Guardá beneficios desde el catálogo para encontrarlos acá.</span>
                <Link href="/app/benefits" class="cm-btn mt-3">Explorar beneficios</Link>
            </div>
        </div>
    </BeneficiaryLayout>
</template>
