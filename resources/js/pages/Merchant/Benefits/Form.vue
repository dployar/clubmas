<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { Link, useForm } from '@inertiajs/vue3'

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

const scheduleText = props.benefit?.weekly_schedule
    ? Object.entries(props.benefit.weekly_schedule)
          .map(([day, hours]) => `${day}: ${hours}`)
          .join('\n')
    : ''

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
    weekly_schedule: scheduleText,
    coupon_valid_hours: props.benefit?.coupon_valid_hours ?? 48,
    max_redemptions_per_member: props.benefit?.max_redemptions_per_member ?? '',
    max_redemptions_per_day: props.benefit?.max_redemptions_per_day ?? '',
    stock: props.benefit?.stock ?? '',
    no_accumulation: props.benefit?.no_accumulation ?? false,
    branch_ids: props.selectedBranches,
})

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
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-3xl space-y-4">
            <div class="flex items-center justify-between">
                <h1 class="text-2xl font-bold text-primary">
                    {{ benefit ? 'Editar beneficio' : 'Nuevo beneficio' }}
                </h1>
                <p class="mt-2 text-sm text-muted-foreground">
                    Este beneficio se publica en el catálogo compartido. Las
                    condiciones no deben prometer exclusividad por organización.
                </p>
                <Link
                    href="/merchant/benefits"
                    class="text-sm text-primary hover:underline"
                    >Volver</Link
                >
            </div>
            <p class="rounded bg-warning/10 px-4 py-3 text-sm text-warning">
                Todo beneficio creado o editado queda pendiente de aprobación de
                Nonify y oculto del catálogo hasta publicarse.
            </p>

            <form
                class="grid gap-4 rounded-lg bg-surface p-6 shadow sm:grid-cols-2"
                @submit.prevent="submit"
            >
                <label class="block text-sm sm:col-span-2">
                    <span class="font-medium text-foreground">Título</span>
                    <input
                        v-model="form.title"
                        type="text"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                    <span v-if="form.errors.title" class="text-danger">{{
                        form.errors.title
                    }}</span>
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground">Categoría</span>
                    <select
                        v-model="form.category_id"
                        class="mt-1 w-full rounded border-border-interactive"
                    >
                        <option value="" disabled>Seleccioná</option>
                        <option
                            v-for="category in categories"
                            :key="category.id"
                            :value="category.id"
                        >
                            {{ category.name }}
                        </option>
                    </select>
                    <span v-if="form.errors.category_id" class="text-danger">{{
                        form.errors.category_id
                    }}</span>
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground">Tipo</span>
                    <select
                        v-model="form.type"
                        class="mt-1 w-full rounded border-border-interactive"
                    >
                        <option value="percentage">Porcentaje</option>
                        <option value="fixed_amount">Importe fijo</option>
                        <option value="preferred_price">
                            Precio preferencial
                        </option>
                        <option value="promotion">Promoción</option>
                        <option value="free">Gratis</option>
                        <option value="courtesy">Cortesía</option>
                    </select>
                </label>

                <label class="block text-sm sm:col-span-2">
                    <span class="font-medium text-foreground">Descripción</span>
                    <textarea
                        v-model="form.description"
                        rows="3"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                    <span v-if="form.errors.description" class="text-danger">{{
                        form.errors.description
                    }}</span>
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground"
                        >Precio habitual (Gs.)</span
                    >
                    <input
                        v-model.number="form.regular_price"
                        type="number"
                        min="0"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground"
                        >Descuento / valor (Gs. o %)</span
                    >
                    <input
                        v-model.number="form.discount_value"
                        type="number"
                        min="0"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground"
                        >Precio preferencial (Gs.)</span
                    >
                    <input
                        v-model.number="form.preferred_price"
                        type="number"
                        min="0"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground"
                        >Vigencia del cupón (horas)</span
                    >
                    <input
                        v-model.number="form.coupon_valid_hours"
                        type="number"
                        min="1"
                        max="720"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground">Desde</span>
                    <input
                        v-model="form.starts_at"
                        type="date"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                    <span v-if="form.errors.starts_at" class="text-danger">{{
                        form.errors.starts_at
                    }}</span>
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground">Hasta</span>
                    <input
                        v-model="form.ends_at"
                        type="date"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                    <span v-if="form.errors.ends_at" class="text-danger">{{
                        form.errors.ends_at
                    }}</span>
                </label>

                <label class="block text-sm sm:col-span-2">
                    <span class="font-medium text-foreground">Condiciones</span>
                    <textarea
                        v-model="form.conditions"
                        rows="2"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                    <span v-if="form.errors.conditions" class="text-danger">{{
                        form.errors.conditions
                    }}</span>
                </label>

                <label class="block text-sm sm:col-span-2">
                    <span class="font-medium text-foreground"
                        >Días y horarios</span
                    >
                    <textarea
                        v-model="form.weekly_schedule"
                        rows="4"
                        placeholder="lunes: 08:00-18:00&#10;sábado: 08:00-13:00"
                        class="mt-1 w-full rounded border-border-interactive font-mono text-sm"
                    />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground">Cupos</span>
                    <input
                        v-model.number="form.stock"
                        type="number"
                        min="0"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground"
                        >Límite por beneficiario</span
                    >
                    <input
                        v-model.number="form.max_redemptions_per_member"
                        type="number"
                        min="1"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-foreground"
                        >Límite diario</span
                    >
                    <input
                        v-model.number="form.max_redemptions_per_day"
                        type="number"
                        min="1"
                        class="mt-1 w-full rounded border-border-interactive"
                    />
                </label>

                <label class="flex items-center gap-2 text-sm">
                    <input
                        v-model="form.no_accumulation"
                        type="checkbox"
                        class="rounded border-border-interactive"
                    />
                    <span class="font-medium text-foreground"
                        >No acumulable con otras promociones</span
                    >
                </label>

                <fieldset class="text-sm sm:col-span-2">
                    <legend class="font-medium text-foreground">
                        Sucursales participantes
                    </legend>
                    <div class="mt-2 grid gap-2 sm:grid-cols-2">
                        <label
                            v-for="branch in branches"
                            :key="branch.id"
                            class="flex items-center gap-2"
                        >
                            <input
                                v-model="form.branch_ids"
                                type="checkbox"
                                :value="branch.id"
                                class="rounded border-border-interactive"
                            />
                            {{ branch.name }} · {{ branch.city }}
                        </label>
                    </div>
                    <span v-if="form.errors.branch_ids" class="text-danger">{{
                        form.errors.branch_ids
                    }}</span>
                </fieldset>

                <button
                    type="submit"
                    :disabled="form.processing"
                    class="rounded bg-primary px-5 py-3 font-medium text-primary-foreground hover:bg-primary-hover disabled:opacity-50 sm:col-span-2"
                >
                    {{
                        benefit
                            ? 'Guardar y enviar a revisión'
                            : 'Crear beneficio'
                    }}
                </button>
            </form>
        </div>
    </main>
</template>
