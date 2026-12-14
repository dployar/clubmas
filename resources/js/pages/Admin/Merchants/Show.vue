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
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-4xl mx-auto space-y-6">
            <div class="flex items-center justify-between">
                <div>
                    <h1 class="text-2xl font-bold text-brand-light">{{ merchant.name }}</h1>
                    <p class="text-sm text-muted">{{ merchant.slug }} · {{ merchant.status === 'active' ? 'Activo' : 'Inactivo' }}</p>
                </div>
                <div class="flex gap-3 text-sm">
                    <Link :href="`/admin/merchants/${merchant.id}/edit`" class="text-brand-light hover:underline">Editar</Link>
                    <Link href="/admin/merchants" class="text-muted hover:underline">Volver</Link>
                </div>
            </div>

            <section class="bg-surface shadow rounded-lg p-6">
                <h2 class="text-lg font-semibold text-text">Datos del comercio</h2>
                <p class="mt-2 text-sm text-muted">{{ merchant.description }}</p>
                <p class="mt-1 text-sm text-muted">
                    {{ merchant.contact_phone || 'Sin teléfono' }} · {{ merchant.contact_email || 'Sin correo' }}
                </p>
            </section>

            <section class="bg-surface shadow rounded-lg p-6">
                <h2 class="text-lg font-semibold text-text">Sucursales</h2>

                <ul class="mt-3 divide-y divide-border text-sm">
                    <li v-for="branch in branches" :key="branch.id" class="flex items-center justify-between py-2">
                        <span>{{ branch.name }} — {{ branch.address }}, {{ branch.city }}</span>
                        <button type="button" class="text-danger hover:underline" @click="removeBranch(branch)">Eliminar</button>
                    </li>
                    <li v-if="branches.length === 0" class="py-2 text-muted">Sin sucursales.</li>
                </ul>

                <form class="mt-4 grid grid-cols-1 sm:grid-cols-2 gap-3" @submit.prevent="addBranch">
                    <input v-model="branchForm.name" type="text" placeholder="Nombre" required
                        class="rounded border-border-strong focus:border-brand-light focus:ring-brand-light" />
                    <input v-model="branchForm.city" type="text" placeholder="Ciudad" required
                        class="rounded border-border-strong focus:border-brand-light focus:ring-brand-light" />
                    <input v-model="branchForm.address" type="text" placeholder="Dirección" required
                        class="sm:col-span-2 rounded border-border-strong focus:border-brand-light focus:ring-brand-light" />
                    <input v-model="branchForm.weekly_schedule" type="text" placeholder='Horario JSON, ej. {"lunes":"08:00-18:00"}'
                        class="sm:col-span-2 rounded border-border-strong focus:border-brand-light focus:ring-brand-light" />
                    <p v-if="branchForm.errors.weekly_schedule" class="sm:col-span-2 text-sm text-danger">
                        {{ branchForm.errors.weekly_schedule }}
                    </p>
                    <button type="submit" :disabled="branchForm.processing"
                        class="sm:col-span-2 justify-self-start bg-brand hover:bg-brand-hover disabled:opacity-50 text-on-brand px-4 py-2 rounded">
                        Agregar sucursal
                    </button>
                </form>
            </section>

            <section class="bg-surface shadow rounded-lg p-6">
                <h2 class="text-lg font-semibold text-text">Usuarios del comercio</h2>

                <ul class="mt-3 divide-y divide-border text-sm">
                    <li v-for="user in users" :key="user.user_id" class="flex items-center justify-between py-2">
                        <span>{{ user.name }} ({{ user.email }}) — {{ user.role }}</span>
                        <button type="button" class="text-danger hover:underline" @click="removeUser(user)">Quitar</button>
                    </li>
                    <li v-if="users.length === 0" class="py-2 text-muted">Sin usuarios asignados.</li>
                </ul>

                <form class="mt-4 flex flex-col sm:flex-row gap-3" @submit.prevent="assignUser">
                    <input v-model="userForm.email" type="email" placeholder="Correo del usuario" required
                        class="flex-1 rounded border-border-strong focus:border-brand-light focus:ring-brand-light" />
                    <select v-model="userForm.role"
                        class="rounded border-border-strong focus:border-brand-light focus:ring-brand-light">
                        <option value="merchant_admin">Administrador</option>
                        <option value="merchant_operator">Operador</option>
                    </select>
                    <button type="submit" :disabled="userForm.processing"
                        class="bg-brand hover:bg-brand-hover disabled:opacity-50 text-on-brand px-4 py-2 rounded">
                        Asignar
                    </button>
                    <p v-if="userForm.errors.email" class="text-sm text-danger">{{ userForm.errors.email }}</p>
                </form>
            </section>
        </div>
    </main>
</template>
