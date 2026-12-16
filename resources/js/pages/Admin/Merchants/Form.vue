<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { Link, useForm } from '@inertiajs/vue3'

interface Merchant {
    id: number
    name: string
    slug: string
    description: string
    contact_phone: string | null
    contact_email: string | null
    status: string
}

const props = defineProps<{
    merchant: Merchant | null
}>()

const form = useForm({
    name: props.merchant?.name ?? '',
    slug: props.merchant?.slug ?? '',
    description: props.merchant?.description ?? '',
    contact_phone: props.merchant?.contact_phone ?? '',
    contact_email: props.merchant?.contact_email ?? '',
    status: props.merchant?.status ?? 'active',
    logo: null as File | null,
})

function submit() {
    if (props.merchant) {
        form.post(`/admin/merchants/${props.merchant.id}?_method=PUT`, {
            forceFormData: true,
        })
    } else {
        form.post('/admin/merchants', { forceFormData: true })
    }
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-2xl mx-auto bg-surface shadow rounded-lg p-6">
            <h1 class="text-xl font-bold text-primary">
                {{ merchant ? 'Editar comercio' : 'Nuevo comercio' }}
            </h1>

            <form class="mt-6 space-y-4" @submit.prevent="submit">
                <div>
                    <label
                        for="name"
                        class="block text-sm font-medium text-foreground"
                        >Nombre</label
                    >
                    <input
                        id="name"
                        v-model="form.name"
                        type="text"
                        required
                        class="mt-1 block w-full rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                    />
                    <p v-if="form.errors.name" class="mt-1 text-sm text-danger">
                        {{ form.errors.name }}
                    </p>
                </div>

                <div>
                    <label
                        for="slug"
                        class="block text-sm font-medium text-foreground"
                        >Slug</label
                    >
                    <input
                        id="slug"
                        v-model="form.slug"
                        type="text"
                        required
                        class="mt-1 block w-full rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                    />
                    <p v-if="form.errors.slug" class="mt-1 text-sm text-danger">
                        {{ form.errors.slug }}
                    </p>
                </div>

                <div>
                    <label
                        for="description"
                        class="block text-sm font-medium text-foreground"
                        >Descripción</label
                    >
                    <textarea
                        id="description"
                        v-model="form.description"
                        rows="3"
                        required
                        class="mt-1 block w-full rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                    />
                    <p
                        v-if="form.errors.description"
                        class="mt-1 text-sm text-danger"
                    >
                        {{ form.errors.description }}
                    </p>
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div>
                        <label
                            for="contact_phone"
                            class="block text-sm font-medium text-foreground"
                            >Teléfono</label
                        >
                        <input
                            id="contact_phone"
                            v-model="form.contact_phone"
                            type="text"
                            class="mt-1 block w-full rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                        />
                    </div>
                    <div>
                        <label
                            for="contact_email"
                            class="block text-sm font-medium text-foreground"
                            >Correo de contacto</label
                        >
                        <input
                            id="contact_email"
                            v-model="form.contact_email"
                            type="email"
                            class="mt-1 block w-full rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                        />
                        <p
                            v-if="form.errors.contact_email"
                            class="mt-1 text-sm text-danger"
                        >
                            {{ form.errors.contact_email }}
                        </p>
                    </div>
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div>
                        <label
                            for="status"
                            class="block text-sm font-medium text-foreground"
                            >Estado</label
                        >
                        <select
                            id="status"
                            v-model="form.status"
                            class="mt-1 block w-full rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                        >
                            <option value="active">Activo</option>
                            <option value="inactive">Inactivo</option>
                        </select>
                    </div>
                    <div>
                        <label
                            for="logo"
                            class="block text-sm font-medium text-foreground"
                            >Logotipo</label
                        >
                        <input
                            id="logo"
                            type="file"
                            accept="image/*"
                            class="mt-1 block w-full text-sm text-muted-foreground"
                            @change="
                                (event) =>
                                    (form.logo =
                                        (event.target as HTMLInputElement)
                                            .files?.[0] ?? null)
                            "
                        />
                        <p
                            v-if="form.errors.logo"
                            class="mt-1 text-sm text-danger"
                        >
                            {{ form.errors.logo }}
                        </p>
                    </div>
                </div>

                <div class="flex items-center gap-3">
                    <button
                        type="submit"
                        :disabled="form.processing"
                        class="bg-primary hover:bg-primary-hover disabled:opacity-50 text-primary-foreground px-4 py-2 rounded"
                    >
                        Guardar
                    </button>
                    <Link
                        href="/admin/merchants"
                        class="text-sm text-muted-foreground hover:underline"
                        >Cancelar</Link
                    >
                </div>
            </form>
        </div>
    </main>
</template>
