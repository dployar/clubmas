<script setup lang="ts">
import PortalLayout from '../../layouts/PortalLayout.vue'
import { Link, router, useForm } from '@inertiajs/vue3'
import Avatar from '../../components/Avatar.vue'
import AvatarField from '../../components/AvatarField.vue'
import type { AvatarProps } from '../../types/avatar'
import { roleLabel } from '../../lib/labels'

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

const roleItems = [
    { label: 'Operador', value: 'merchant_operator' },
    { label: 'Administrador', value: 'merchant_admin' },
]

function saveProfile() {
    profile.put('/merchant/profile', { forceFormData: true })
}

function addOperator() {
    operator.post('/merchant/operators', {
        onSuccess: () => operator.reset('email'),
    })
}

function removeOperator(id: number) {
    if (confirm('¿Quitar el acceso de este operador?')) {
        router.delete(`/merchant/operators/${id}`)
    }
}

function onLogo(event: Event) {
    const input = event.target as HTMLInputElement
    profile.logo = input.files?.[0] ?? null
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <div class="mx-auto max-w-4xl space-y-5">
        <AvatarField
            :avatar="props.avatar"
            upload-url="/merchant/avatar"
            label="Imagen del comercio"
        />

        <header class="cm-page-header">
            <div>
                <h1 class="cm-title">Perfil del comercio</h1>
                <p class="cm-subtitle">
                    Datos comerciales, logotipo y operadores
                </p>
            </div>
            <div class="flex flex-wrap gap-3 text-sm">
                <Link href="/merchant" class="text-primary hover:underline"
                    >Inicio</Link
                >
                <Link
                    href="/merchant/branches"
                    class="text-primary hover:underline"
                    >Sucursales</Link
                >
            </div>
        </header>

        <UCard>
            <form
                class="grid gap-4 sm:grid-cols-2"
                @submit.prevent="saveProfile"
            >
                <UFormField
                    label="Nombre del comercio"
                    :error="profile.errors.name"
                >
                    <UInput
                        v-model="profile.name"
                        type="text"
                        class="w-full"
                        :aria-invalid="
                            Boolean(profile.errors.name) || undefined
                        "
                    />
                </UFormField>

                <UFormField
                    label="Correo de contacto"
                    :error="profile.errors.contact_email"
                >
                    <UInput
                        v-model="profile.contact_email"
                        type="email"
                        class="w-full"
                        :aria-invalid="
                            Boolean(profile.errors.contact_email) || undefined
                        "
                    />
                </UFormField>

                <UFormField
                    label="Teléfono"
                    :error="profile.errors.contact_phone"
                >
                    <UInput
                        v-model="profile.contact_phone"
                        type="text"
                        class="w-full"
                    />
                </UFormField>

                <UFormField label="Logotipo" :error="profile.errors.logo">
                    <input
                        type="file"
                        accept="image/*"
                        class="mt-1 block w-full text-sm"
                        aria-label="Logotipo del comercio"
                        @change="onLogo"
                    />
                </UFormField>

                <UFormField
                    label="Descripción"
                    class="sm:col-span-2"
                    :error="profile.errors.description"
                >
                    <UTextarea
                        v-model="profile.description"
                        :rows="3"
                        class="w-full"
                        :aria-invalid="
                            Boolean(profile.errors.description) || undefined
                        "
                    />
                </UFormField>

                <div class="sm:col-span-2">
                    <UButton type="submit" :loading="profile.processing">
                        Guardar perfil
                    </UButton>
                </div>
            </form>
        </UCard>

        <UCard>
            <h2 class="text-lg font-semibold text-foreground">Operadores</h2>
            <ul class="mt-3 divide-y divide-border">
                <li
                    v-for="item in operators"
                    :key="item.id"
                    class="flex flex-wrap items-center justify-between gap-2 py-3"
                >
                    <div class="flex min-w-0 items-center gap-3">
                        <Avatar
                            :avatar="
                                item.user
                                    ? {
                                          kind: 'user' as const,
                                          name: item.user.name,
                                      }
                                    : null
                            "
                            size="sm"
                            decorative
                        />
                        <div class="min-w-0">
                            <p class="font-medium text-foreground">
                                {{ item.user?.name || 'Usuario' }}
                            </p>
                            <p class="truncate text-sm text-muted-foreground">
                                {{ item.user?.email }} ·
                                {{ roleLabel(item.role?.name) }}
                            </p>
                        </div>
                    </div>
                    <UButton
                        type="button"
                        color="error"
                        variant="ghost"
                        size="sm"
                        @click="removeOperator(item.id)"
                    >
                        Quitar
                    </UButton>
                </li>
                <li
                    v-if="operators.length === 0"
                    class="py-4 text-sm text-muted-foreground"
                >
                    Sin operadores asignados.
                </li>
            </ul>

            <form
                class="mt-4 grid gap-3 sm:grid-cols-[1fr_12rem_auto] sm:items-end"
                @submit.prevent="addOperator"
            >
                <UFormField label="Correo" :error="operator.errors.email">
                    <UInput
                        v-model="operator.email"
                        type="email"
                        placeholder="correo@ejemplo.com"
                        class="w-full"
                        :aria-invalid="
                            Boolean(operator.errors.email) || undefined
                        "
                    />
                </UFormField>
                <UFormField label="Rol" :error="operator.errors.role">
                    <USelect
                        v-model="operator.role"
                        :items="roleItems"
                        class="w-full"
                    />
                </UFormField>
                <UButton
                    type="submit"
                    :loading="operator.processing"
                    class="justify-center"
                >
                    Asignar
                </UButton>
            </form>
        </UCard>
    </div>
</template>
