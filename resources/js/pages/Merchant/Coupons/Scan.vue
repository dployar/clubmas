<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue';
import { Link, useForm } from '@inertiajs/vue3';
import CouponScanner from '../../../components/CouponScanner.vue';
import type { Merchant, MerchantBranch } from '../../../types/catalog';

defineProps<{
    merchant: Merchant;
    branches: MerchantBranch[];
}>();

const form = useForm({
    code: '',
    branch_id: '',
});

function detected(code: string) {
    form.code = code;
}

function submit() {
    form.post('/merchant/coupons/validate');
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-2xl space-y-4">
            <header class="flex items-center justify-between">
                <div>
                    <h1 class="text-2xl font-bold text-green-800">Validar cupón</h1>
                    <p class="text-sm text-gray-600">{{ merchant.name }}</p>
                </div>
                <Link href="/merchant" class="text-sm text-green-800 hover:underline">Inicio</Link>
            </header>

            <CouponScanner @detected="detected" />

            <form class="space-y-4 rounded-lg bg-white p-6 shadow" @submit.prevent="submit">
                <div>
                    <label for="code" class="block text-sm font-medium text-gray-700">Código del cupón</label>
                    <input id="code" v-model="form.code" type="text" autocomplete="off" placeholder="ABCD-EFGH-JKLM-NPQR"
                        class="mt-1 block w-full rounded border-gray-300 font-mono uppercase focus:border-green-700 focus:ring-green-700" />
                    <p v-if="form.errors.code" class="mt-1 text-sm text-red-600">{{ form.errors.code }}</p>
                </div>

                <div>
                    <label for="branch" class="block text-sm font-medium text-gray-700">Sucursal</label>
                    <select id="branch" v-model="form.branch_id"
                        class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700">
                        <option value="" disabled>Seleccioná una sucursal</option>
                        <option v-for="branch in branches" :key="branch.id" :value="branch.id">{{ branch.name }} · {{ branch.city }}</option>
                    </select>
                    <p v-if="form.errors.branch_id" class="mt-1 text-sm text-red-600">{{ form.errors.branch_id }}</p>
                </div>

                <button type="submit" :disabled="form.processing"
                    class="w-full rounded bg-green-800 px-4 py-2 text-white hover:bg-green-700 disabled:opacity-50">
                    Consultar cupón
                </button>
            </form>
        </div>
    </main>
</template>
