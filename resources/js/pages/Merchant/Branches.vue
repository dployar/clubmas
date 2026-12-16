<script setup lang="ts">
import PortalLayout from '../../layouts/PortalLayout.vue'
import BusinessHoursEditor from '../../components/BusinessHoursEditor.vue'
import { Link, router, useForm } from '@inertiajs/vue3'
import { reactive } from 'vue'
import { formatScheduleText } from '../../lib/schedule'

interface Branch {
    id: number
    name: string
    address: string
    city: string
    weekly_schedule: Record<string, string>
}

interface BranchErrors {
    name?: string
    address?: string
    city?: string
    weekly_schedule?: string
}

interface BranchEdit {
    name: string
    address: string
    city: string
    weekly_schedule: string
    errors: BranchErrors
    processing: boolean
}

const props = defineProps<{
    merchant: { name: string }
    branches: Branch[]
}>()

const form = useForm({
    name: '',
    address: '',
    city: '',
    weekly_schedule:
        '{"lunes":"08:00-18:00","martes":"08:00-18:00","miercoles":"08:00-18:00","jueves":"08:00-18:00","viernes":"08:00-18:00"}',
})

const edits = reactive<Record<number, BranchEdit>>(
    Object.fromEntries(
        props.branches.map((branch) => [
            branch.id,
            {
                name: branch.name,
                address: branch.address,
                city: branch.city,
                weekly_schedule: JSON.stringify(branch.weekly_schedule ?? {}),
                errors: {},
                processing: false,
            },
        ]),
    ),
)

function createBranch() {
    form.post('/merchant/branches', {
        preserveScroll: true,
        onSuccess: () => form.reset(),
    })
}

function updateBranch(id: number) {
    const edit = edits[id]
    if (!edit) {
        return
    }
    edit.processing = true
    edit.errors = {}
    router.put(
        `/merchant/branches/${id}`,
        {
            name: edit.name,
            address: edit.address,
            city: edit.city,
            weekly_schedule: edit.weekly_schedule,
        },
        {
            preserveScroll: true,
            onError: (errors) => {
                edit.errors = errors
            },
            onFinish: () => {
                edit.processing = false
            },
        },
    )
}

