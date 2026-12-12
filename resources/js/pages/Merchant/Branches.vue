<script setup lang="ts">
import PortalLayout from '../../layouts/PortalLayout.vue';
import { Link, router, useForm } from '@inertiajs/vue3';
import { reactive } from 'vue';

interface Branch {
    id: number;
    name: string;
    address: string;
    city: string;
    weekly_schedule: Record<string, string>;
}

const props = defineProps<{
    merchant: { name: string };
    branches: Branch[];
}>();

const form = useForm({
    name: '',
    address: '',
    city: '',
    weekly_schedule: '{"lunes":"08:00-18:00"}',
});

const edits = reactive<Record<number, { name: string; address: string; city: string; weekly_schedule: string }>>(
    Object.fromEntries(props.branches.map((branch) => [
        branch.id,
        {
            name: branch.name,
            address: branch.address,
            city: branch.city,
            weekly_schedule: JSON.stringify(branch.weekly_schedule ?? {}),
        },
    ])),
);

function createBranch() {
    form.post('/merchant/branches', {
        onSuccess: () => form.reset(),
    });
}

function updateBranch(id: number) {
    router.put(`/merchant/branches/${id}`, edits[id]);
}

function removeBranch(id: number) {
    router.delete(`/merchant/branches/${id}`);
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-4xl space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 class="text-2xl font-bold text-green-800">Sucursales</h1>
                    <p class="text-sm text-gray-600">{{ merchant.name }}</p>
                </div>
                <Link href="/merchant/profile" class="text-sm text-green-800 hover:underline">Volver al perfil</Link>
            </div>

            <section class="space-y-3">
                <form v-for="branch in branches" :key="branch.id" class="grid gap-3 rounded-lg bg-white p-5 shadow sm:grid-cols-2" @submit.prevent="updateBranch(branch.id)">
                    <label class="text-sm"><span class="font-medium text-gray-700">Nombre</span><input v-model="edits[branch.id].name" type="text" class="mt-1 w-full rounded border-gray-300" /></label>
                    <label class="text-sm"><span class="font-medium text-gray-700">Ciudad</span><input v-model="edits[branch.id].city" type="text" class="mt-1 w-full rounded border-gray-300" /></label>
                    <label class="text-sm sm:col-span-2"><span class="font-medium text-gray-700">Dirección</span><input v-model="edits[branch.id].address" type="text" class="mt-1 w-full rounded border-gray-300" /></label>
                    <label class="text-sm sm:col-span-2"><span class="font-medium text-gray-700">Horarios (JSON)</span><textarea v-model="edits[branch.id].weekly_schedule" rows="2" class="mt-1 w-full rounded border-gray-300 font-mono text-sm" /></label>
                    <div class="flex gap-3 sm:col-span-2">
                        <button type="submit" class="rounded bg-green-800 px-4 py-2 text-sm text-white">Guardar</button>
                        <button type="button" class="rounded border border-red-700 px-4 py-2 text-sm text-red-700" @click="removeBranch(branch.id)">Eliminar</button>
                    </div>
                </form>
                <p v-if="branches.length === 0" class="rounded-lg bg-white p-6 text-center text-sm text-gray-500 shadow">Sin sucursales.</p>
            </section>

            <form class="grid gap-3 rounded-lg bg-white p-6 shadow sm:grid-cols-2" @submit.prevent="createBranch">
                <h2 class="text-lg font-semibold text-gray-900 sm:col-span-2">Nueva sucursal</h2>
                <label class="text-sm"><span class="font-medium text-gray-700">Nombre</span><input v-model="form.name" type="text" class="mt-1 w-full rounded border-gray-300" /><span v-if="form.errors.name" class="text-red-600">{{ form.errors.name }}</span></label>
                <label class="text-sm"><span class="font-medium text-gray-700">Ciudad</span><input v-model="form.city" type="text" class="mt-1 w-full rounded border-gray-300" /><span v-if="form.errors.city" class="text-red-600">{{ form.errors.city }}</span></label>
                <label class="text-sm sm:col-span-2"><span class="font-medium text-gray-700">Dirección</span><input v-model="form.address" type="text" class="mt-1 w-full rounded border-gray-300" /><span v-if="form.errors.address" class="text-red-600">{{ form.errors.address }}</span></label>
                <label class="text-sm sm:col-span-2"><span class="font-medium text-gray-700">Horarios (JSON)</span><textarea v-model="form.weekly_schedule" rows="2" class="mt-1 w-full rounded border-gray-300 font-mono text-sm" /><span v-if="form.errors.weekly_schedule" class="text-red-600">{{ form.errors.weekly_schedule }}</span></label>
                <button type="submit" :disabled="form.processing" class="rounded bg-green-800 px-5 py-3 font-medium text-white sm:col-span-2">Agregar sucursal</button>
            </form>
        </div>
    </main>
</template>
