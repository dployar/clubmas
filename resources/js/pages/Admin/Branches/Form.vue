<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import BusinessHoursEditor from '../../../components/BusinessHoursEditor.vue'
import { useForm } from '@inertiajs/vue3'

interface Branch {
    id: number
    name: string
    address: string
    city: string
    weekly_schedule: Record<string, string> | null
}

const props = defineProps<{
    merchant: { id: number; name: string }
    branch?: Branch | null
}>()

const defaultSchedule =
    '{"lunes":"08:00-18:00","martes":"08:00-18:00","miercoles":"08:00-18:00","jueves":"08:00-18:00","viernes":"08:00-18:00"}'

const form = useForm({
    name: props.branch?.name ?? '',
    address: props.branch?.address ?? '',
    city: props.branch?.city ?? '',
    weekly_schedule: props.branch?.weekly_schedule
        ? JSON.stringify(props.branch.weekly_schedule)
        : defaultSchedule,
})

function submit() {
    if (props.branch) {
        form.put(
            `/admin/merchants/${props.merchant.id}/branches/${props.branch.id}`,
        )
    } else {
        form.post(`/admin/merchants/${props.merchant.id}/branches`)
    }
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <div class="mx-auto max-w-3xl space-y-5">
        <UCard>
            <form class="space-y-5" @submit.prevent="submit">
                <div>
                    <h1 class="text-xl font-semibold text-foreground">
                        {{ branch ? 'Editar sucursal' : 'Nueva sucursal' }}
                    </h1>
                    <p class="mt-1 text-sm text-muted-foreground">
                        {{ merchant.name }}
                    </p>
                </div>

                <div class="grid gap-4 sm:grid-cols-2">
                    <UFormField label="Nombre" :error="form.errors.name">
                        <UInput
                            id="branch-name"
                            v-model="form.name"
                            type="text"
                            required
                            class="w-full"
                            :aria-invalid="
                                Boolean(form.errors.name) || undefined
                            "
                        />
                    </UFormField>
                    <UFormField label="Ciudad" :error="form.errors.city">
                        <UInput
                            id="branch-city"
                            v-model="form.city"
                            type="text"
                            required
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
                            id="branch-address"
                            v-model="form.address"
                            type="text"
                            required
                            class="w-full"
                            :aria-invalid="
                                Boolean(form.errors.address) || undefined
                            "
                        />
                    </UFormField>
                </div>

                <BusinessHoursEditor
                    v-model="form.weekly_schedule"
                    id-prefix="admin-branch"
                    :error="form.errors.weekly_schedule ?? ''"
                />

                <UButton type="submit" :loading="form.processing">
                    Guardar sucursal
                </UButton>
            </form>
        </UCard>
    </div>
</template>