function removeBranch(id: number) {
    if (confirm('¿Eliminar esta sucursal?')) {
        router.delete(`/merchant/branches/${id}`, { preserveScroll: true })
    }
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-background py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-4xl space-y-6">
            <header class="cm-page-header">
                <div>
                    <h1 class="cm-title">Sucursales</h1>
                    <p class="cm-subtitle">{{ merchant.name }}</p>
                </div>
                <Link
                    href="/merchant/profile"
                    class="text-sm font-medium text-primary hover:underline"
                    >Volver al perfil</Link
                >
            </header>

            <section class="space-y-4">
                <UCard
                    v-for="branch in branches"
                    :key="branch.id"
                    class="border border-border"
                >
                    <template #header>
                        <div
                            class="flex flex-wrap items-start justify-between gap-3"
                        >
                            <div>
                                <h2
                                    class="text-lg font-semibold text-foreground"
                                >
                                    {{ branch.name }}
                                </h2>
                                <p class="mt-1 text-sm text-muted-foreground">
                                    {{ branch.address }} · {{ branch.city }}
                                </p>
                                <p class="mt-1 text-sm text-foreground">
                                    <span class="font-medium">Horario:</span>
                                    {{
                                        formatScheduleText(
                                            branch.weekly_schedule,
                                            'Siempre disponible',
                                        )
                                    }}
                                </p>
                            </div>
                        </div>
                    </template>

                    <form
                        class="grid gap-4 sm:grid-cols-2"
                        @submit.prevent="updateBranch(branch.id)"
                    >
                        <UFormField label="Nombre">
                            <UInput
                                v-model="edits[branch.id].name"
                                type="text"
                                class="w-full"
                                :aria-invalid="
                                    Boolean(edits[branch.id].errors.name) ||
                                    undefined
                                "
                            />
                            <p
                                v-if="edits[branch.id].errors.name"
                                class="mt-1 text-sm text-danger"
                            >
                                {{ edits[branch.id].errors.name }}
                            </p>
                        </UFormField>
                        <UFormField label="Ciudad">
                            <UInput
                                v-model="edits[branch.id].city"
                                type="text"
                                class="w-full"
                                :aria-invalid="
                                    Boolean(edits[branch.id].errors.city) ||
                                    undefined
                                "
                            />
                            <p
                                v-if="edits[branch.id].errors.city"
                                class="mt-1 text-sm text-danger"
                            >
                                {{ edits[branch.id].errors.city }}
                            </p>
                        </UFormField>
                        <UFormField label="Dirección" class="sm:col-span-2">
                            <UInput
                                v-model="edits[branch.id].address"
                                type="text"
                                class="w-full"
                                :aria-invalid="
                                    Boolean(edits[branch.id].errors.address) ||
                                    undefined
                                "
                            />
                            <p
                                v-if="edits[branch.id].errors.address"
                                class="mt-1 text-sm text-danger"
                            >
                                {{ edits[branch.id].errors.address }}
                            </p>
                        </UFormField>

                        <div class="sm:col-span-2">
                            <BusinessHoursEditor
                                v-model="edits[branch.id].weekly_schedule"
                                :id-prefix="`branch-${branch.id}`"
                                :error="
                                    edits[branch.id].errors.weekly_schedule ??
                                    ''
                                "
                            />
                        </div>

                        <div class="flex flex-wrap gap-3 sm:col-span-2">
                            <UButton
                                type="submit"
                                :loading="edits[branch.id].processing"
                            >
                                Guardar cambios
                            </UButton>
                            <UButton
                                type="button"
                                color="error"
                                variant="outline"
                                @click="removeBranch(branch.id)"
                            >
                                Eliminar
                            </UButton>
                        </div>
                    </form>
                </UCard>

                <UCard v-if="branches.length === 0">
                    <p class="text-center text-sm text-muted-foreground">
                        Todavía no tenés sucursales cargadas.
                    </p>
                </UCard>
            </section>

            <UCard>
                <form
                    class="grid gap-4 sm:grid-cols-2"
                    @submit.prevent="createBranch"
                >
                    <div class="sm:col-span-2">
                        <h2 class="text-lg font-semibold text-foreground">
                            Nueva sucursal
                        </h2>
                        <p class="mt-1 text-sm text-muted-foreground">
                            Configurá los días y horarios de atención.
                        </p>
                    </div>

                    <UFormField label="Nombre" :error="form.errors.name">
                        <UInput
                            v-model="form.name"
                            type="text"
                            class="w-full"
                            :aria-invalid="
                                Boolean(form.errors.name) || undefined
                            "
                        />
                    </UFormField>
                    <UFormField label="Ciudad" :error="form.errors.city">
                        <UInput
                            v-model="form.city"
                            type="text"
                            class="w-full"
                            :aria-invalid="
                                Boolean(form.errors.city) || undefined
                            "
                        />
                    </UFormField>
                    <UFormField
                        label="Dirección"
                        class="sm:col-span-2"
                        :error="form.errors.address"
                    >
                        <UInput
                            v-model="form.address"
                            type="text"
                            class="w-full"
                            :aria-invalid="
                                Boolean(form.errors.address) || undefined
                            "
                        />
                    </UFormField>

                    <div class="sm:col-span-2">
                        <BusinessHoursEditor
                            v-model="form.weekly_schedule"
                            id-prefix="new-branch"
                            :error="form.errors.weekly_schedule ?? ''"
                        />
                    </div>

                    <div class="sm:col-span-2">
                        <UButton type="submit" :loading="form.processing" block>
                            Agregar sucursal
                        </UButton>
                    </div>
                </form>
            </UCard>
        </div>
    </main>
</template>
