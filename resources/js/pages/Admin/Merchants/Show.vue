<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { Link, router, useForm } from '@inertiajs/vue3'
import BusinessHoursEditor from '../../../components/BusinessHoursEditor.vue'
import { formatScheduleText } from '../../../lib/schedule'
import { roleLabel } from '../../../lib/labels'

interface Branch {
    id: number
    name: string
    address: string
    city: string
    weekly_schedule: Record<string, string> | null
}

interface AssignedUser {
    user_id: number
    name: string
    email: string
    role: string
}

const props = defineProps<{
    merchant: {
        id: number
        name: string
        slug: string
        description: string
        status: string
        contact_phone: string | null
        contact_email: string | null
    }
    branches: Branch[]
    users: AssignedUser[]
}>()

const defaultSchedule =
    '{"lunes":"08:00-18:00","martes":"08:00-18:00","miercoles":"08:00-18:00","jueves":"08:00-18:00","viernes":"08:00-18:00"}'

const branchForm = useForm({
    name: '',
    address: '',
    city: '',
    weekly_schedule: defaultSchedule,
})

const userForm = useForm({
    email: '',
    role: 'merchant_operator',
})

function addBranch() {
    branchForm.post(`/admin/merchants/${props.merchant.id}/branches`, {
        preserveScroll: true,
        onSuccess: () => branchForm.reset(),
    })
}

function assignUser() {
    userForm.post(`/admin/merchants/${props.merchant.id}/users`, {
        preserveScroll: true,
        onSuccess: () => userForm.reset('email'),
    })
}

function removeBranch(branch: Branch) {
    if (confirm(`¿Eliminar la sucursal ${branch.name}?`)) {
        router.delete(
            `/admin/merchants/${props.merchant.id}/branches/${branch.id}`,
            { preserveScroll: true },
        )
    }
}

function removeUser(user: AssignedUser) {
    if (confirm(`¿Quitar el acceso de ${user.name}?`)) {
        router.delete(
            `/admin/merchants/${props.merchant.id}/users/${user.user_id}`,
            { preserveScroll: true },
        )
    }
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <div class="mx-auto max-w-4xl space-y-6">
        <header class="cm-page-header">
            <div>
                <h1 class="cm-title">{{ merchant.name }}</h1>
                <p class="cm-subtitle">
                    {{ merchant.status === 'active' ? 'Activo' : 'Inactivo' }}
                </p>
            </div>
            <div class="flex flex-wrap gap-3 text-sm">
                <Link
                    :href="`/admin/merchants/${merchant.id}/edit`"
                    class="text-primary hover:underline"
                    >Editar</Link
                >
                <Link
                    href="/admin/merchants"
                    class="text-muted-foreground hover:underline"
                    >Volver</Link
                >
            </div>
        </header>

        <UCard>
            <h2 class="text-lg font-semibold text-foreground">
                Datos del comercio
            </h2>
            <p class="mt-2 text-sm text-muted-foreground">
                {{ merchant.description }}
            </p>
            <p class="mt-1 text-sm text-muted-foreground">
                {{ merchant.contact_phone || 'Sin teléfono' }} ·
                {{ merchant.contact_email || 'Sin correo' }}
            </p>
        </UCard>

        <UCard>
            <h2 class="text-lg font-semibold text-foreground">Sucursales</h2>

            <ul class="mt-3 divide-y divide-border text-sm">
                <li
                    v-for="branch in branches"
                    :key="branch.id"
                    class="flex flex-wrap items-center justify-between gap-2 py-3"
                >
                    <span class="min-w-0 flex-1">
                        <span class="block font-medium text-foreground"
                            >{{ branch.name }} — {{ branch.address }},
                            {{ branch.city }}</span
                        >
                        <span class="block text-xs text-muted-foreground">{{
                            formatScheduleText(
                                branch.weekly_schedule,
                                'Siempre disponible',
                            )
                        }}</span>
                    </span>
                    <UButton
                        type="button"
                        color="error"
                        variant="ghost"
                        size="sm"
                        @click="removeBranch(branch)"
                    >
                        Eliminar
                    </UButton>
                </li>
                <li
                    v-if="branches.length === 0"
                    class="py-3 text-muted-foreground"
                >
                    Sin sucursales.
                </li>
            </ul>

            <form
                class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2"
                @submit.prevent="addBranch"
            >
                <UFormField label="Nombre" :error="branchForm.errors.name">
                    <UInput
                        v-model="branchForm.name"
                        type="text"
                        placeholder="Nombre de la sucursal"
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Ciudad" :error="branchForm.errors.city">
                    <UInput
                        v-model="branchForm.city"
                        type="text"
                        placeholder="Ciudad"
                        class="w-full"
                    />
                </UFormField>
                <UFormField
                    label="Dirección"
                    class="sm:col-span-2"
                    :error="branchForm.errors.address"
                >
                    <UInput
                        v-model="branchForm.address"
                        type="text"
                        placeholder="Dirección"
                        class="w-full"
                    />
                </UFormField>
                <div class="sm:col-span-2">
                    <BusinessHoursEditor
                        v-model="branchForm.weekly_schedule"
                        id-prefix="admin-merchant-branch"
                        :error="branchForm.errors.weekly_schedule ?? ''"
                    />
                </div>
                <div class="sm:col-span-2">
                    <UButton type="submit" :loading="branchForm.processing">
                        Agregar sucursal
                    </UButton>
                </div>
            </form>
        </UCard>

        <UCard>
            <h2 class="text-lg font-semibold text-foreground">
                Usuarios del comercio
            </h2>

            <ul class="mt-3 divide-y divide-border text-sm">
                <li
                    v-for="user in users"
                    :key="user.user_id"
                    class="flex flex-wrap items-center justify-between gap-2 py-3"
                >
                    <span
                        ><span class="font-medium text-foreground">{{
                            user.name
                        }}</span>
                        ({{ user.email }}) · {{ roleLabel(user.role) }}</span
                    >
                    <UButton
                        type="button"
                        color="error"
                        variant="ghost"
                        size="sm"
                        @click="removeUser(user)"
                    >
                        Quitar
                    </UButton>
                </li>
                <li
                    v-if="users.length === 0"
                    class="py-3 text-muted-foreground"
                >
                    Sin usuarios asignados.
                </li>
            </ul>

            <form
                class="mt-4 grid gap-3 sm:grid-cols-[1fr_12rem_auto] sm:items-end"
                @submit.prevent="assignUser"
            >
                <UFormField
                    label="Correo del usuario"
                    :error="userForm.errors.email"
                >
                    <UInput
                        v-model="userForm.email"
                        type="email"
                        placeholder="correo@ejemplo.com"
                        class="w-full"
                    />
                </UFormField>
                <UFormField label="Rol">
                    <USelect
                        v-model="userForm.role"
                        :items="[
                            {
                                label: 'Administrador',
                                value: 'merchant_admin',
                            },
                            {
                                label: 'Operador',
                                value: 'merchant_operator',
                            },
                        ]"
                        class="w-full"
                    />
                </UFormField>
                <UButton
                    type="submit"
                    :loading="userForm.processing"
                    class="justify-center"
                >
                    Asignar
                </UButton>
                <p
                    v-for="(error, field) in userForm.errors"
                    :key="field"
                    class="text-sm text-danger sm:col-span-3"
                >
                    {{ error }}
                </p>
            </form>
        </UCard>
    </div>
</template>
