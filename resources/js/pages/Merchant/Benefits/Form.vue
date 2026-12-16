<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import BusinessHoursEditor from '../../../components/BusinessHoursEditor.vue'
import { Link, useForm } from '@inertiajs/vue3'
import { computed } from 'vue'

interface Category {
    id: number
    name: string
}

interface Branch {
    id: number
    name: string
    city: string
}

interface Benefit {
    id: number
    category_id: number
    title: string
    description: string
    type: string
    regular_price: number | null
    discount_value: number | null
    preferred_price: number | null
    conditions: string
    starts_at: string
    ends_at: string
    weekly_schedule: Record<string, string> | null
    coupon_valid_hours: number
    max_redemptions_per_member: number | null
    max_redemptions_per_day: number | null
    stock: number | null
    no_accumulation: boolean
}

const props = defineProps<{
    merchant: { name: string }
    benefit: Benefit | null
    categories: Category[]
    branches: Branch[]
    selectedBranches: number[]
}>()

const defaultSchedule =
    '{"lunes":"08:00-18:00","martes":"08:00-18:00","miercoles":"08:00-18:00","jueves":"08:00-18:00","viernes":"08:00-18:00"}'

const form = useForm({
    category_id: props.benefit?.category_id ?? '',
    title: props.benefit?.title ?? '',
    description: props.benefit?.description ?? '',
    type: props.benefit?.type ?? 'percentage',
    regular_price: props.benefit?.regular_price ?? '',
    discount_value: props.benefit?.discount_value ?? '',
    preferred_price: props.benefit?.preferred_price ?? '',
    conditions: props.benefit?.conditions ?? '',
    starts_at: props.benefit?.starts_at?.slice(0, 10) ?? '',
    ends_at: props.benefit?.ends_at?.slice(0, 10) ?? '',
    weekly_schedule: props.benefit?.weekly_schedule
        ? JSON.stringify(props.benefit.weekly_schedule)
        : defaultSchedule,
    coupon_valid_hours: props.benefit?.coupon_valid_hours ?? 48,
    max_redemptions_per_member: props.benefit?.max_redemptions_per_member ?? '',
    max_redemptions_per_day: props.benefit?.max_redemptions_per_day ?? '',
    stock: props.benefit?.stock ?? '',
    no_accumulation: props.benefit?.no_accumulation ?? false,
    branch_ids: props.selectedBranches,
})

const categoryItems = computed(() =>
    props.categories.map((category) => ({
        label: category.name,
        value: String(category.id),
    })),
)

const typeItems = [
    { label: 'Porcentaje', value: 'percentage' },
    { label: 'Importe fijo', value: 'fixed_amount' },
    { label: 'Precio preferencial', value: 'preferred_price' },
    { label: 'Promoción', value: 'promotion' },
    { label: 'Gratis', value: 'free' },
    { label: 'Cortesía', value: 'courtesy' },
]

