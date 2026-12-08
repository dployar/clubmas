<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import BeneficiaryLayout from '../../layouts/Beneficiary.vue';
import Status from '../../components/Status.vue';
import type { Benefit } from '../../types/catalog';

defineProps<{
    benefits: Benefit[];
}>();

function remove(id: number) {
    router.delete(`/app/favoritos/${id}`, { preserveScroll: true });
}
</script>

<template>
    <BeneficiaryLayout>
        <main class="mx-auto max-w-6xl space-y-4 px-4 py-6 sm:px-6">
            <h1 class="text-2xl font-bold text-green-800">Favoritos</h1>

            <div v-if="benefits.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                <article v-for="benefit in benefits" :key="benefit.id" class="rounded-lg bg-white p-4 shadow">
                    <Link :href="`/app/beneficios/${benefit.id}`" class="font-semibold text-gray-900 hover:text-green-800">
                        {{ benefit.title }}
                    </Link>
                    <p class="mt-1 text-sm text-gray-600">{{ benefit.merchant?.name }}</p>
                    <p class="mt-1 line-clamp-2 text-sm text-gray-500">{{ benefit.description }}</p>
                    <button type="button" class="mt-3 text-sm text-red-700 hover:underline" @click="remove(benefit.id)">
                        Quitar de favoritos
                    </button>
                </article>
            </div>
            <Status v-else variant="empty" title="Sin favoritos" message="Guardá beneficios desde el catálogo para encontrarlos acá." />
        </main>
    </BeneficiaryLayout>
</template>
