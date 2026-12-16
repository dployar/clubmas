<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { Link, useForm } from '@inertiajs/vue3'

defineProps<{ organization: { trade_name: string } }>()

const upload = useForm({ file: null as File | null })
const deactivate = useForm({ file: null as File | null })

function onFile(event: Event, form: typeof upload) {
    const input = event.target as HTMLInputElement
    form.file = input.files?.[0] ?? null
}

function submitImport() {
    upload.post('/organization/members/import', { forceFormData: true })
}

function submitDeactivate() {
    deactivate.post('/organization/members/bulk-deactivate', {
        forceFormData: true,
    })
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-3xl space-y-4">
            <div class="flex items-center justify-between">
                <div>
                    <h1 class="text-2xl font-bold text-primary">
                        Importar beneficiarios
                    </h1>
                    <p class="text-sm text-muted-foreground">
                        {{ organization.trade_name }}
                    </p>
                </div>
                <Link
                    href="/organization/members"
                    class="text-sm text-primary hover:underline"
                    >Volver</Link
                >
            </div>

            <form
                class="space-y-4 rounded-lg bg-surface p-6 shadow"
                @submit.prevent="submitImport"
            >
                <h2 class="text-lg font-semibold text-foreground">
                    Altas masivas
                </h2>
                <p class="text-sm text-muted-foreground">
                    Archivo CSV o XLSX (máx. 16 MiB y 5000 filas) con las
                    columnas <code>email</code> y <code>nombre</code>.
                </p>
                <input
                    type="file"
                    accept=".csv,.xlsx"
                    class="block w-full text-sm"
                    @change="onFile($event, upload)"
                />
                <p v-if="upload.errors.file" class="text-sm text-danger">
                    {{ upload.errors.file }}
                </p>
                <button
                    type="submit"
                    :disabled="upload.processing"
                    class="rounded bg-primary px-5 py-3 font-medium text-primary-foreground hover:bg-primary-hover disabled:opacity-50"
                >
                    Subir y ver vista previa
                </button>
            </form>

            <form
                class="space-y-4 rounded-lg bg-surface p-6 shadow"
                @submit.prevent="submitDeactivate"
            >
                <h2 class="text-lg font-semibold text-foreground">
                    Bajas masivas
                </h2>
                <p class="text-sm text-muted-foreground">
                    Archivo CSV o XLSX con la columna <code>email</code>. Cada
                    membresía de la institución pasa a Desactivada.
                </p>
                <input
                    type="file"
                    accept=".csv,.xlsx"
                    class="block w-full text-sm"
                    @change="onFile($event, deactivate)"
                />
                <p v-if="deactivate.errors.file" class="text-sm text-danger">
                    {{ deactivate.errors.file }}
                </p>
                <button
                    type="submit"
                    :disabled="deactivate.processing"
                    class="rounded border border-danger px-5 py-3 font-medium text-danger hover:bg-danger/10 disabled:opacity-50"
                >
                    Procesar bajas
                </button>
            </form>
        </div>
    </main>
</template>