function submit() {
    if (props.benefit) {
        form.put(`/merchant/benefits/${props.benefit.id}`)
        return
    }
    form.post('/merchant/benefits')
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="mx-auto max-w-3xl space-y-5">
        <header class="cm-page-header">
            <div>
                <h1 class="cm-title">
                    {{ benefit ? 'Editar beneficio' : 'Nuevo beneficio' }}
                </h1>
                <p class="cm-subtitle">
                    Este beneficio se publica en el catálogo compartido. Las
                    condiciones no deben prometer exclusividad por organización.
                </p>
            </div>
            <Link
                href="/merchant/benefits"
                class="text-sm font-medium text-primary hover:underline"
                >Volver</Link
            >
        </header>

        <UAlert
            color="warning"
            variant="subtle"
            title="Aprobación de Nonify"
            description="Todo beneficio creado o editado queda pendiente de aprobación y oculto del catálogo hasta publicarse."
        />

        <UCard>
            <form class="grid gap-4 sm:grid-cols-2" @submit.prevent="submit">
                <UFormField
                    label="Título"
                    class="sm:col-span-2"
                    :error="form.errors.title"
                >
                    <UInput
                        v-model="form.title"
                        type="text"
                        class="w-full"
                        :aria-invalid="Boolean(form.errors.title) || undefined"
                    />
                </UFormField>

                <UFormField label="Categoría" :error="form.errors.category_id">
                    <USelect
                        v-model="form.category_id"
                        :items="categoryItems"
                        placeholder="Seleccioná"
                        class="w-full"
                        :aria-invalid="
                            Boolean(form.errors.category_id) || undefined
                        "
                    />
                </UFormField>

                <UFormField label="Tipo">
                    <USelect
                        v-model="form.type"
                        :items="typeItems"
                        class="w-full"
                    />
                </UFormField>

                <UFormField
                    label="Descripción"
                    class="sm:col-span-2"
                    :error="form.errors.description"
                >
                    <UTextarea
                        v-model="form.description"
                        :rows="3"
                        class="w-full"
                        :aria-invalid="
                            Boolean(form.errors.description) || undefined
                        "
                    />
                </UFormField>

                <UFormField label="Precio habitual (Gs.)">
                    <UInput
                        v-model.number="form.regular_price"
                        type="number"
                        min="0"
                        class="w-full"
                    />
                </UFormField>

                <UFormField label="Descuento / valor (Gs. o %)">
                    <UInput
                        v-model.number="form.discount_value"
                        type="number"
                        min="0"
                        class="w-full"
                    />
                </UFormField>

                <UFormField label="Precio preferencial (Gs.)">
                    <UInput
                        v-model.number="form.preferred_price"
                        type="number"
                        min="0"
                        class="w-full"
                    />
                </UFormField>

                <UFormField label="Vigencia del cupón (horas)">
                    <UInput
                        v-model.number="form.coupon_valid_hours"
                        type="number"
                        min="1"
                        max="720"
                        class="w-full"
                    />
                </UFormField>

                <UFormField label="Desde" :error="form.errors.starts_at">
                    <UInput
                        v-model="form.starts_at"
                        type="date"
                        class="w-full"
                        :aria-invalid="
                            Boolean(form.errors.starts_at) || undefined
                        "
                    />
                </UFormField>

                <UFormField label="Hasta" :error="form.errors.ends_at">
                    <UInput
                        v-model="form.ends_at"
                        type="date"
                        class="w-full"
                        :aria-invalid="
                            Boolean(form.errors.ends_at) || undefined
                        "
                    />
                </UFormField>

                <UFormField
                    label="Condiciones"
                    class="sm:col-span-2"
                    :error="form.errors.conditions"
                >
                    <UTextarea
                        v-model="form.conditions"
                        :rows="2"
                        class="w-full"
                        :aria-invalid="
                            Boolean(form.errors.conditions) || undefined
                        "
                    />
                </UFormField>

                <div class="sm:col-span-2">
                    <BusinessHoursEditor
                        v-model="form.weekly_schedule"
                        id-prefix="benefit-schedule"
                        title="Días y horarios de validez"
                        description="Días y franjas en que el cupón puede emitirse. Horario local de Paraguay (24 horas)."
                        :error="form.errors.weekly_schedule ?? ''"
                    />
                </div>

                <UFormField label="Cupos">
                    <UInput
                        v-model.number="form.stock"
                        type="number"
                        min="0"
                        class="w-full"
                    />
                </UFormField>

                <UFormField label="Límite por beneficiario">
                    <UInput
                        v-model.number="form.max_redemptions_per_member"
                        type="number"
                        min="1"
                        class="w-full"
                    />
                </UFormField>

                <UFormField label="Límite diario">
                    <UInput
                        v-model.number="form.max_redemptions_per_day"
                        type="number"
                        min="1"
                        class="w-full"
                    />
                </UFormField>

                <label
                    class="flex items-center gap-2 self-end text-sm sm:col-span-2"
                >
                    <input
                        v-model="form.no_accumulation"
                        type="checkbox"
                        class="size-4 rounded border-border-interactive"
                    />
                    <span class="font-medium text-foreground">
                        No acumulable con otras promociones
                    </span>
                </label>

                <fieldset class="sm:col-span-2">
                    <legend class="text-sm font-medium text-foreground">
                        Sucursales participantes
                    </legend>
                    <div class="mt-2 grid gap-2 sm:grid-cols-2">
                        <label
                            v-for="branch in branches"
                            :key="branch.id"
                            class="flex items-center gap-2 rounded-lg border border-border px-3 py-2 text-sm"
                        >
                            <input
                                v-model="form.branch_ids"
                                type="checkbox"
                                :value="branch.id"
                                class="size-4 rounded border-border-interactive"
                            />
                            <span>{{ branch.name }} · {{ branch.city }}</span>
                        </label>
                        <p
                            v-if="branches.length === 0"
                            class="text-sm text-muted-foreground"
                        >
                            Primero cargá una sucursal para asociar el
                            beneficio.
                        </p>
                    </div>
                    <p
                        v-if="form.errors.branch_ids"
                        class="mt-1 text-sm text-danger"
                    >
                        {{ form.errors.branch_ids }}
                    </p>
                </fieldset>

                <div class="sm:col-span-2">
                    <UButton
                        type="submit"
                        :loading="form.processing"
                        size="lg"
                        block
                    >
                        {{
                            benefit
                                ? 'Guardar y enviar a revisión'
                                : 'Crear beneficio'
                        }}
                    </UButton>
                </div>
            </form>
        </UCard>
    </main>
</template>
