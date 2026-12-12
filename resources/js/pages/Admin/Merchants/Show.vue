<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue';
import { Link, router, useForm } from '@inertiajs/vue3';

interface Branch {
    id: number;
    name: string;
    address: string;
    city: string;
}

interface AssignedUser {
    user_id: number;
    name: string;
    email: string;
    role: string;
}

const props = defineProps<{
    merchant: {
        id: number;
        name: string;
        slug: string;
        description: string;
        status: string;
        contact_phone: string | null;
        contact_email: string | null;
    };
    branches: Branch[];
    users: AssignedUser[];
}>();

const branchForm = useForm({
    name: '',
    address: '',
    city: '',
    weekly_schedule: '',
});

const userForm = useForm({
    email: '',
    role: 'merchant_operator',
});

function addBranch() {
    branchForm.post(`/admin/merchants/${props.merchant.id}/branches`, {
        preserveScroll: true,
        onSuccess: () => branchForm.reset(),
    });
}

function assignUser() {
    userForm.post(`/admin/merchants/${props.merchant.id}/users`, {
        preserveScroll: true,
        onSuccess: () => userForm.reset('email'),
    });
}

function removeBranch(branch: Branch) {
    if (confirm(`¿Eliminar la sucursal ${branch.name}?`)) {
        router.delete(`/admin/merchants/${props.merchant.id}/branches/${branch.id}`, { preserveScroll: true });
    }
}

function removeUser(user: AssignedUser) {
    if (confirm(`¿Quitar el acceso de ${user.name}?`)) {
        router.delete(`/admin/merchants/${props.merchant.id}/users/${user.user_id}`, { preserveScroll: true });
    }
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-4xl mx-auto space-y-6">
            <div class="flex items-center justify-between">
                <div>
                    <h1 class="text-2xl font-bold text-green-800">{{ merchant.name }}</h1>
                    <p class="text-sm text-gray-500">{{ merchant.slug }} · {{ merchant.status === 'active' ? 'Activo' : 'Inactivo' }}</p>
                </div>
                <div class="flex gap-3 text-sm">
                    <Link :href="`/admin/merchants/${merchant.id}/edit`" class="text-green-800 hover:underline">Editar</Link>
                    <Link href="/admin/merchants" class="text-gray-600 hover:underline">Volver</Link>
                </div>
            </div>

            <section class="bg-white shadow rounded-lg p-6">
                <h2 class="text-lg font-semibold text-gray-900">Datos del comercio</h2>
                <p class="mt-2 text-sm text-gray-600">{{ merchant.description }}</p>
                <p class="mt-1 text-sm text-gray-500">
                    {{ merchant.contact_phone || 'Sin teléfono' }} · {{ merchant.contact_email || 'Sin correo' }}
                </p>
            </section>

            <section class="bg-white shadow rounded-lg p-6">
                <h2 class="text-lg font-semibold text-gray-900">Sucursales</h2>

                <ul class="mt-3 divide-y divide-gray-100 text-sm">
                    <li v-for="branch in branches" :key="branch.id" class="flex items-center justify-between py-2">
                        <span>{{ branch.name }} — {{ branch.address }}, {{ branch.city }}</span>
                        <button type="button" class="text-red-600 hover:underline" @click="removeBranch(branch)">Eliminar</button>
                    </li>
                    <li v-if="branches.length === 0" class="py-2 text-gray-500">Sin sucursales.</li>
                </ul>

                <form class="mt-4 grid grid-cols-1 sm:grid-cols-2 gap-3" @submit.prevent="addBranch">
                    <input v-model="branchForm.name" type="text" placeholder="Nombre" required
                        class="rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                    <input v-model="branchForm.city" type="text" placeholder="Ciudad" required
                        class="rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                    <input v-model="branchForm.address" type="text" placeholder="Dirección" required
                        class="sm:col-span-2 rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                    <input v-model="branchForm.weekly_schedule" type="text" placeholder='Horario JSON, ej. {"lunes":"08:00-18:00"}'
                        class="sm:col-span-2 rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                    <p v-if="branchForm.errors.weekly_schedule" class="sm:col-span-2 text-sm text-red-600">
                        {{ branchForm.errors.weekly_schedule }}
                    </p>
                    <button type="submit" :disabled="branchForm.processing"
                        class="sm:col-span-2 justify-self-start bg-green-800 hover:bg-green-700 disabled:opacity-50 text-white px-4 py-2 rounded">
                        Agregar sucursal
                    </button>
                </form>
            </section>

            <section class="bg-white shadow rounded-lg p-6">
                <h2 class="text-lg font-semibold text-gray-900">Usuarios del comercio</h2>

                <ul class="mt-3 divide-y divide-gray-100 text-sm">
                    <li v-for="user in users" :key="user.user_id" class="flex items-center justify-between py-2">
                        <span>{{ user.name }} ({{ user.email }}) — {{ user.role }}</span>
                        <button type="button" class="text-red-600 hover:underline" @click="removeUser(user)">Quitar</button>
                    </li>
                    <li v-if="users.length === 0" class="py-2 text-gray-500">Sin usuarios asignados.</li>
                </ul>

                <form class="mt-4 flex flex-col sm:flex-row gap-3" @submit.prevent="assignUser">
                    <input v-model="userForm.email" type="email" placeholder="Correo del usuario" required
                        class="flex-1 rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                    <select v-model="userForm.role"
                        class="rounded border-gray-300 focus:border-green-700 focus:ring-green-700">
                        <option value="merchant_admin">Administrador</option>
                        <option value="merchant_operator">Operador</option>
                    </select>
                    <button type="submit" :disabled="userForm.processing"
                        class="bg-green-800 hover:bg-green-700 disabled:opacity-50 text-white px-4 py-2 rounded">
                        Asignar
                    </button>
                    <p v-if="userForm.errors.email" class="text-sm text-red-600">{{ userForm.errors.email }}</p>
                </form>
            </section>
        </div>
    </main>
</template>
