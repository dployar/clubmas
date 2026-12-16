<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { Link, router } from '@inertiajs/vue3'

interface PreviewRow {
    line: number
    email: string
    name: string
    errors: string[]
    valid: boolean
}

interface Preview {
    token: string
    file_errors: string[] | null
    rows: PreviewRow[] | null
    valid_rows: number
    invalid_rows: number
}

const props = defineProps<{
    organization: { trade_name: string }
    preview: Preview
}>()

const errorLabels: Record<string, string> = {
    missing_email: 'Correo vacío',
    invalid_email: 'Correo inválido',
    missing_name: 'Nombre vacío',
    duplicate_in_file: 'Correo repetido en el archivo',
    duplicate_in_organization: 'Ya existe en la institución',
}

function confirm() {
    router.post(`/organization/members/import/${props.preview.token}/confirm`)
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-5xl space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 class="text-2xl font-bold text-primary">
                        Vista previa de importación
                    </h1>
                    <p class="text-sm text-muted-foreground">
                        {{ organization.trade_name }}
                    </p>
                </div>
                <Link
                    href="/organization/members/import"
                    class="text-sm text-primary hover:underline"
                    >Subir otro archivo</Link
                >
            </div>

            <section
                v-if="preview.file_errors?.length"
                class="rounded-lg bg-danger/10 p-6 text-danger"
            >
                <h2 class="font-semibold">El archivo no se puede importar</h2>
                <ul class="mt-2 list-disc pl-5 text-sm">
                    <li v-for="problem in preview.file_errors" :key="problem">
                        {{ problem }}
                    </li>
                </ul>
            </section>

            <template v-else>
                <section class="grid gap-4 sm:grid-cols-2">
                    <article class="rounded-lg bg-surface p-5 shadow">
                        <p class="text-sm text-muted-foreground">
                            Filas válidas
                        </p>
                        <p class="mt-2 text-3xl font-bold text-primary">
                            {{ preview.valid_rows }}
                        </p>
                    </article>
                    <article class="rounded-lg bg-surface p-5 shadow">
                        <p class="text-sm text-muted-foreground">
                            Filas con errores
                        </p>
                        <p class="mt-2 text-3xl font-bold text-danger">
                            {{ preview.invalid_rows }}
                        </p>
                    </article>
                </section>

                <div class="overflow-hidden rounded-lg bg-surface shadow">
                    <table class="min-w-full divide-y divide-border text-sm">
                        <thead
                            class="bg-surface text-left text-muted-foreground"
                        >
                            <tr>
                                <th class="px-4 py-3">Fila</th>
                                <th class="px-4 py-3">Correo</th>
                                <th class="px-4 py-3">Nombre</th>
                                <th class="px-4 py-3">Estado</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-border">
                            <tr v-for="row in preview.rows" :key="row.line">
                                <td class="px-4 py-3">{{ row.line }}</td>
                                <td class="px-4 py-3">{{ row.email }}</td>
                                <td class="px-4 py-3">{{ row.name }}</td>
                                <td class="px-4 py-3">
                                    <span v-if="row.valid" class="text-primary"
                                        >Válida</span
                                    >
                                    <ul
                                        v-else
                                        class="list-disc pl-4 text-danger"
                                    >
                                        <li
                                            v-for="error in row.errors"
                                            :key="error"
                                        >
                                            {{ errorLabels[error] || error }}
                                        </li>
                                    </ul>
                                </td>
                            </tr>
                            <tr v-if="!preview.rows?.length">
                                <td
                                    colspan="4"
                                    class="px-4 py-8 text-center text-muted-foreground"
                                >
                                    No hay filas de datos.
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>

                <button
                    v-if="preview.valid_rows > 0"
                    type="button"
                    class="rounded bg-primary px-5 py-3 font-medium text-primary-foreground hover:bg-primary-hover"
                    @click="confirm"
                >
                    Confirmar importación de {{ preview.valid_rows }} fila(s)
                </button>
            </template>
        </div>
    </main>
</template>
