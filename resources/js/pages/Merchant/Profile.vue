<script setup lang="ts">
import PortalLayout from '../../layouts/PortalLayout.vue'
import { Link, router, useForm } from '@inertiajs/vue3'
import Avatar from '../../components/Avatar.vue'
import AvatarField from '../../components/AvatarField.vue'
import type { AvatarProps } from '../../types/avatar'

interface Merchant {
    id: number
    name: string
    description: string
    contact_phone: string | null
    contact_email: string | null
    logo_path: string | null
}

interface Operator {
    id: number
    user?: { name: string; email: string } | null
    role?: { name: string } | null
}

const props = defineProps<{
    merchant: Merchant
    operators: Operator[]
    avatar: AvatarProps | null
}>()

const profile = useForm({
    name: props.merchant.name,
    description: props.merchant.description,
    contact_phone: props.merchant.contact_phone ?? '',
    contact_email: props.merchant.contact_email ?? '',
    logo: null as File | null,
})

const operator = useForm({
    email: '',
    role: 'merchant_operator',
})

const roleLabels: Record<string, string> = {
    merchant_admin: 'Administrador',
    merchant_operator: 'Operador',
}

function saveProfile() {
    profile.put('/merchant/profile', { forceFormData: true })
}

function addOperator() {
    operator.post('/merchant/operators', {
        onSuccess: () => operator.reset('email'),
    })
}

function removeOperator(id: number) {
    router.delete(`/merchant/operators/${id}`)
}

function onLogo(event: Event) {
    const input = event.target as HTMLInputElement
    profile.logo = input.files?.[0] ?? null
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <AvatarField
            :avatar="props.avatar"
            upload-url="/merchant/avatar"
            label="Imagen del comercio"
        />
        <div class="mx-auto max-w-4xl space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <h1 class="text-2xl font-bold text-primary">
                    Perfil del comercio
                </h1>
                <div class="flex gap-3 text-sm">
                    <Link href="/merchant" class="text-primary hover:underline"
                        >Inicio</Link
                    >
                    <Link
                        href="/merchant/branches"
                        class="text-primary hover:underline"
                        >Sucursales</Link
                    >
                </div>
            </div>

            <form
                class="grid gap-4 rounded-lg bg-surface p-6 shadow sm:grid-cols-2"
                @submit.prevent="saveProfile"
            >
                <label class="block text-sm">
                    <span class="font-medium text-foreground"
                        >Nombre del comercio</span
                    >
                    <input
                        v-model="profile.name"
                        type="text"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                    <span v-if="profile.errors.name" class="text-danger">{{
                        profile.errors.name
                    }}</span>
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground"
                        >Correo de contacto</span
                    >
                    <input
                        v-model="profile.contact_email"
                        type="email"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                    <span
                        v-if="profile.errors.contact_email"
                        class="text-danger"
                        >{{ profile.errors.contact_email }}</span
                    >
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground">Teléfono</span>
                    <input
                        v-model="profile.contact_phone"
                        type="text"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground">Logotipo</span>
                    <input
                        type="file"
                        accept="image/*"
                        class="mt-1 w-full text-sm"
                        @change="onLogo"
                    />
                    <span v-if="profile.errors.logo" class="text-danger">{{
                        profile.errors.logo
                    }}</span>
                </label>

                <label class="block text-sm sm:col-span-2">
                    <span class="font-medium text-foreground">Descripción</span>
                    <textarea
                        v-model="profile.description"
                        rows="3"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                    <span
                        v-if="profile.errors.description"
                        class="text-danger"
                        >{{ profile.errors.description }}</span
                    >
                </label>

                <button
                    type="submit"
                    :disabled="profile.processing"
                    class="rounded bg-primary px-5 py-3 font-medium text-primary-foreground hover:bg-primary-hover disabled:opacity-50 sm:col-span-2"
                >
                    Guardar perfil
                </button>
            </form>

            <section class="rounded-lg bg-surface p-6 shadow">
                <h2 class="text-lg font-semibold text-foreground">
                    Operadores
                </h2>
                <ul class="mt-3 divide-y">
                    <li
                        v-for="item in operators"
                        :key="item.id"
                        class="flex flex-wrap items-center justify-between gap-2 py-3"
                    >
                        <div>
                            <p class="font-medium">
                                {{ item.user?.name || 'Usuario' }}
                            </p>
                            <p class="text-sm text-muted-foreground">
                                {{ item.user?.email }} ·
                                {{
                                    roleLabels[item.role?.name || ''] ||
                                    item.role?.name
                                }}
                            </p>
                        </div>
                        <button
                            type="button"
                            class="text-sm text-danger hover:underline"
                            @click="removeOperator(item.id)"
                        >
                            Quitar
                        </button>
                    </li>
                    <li
                        v-if="operators.length === 0"
                        class="py-4 text-sm text-muted-foreground"
                    >
                        Sin operadores asignados.
                    </li>
                </ul>

                <form
                    class="mt-4 flex flex-wrap gap-2"
                    @submit.prevent="addOperator"
                >
                    <input
                        v-model="operator.email"
                        type="email"
                        placeholder="correo@ejemplo.com"
                        class="min-w-52 flex-1 rounded border-border-interactive text-sm"
                    />
                    <select
                        v-model="operator.role"
                        class="rounded border-border-interactive text-sm"
                    >
                        <option value="merchant_operator">Operador</option>
                        <option value="merchant_admin">Administrador</option>
                    </select>
                    <button
                        type="submit"
                        :disabled="operator.processing"
                        class="rounded bg-primary px-4 py-2 text-sm text-primary-foreground"
                    >
                        Asignar
                    </button>
                </form>
                <p
                    v-if="operator.errors.email"
                    class="mt-1 text-sm text-danger"
                >
                    {{ operator.errors.email }}
                </p>
            </section>
        </div>
    </main>
</template>
