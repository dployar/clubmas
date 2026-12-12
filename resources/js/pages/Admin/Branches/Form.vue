<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue';
import { useForm } from '@inertiajs/vue3';

interface Branch {
    id: number;
    name: string;
    address: string;
    city: string;
}

const props = defineProps<{
    merchant: { id: number; name: string };
    branch?: Branch | null;
}>();

const form = useForm({
    name: props.branch?.name ?? '',
    address: props.branch?.address ?? '',
    city: props.branch?.city ?? '',
    weekly_schedule: '',
});

function submit() {
    if (props.branch) {
        form.put(`/admin/merchants/${props.merchant.id}/branches/${props.branch.id}`);
    } else {
        form.post(`/admin/merchants/${props.merchant.id}/branches`);
    }
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <form class="space-y-4 bg-white shadow rounded-lg p-6" @submit.prevent="submit">
        <h2 class="text-lg font-semibold text-gray-900">
            {{ branch ? 'Editar sucursal' : 'Nueva sucursal' }} de {{ merchant.name }}
        </h2>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
                <label for="branch-name" class="block text-sm font-medium text-gray-700">Nombre</label>
                <input id="branch-name" v-model="form.name" type="text" required
                    class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                <p v-if="form.errors.name" class="mt-1 text-sm text-red-600">{{ form.errors.name }}</p>
            </div>
            <div>
                <label for="branch-city" class="block text-sm font-medium text-gray-700">Ciudad</label>
                <input id="branch-city" v-model="form.city" type="text" required
                    class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                <p v-if="form.errors.city" class="mt-1 text-sm text-red-600">{{ form.errors.city }}</p>
            </div>
            <div class="sm:col-span-2">
                <label for="branch-address" class="block text-sm font-medium text-gray-700">Dirección</label>
                <input id="branch-address" v-model="form.address" type="text" required
                    class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                <p v-if="form.errors.address" class="mt-1 text-sm text-red-600">{{ form.errors.address }}</p>
            </div>
            <div class="sm:col-span-2">
                <label for="branch-schedule" class="block text-sm font-medium text-gray-700">Horario semanal (JSON)</label>
                <input id="branch-schedule" v-model="form.weekly_schedule" type="text" placeholder='{"lunes":"08:00-18:00"}'
                    class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                <p v-if="form.errors.weekly_schedule" class="mt-1 text-sm text-red-600">{{ form.errors.weekly_schedule }}</p>
            </div>
        </div>

        <button type="submit" :disabled="form.processing"
            class="bg-green-800 hover:bg-green-700 disabled:opacity-50 text-white px-4 py-2 rounded">
            Guardar sucursal
        </button>
    </form>
</template>
