<script setup lang="ts">
import { router } from '@inertiajs/vue3'
import { reactive } from 'vue'

interface Terms {
    plan_id: number
    minimum_fee: number
    included_members: number
    price_per_member: number
    annual_discount_percent: number
    protection_months: number
    currency: string
}

const props = defineProps<{
    organizationId: number | null
    terms: Terms
    title: string
}>()

const form = reactive({
    minimum_fee: props.terms.minimum_fee,
    included_members: props.terms.included_members,
    price_per_member: props.terms.price_per_member,
    annual_discount_percent: props.terms.annual_discount_percent,
    protection_months: props.terms.protection_months,
    currency: props.terms.currency,
    benefit_program_kind: '',
    starts_at: '',
    notes: '',
})

const errors = reactive<Record<string, string>>({})

function submit(): void {
    const url =
        props.organizationId === null
            ? '/admin/pricing'
            : `/admin/subscriptions/${props.organizationId}/pricing`

    router.post(
        url,
        { ...form },
        {
            preserveScroll: true,
            onError: (bag) => {
                for (const key of Object.keys(errors)) {
                    delete errors[key]
                }
                Object.assign(errors, bag)
            },
            onSuccess: () => {
                form.notes = ''
                form.starts_at = ''
            },
        },
    )
}
</script>

<template>
    <form class="cm-card" style="padding: 22px 24px" @submit.prevent="submit">
        <h2 class="cm-title-sm">{{ title }}</h2>
        <p class="cm-subtitle">
            Los valores vigentes se aplican a los períodos que se cierren desde
            la fecha de vigencia.
        </p>

        <div
            class="cm-grid"
            style="
                display: grid;
                gap: 12px;
                grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
                margin-top: 14px;
            "
        >
            <label>
                <span class="cm-muted">Mínimo mensual (Gs.)</span>
                <input
                    v-model.number="form.minimum_fee"
                    type="number"
                    min="0"
                    class="cm-input"
                    aria-label="Mínimo mensual"
                />
                <span v-if="errors.minimum_fee" class="cm-error">{{
                    errors.minimum_fee
                }}</span>
            </label>
            <label>
                <span class="cm-muted">Colaboradores incluidos</span>
                <input
                    v-model.number="form.included_members"
                    type="number"
                    min="0"
                    class="cm-input"
                    aria-label="Colaboradores incluidos"
                />
                <span v-if="errors.included_members" class="cm-error">{{
                    errors.included_members
                }}</span>
            </label>
            <label>
                <span class="cm-muted">Precio por adicional (Gs.)</span>
                <input
                    v-model.number="form.price_per_member"
                    type="number"
                    min="0"
                    class="cm-input"
                    aria-label="Precio por colaborador adicional"
                />
                <span v-if="errors.price_per_member" class="cm-error">{{
                    errors.price_per_member
                }}</span>
            </label>
            <label>
                <span class="cm-muted">Descuento anual (%)</span>
                <input
                    v-model.number="form.annual_discount_percent"
                    type="number"
                    min="10"
                    max="100"
                    class="cm-input"
                    aria-label="Descuento anual"
                />
                <span v-if="errors.annual_discount_percent" class="cm-error">{{
                    errors.annual_discount_percent
                }}</span>
            </label>
            <label>
                <span class="cm-muted">Protección (meses)</span>
                <input
                    v-model.number="form.protection_months"
                    type="number"
                    min="12"
                    max="60"
                    class="cm-input"
                    aria-label="Meses de protección"
                />
                <span v-if="errors.protection_months" class="cm-error">{{
                    errors.protection_months
                }}</span>
            </label>
            <label v-if="organizationId !== null">
                <span class="cm-muted">Programa</span>
                <select
                    v-model="form.benefit_program_kind"
                    class="cm-input"
                    aria-label="Programa"
                >
                    <option value="">Todos</option>
                    <option value="employees">Empleados</option>
                    <option value="customers">Clientes</option>
                    <option value="partners">Socios</option>
                </select>
                <span v-if="errors.benefit_program_kind" class="cm-error">{{
                    errors.benefit_program_kind
                }}</span>
            </label>
            <label>
                <span class="cm-muted">Vigencia desde</span>
                <input
                    v-model="form.starts_at"
                    type="date"
                    class="cm-input"
                    aria-label="Fecha de vigencia"
                />
                <span v-if="errors.starts_at" class="cm-error">{{
                    errors.starts_at
                }}</span>
            </label>
            <label>
                <span class="cm-muted">Motivo / notas</span>
                <input
                    v-model="form.notes"
                    type="text"
                    maxlength="500"
                    class="cm-input"
                    aria-label="Motivo del acuerdo"
                />
                <span v-if="errors.notes" class="cm-error">{{
                    errors.notes
                }}</span>
            </label>
        </div>

        <div class="cm-toolbar" style="margin-top: 14px">
            <button type="submit" class="cm-btn cm-btn-success">
                Guardar tarifa
            </button>
            <span class="cm-muted"
                >Moneda: {{ currencyLabel(form.currency) }}</span
            >
        </div>
    </form>
</template>
import { currencyLabel } from '../../../lib/labels'
