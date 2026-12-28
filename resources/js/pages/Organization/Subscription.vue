<script setup lang="ts">
import PortalLayout from '../../layouts/PortalLayout.vue'
import { Link, router, useHttp } from '@inertiajs/vue3'
import { reactive, ref } from 'vue'
import { formatDate, formatGuaranies } from '../../lib/format'
import { statusLabel } from '../../lib/labels'

interface Subscription {
    id: number
    status: string
    billing_interval: string
    trial_started_at: string | null
    trial_ends_at: string | null
    commercial_acceptance_at: string | null
    protected_until: string | null
    annual_prepaid_at: string | null
    accepted_price_per_member: number | null
    billing_starts_on: string | null
    cutoff_day: number
    billing_anchor: string
    contract_started_on: string | null
    contract_ends_on: string | null
    additional_capacity: number
    scheduled_additional_capacity: number | null
    scheduled_capacity_effective_on: string | null
    cancellation_requested_at: string | null
    cancellation_effective_on: string | null
    renewal_mode: string
}

interface CapacitySummary {
    included_capacity: number
    additional_capacity: number
    total_capacity: number
    active_members: number
    available_slots: number
    scheduled_additional_capacity?: number | null
    scheduled_capacity_effective_on?: string | null
}

interface CapacityChange {
    id: number
    event_type: string
    delta: number
    capacity_after: number
    effective_on: string
    applied_at?: string | null
    reason?: string | null
}

interface LifecycleEvent {
    id: number
    event_type: string
    occurred_at: string
    effective_on?: string | null
}

interface Terms {
    plan_id: number
    minimum_fee: number
    included_members: number
    price_per_member: number
    annual_discount_percent: number
    protection_months: number
    currency: string
}

interface LineItem {
    benefit_program_id: number | null
    kind: string
    billable_members: number
    price_per_member: number
    subtotal: number
}

interface BillingRecord {
    id: number
    billable_members: number
    price_per_member: number
    amount: number
    net_amount: number
    tax_amount: number
    total_amount: number
    discount_amount: number
    currency: string
    record_kind: string
    fiscal_document_status: string
    is_internal: boolean
    line_items?: LineItem[] | null
    payments?: {
        id: number
        amount: number
        paid_on: string
        method: string
        status?: string
    }[]
}

interface Period {
    id: number
    starts_on: string
    ends_on: string
    status: string
}

interface Paginator {
    data: Period[]
    current_page: number
    last_page: number
    prev_page_url: string | null
    next_page_url: string | null
    total: number
}

defineProps<{
    organization: { trade_name: string }
    subscription: Subscription
    status: string
    enabled: boolean
    price: number
    terms: Terms
    protectedUntil: string | null
    period: { starts_on: string; ends_on: string; status: string } | null
    periods: Paginator
    records: BillingRecord[]
    paymentStatuses: Record<number, string>
    capacity: CapacitySummary
    capacityChanges: CapacityChange[]
    lifecycleEvents: LifecycleEvent[]
}>()

interface CapacityQuote {
    id: string
    current: number
    available: number
    delta: number
    new_capacity: number
    terms: { price_per_member: number }
    period_start: string
    period_end: string
    effective_on: string
    expires_at: string
    months: number
    subtotal: number
    discount: number
    net: number
    tax: number
    total: number
    monthly_net: number
    annual: boolean
}

const capacityForm = useHttp<{ delta: number; reason: string }, CapacityQuote>({
    delta: 1,
    reason: '',
})
const confirmation = useHttp<{ quote_id: string }, { message: string }>({
    quote_id: '',
})
const quote = ref<CapacityQuote | null>(null)
const quoteError = ref('')
const quoteStatus = ref('')

async function requestQuote(): Promise<void> {
    quote.value = null
    quoteError.value = ''
    quoteStatus.value = ''
    try {
        quote.value = await capacityForm.post(
            '/organization/subscription/capacity/quote',
        )
    } catch {
        quoteError.value =
            'No se pudo cotizar. Verificá que el contrato y la configuración fiscal estén vigentes.'
    }
}

const reductionForm = reactive({
    target_additional: 0,
    effective_on: '',
    reason: '',
    idempotency_key: '',
})
const cancellationForm = reactive({ reason: '', idempotency_key: '' })

async function expandCapacity(): Promise<void> {
    if (!quote.value || confirmation.processing) return
    confirmation.quote_id = quote.value.id
    quoteError.value = ''
    try {
        const result = await confirmation.post(
            '/organization/subscription/capacity/expand',
        )
        quote.value = null
        quoteStatus.value = result.message
        router.reload()
    } catch {
        quoteError.value =
            'No se pudo confirmar. Si se interrumpió la conexión, reintentá esta cotización. Si venció o cambió, solicitá otra.'
    }
}

function scheduleReduction(): void {
    router.post('/organization/subscription/capacity/reduce', {
        ...reductionForm,
        idempotency_key: reductionForm.idempotency_key || undefined,
    })
}

function requestCancellation(): void {
    router.post('/organization/subscription/cancel', {
        ...cancellationForm,
        idempotency_key: cancellationForm.idempotency_key || undefined,
    })
}

function withdrawCancellation(): void {
    router.post('/organization/subscription/cancel/withdraw', {
        ...cancellationForm,
        idempotency_key: cancellationForm.idempotency_key || undefined,
    })
}

const statusLabels: Record<string, string> = {
    pending: 'Pendiente',
    trialing: 'En prueba',
    active: 'Activa',
    expired: 'Vencida',
    suspended: 'Suspendida',
    cancelled: 'Cancelada',
}

const paymentLabels: Record<string, string> = {
    pending: 'Pendiente',
    partial: 'Parcial',
    paid: 'Pagado',
}

function formatGs(amount: number): string {
    return formatGuaranies(amount)
}

function paid(record: BillingRecord): number {
    return (record.payments || []).reduce(
        (total, payment) => total + payment.amount,
        0,
    )
}

function intervalLabel(interval: string): string {
    return interval === 'annual' ? 'Anual' : 'Mensual'
}

function kindLabel(kind: string): string {
    const labels: Record<string, string> = {
        minimum: 'Mínimo mensual',
        members: 'Colaboradores adicionales',
        employees: 'Empleados',
        customers: 'Clientes',
        partners: 'Socios',
    }
    return labels[kind] || kind
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-4xl space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 class="text-2xl font-bold text-primary">
                        Mi suscripción
                    </h1>
                    <p class="text-sm text-muted-foreground">
                        {{ organization.trade_name }}
                    </p>
                </div>
                <Link
                    href="/organization"
                    class="text-sm text-primary hover:underline"
                    >Volver al panel</Link
                >
            </div>

            <section
                class="grid gap-4 rounded-lg bg-surface p-6 shadow sm:grid-cols-2 lg:grid-cols-4"
            >
                <div>
                    <p class="text-sm text-muted-foreground">Estado</p>
                    <p
                        class="mt-1 font-semibold"
                        :class="enabled ? 'text-primary' : 'text-danger'"
                    >
                        {{ statusLabel(status) }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-muted-foreground">
                        Tarifa por miembro
                    </p>
                    <p class="mt-1 font-semibold">{{ formatGs(price) }}</p>
                </div>
                <div>
                    <p class="text-sm text-muted-foreground">Día de corte</p>
                    <p class="mt-1 font-semibold">
                        {{ subscription.cutoff_day }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-muted-foreground">Facturación</p>
                    <p class="mt-1 font-semibold">
                        {{ intervalLabel(subscription.billing_interval) }}
                        <span v-if="subscription.billing_interval === 'annual'"
                            >· {{ terms.annual_discount_percent }}%
                            descuento</span
                        >
                    </p>
                    <p class="text-xs text-muted-foreground">
                        {{
                            subscription.annual_prepaid_at
                                ? 'Pago anual registrado'
                                : 'Descuento anual al registrarse el pago completo'
                        }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-muted-foreground">Mínimo mensual</p>
                    <p class="mt-1 font-semibold">
                        {{ formatGs(terms.minimum_fee) }}
                    </p>
                    <p class="text-xs text-muted-foreground">
                        {{ terms.included_members }} colaboradores incluidos
                    </p>
                </div>
                <div>
                    <p class="text-sm text-muted-foreground">
                        Tarifa por adicional
                    </p>
                    <p class="mt-1 font-semibold">
                        {{ formatGs(terms.price_per_member) }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-muted-foreground">
                        Protección de condiciones
                    </p>
                    <p class="mt-1 font-semibold">
                        {{
                            formatDate(
                                protectedUntil || subscription.protected_until,
                            )
                        }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-muted-foreground">
                        Aceptación comercial
                    </p>
                    <p class="mt-1 font-semibold">
                        {{
                            subscription.commercial_acceptance_at
                                ? formatDate(
                                      subscription.commercial_acceptance_at,
                                  )
                                : 'Pendiente'
                        }}
                    </p>
                    <p class="text-xs text-muted-foreground">
                        {{
                            subscription.commercial_acceptance_at
                                ? 'Condiciones aceptadas y registradas por Nonify'
                                : 'Nonify registra la aceptación de las condiciones'
                        }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-muted-foreground">Prueba hasta</p>
                    <p class="mt-1 font-semibold">
                        {{ formatDate(subscription.trial_ends_at) }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-muted-foreground">
                        Primer período pago
                    </p>
                    <p class="mt-1 font-semibold">
                        {{ formatDate(subscription.billing_starts_on) }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-muted-foreground">Tarifa acordada</p>
                    <p class="mt-1 font-semibold">
                        {{
                            subscription.accepted_price_per_member
                                ? formatGs(
                                      subscription.accepted_price_per_member,
                                  )
                                : formatGs(price)
                        }}
                    </p>
                </div>
            </section>

            <section
                class="rounded-lg bg-surface p-6 shadow"
                aria-labelledby="capacity-heading"
            >
                <div class="flex flex-wrap items-start justify-between gap-3">
                    <div>
                        <h2
                            id="capacity-heading"
                            class="text-lg font-semibold text-foreground"
                        >
                            Capacidad contratada
                        </h2>
                        <p class="mt-1 text-sm text-muted-foreground">
                            La capacidad pagada es reutilizable. Las
                            ampliaciones se confirman expresamente.
                        </p>
                    </div>
                    <span class="text-sm text-muted-foreground">
                        Anclaje:
                        {{
                            subscription.billing_anchor ===
                            'contract_anniversary'
                                ? 'Aniversario de contratación'
                                : 'Día 1'
                        }}
                    </span>
                </div>
                <div class="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    <div class="rounded-lg border border-border p-4">
                        <p class="text-sm text-muted-foreground">
                            Incluida en el plan
                        </p>
                        <p class="mt-1 text-xl font-semibold">
                            {{ capacity.included_capacity }}
                        </p>
                    </div>
                    <div class="rounded-lg border border-border p-4">
                        <p class="text-sm text-muted-foreground">
                            Capacidad adicional
                        </p>
                        <p class="mt-1 text-xl font-semibold">
                            {{ capacity.additional_capacity }}
                        </p>
                    </div>
                    <div class="rounded-lg border border-border p-4">
                        <p class="text-sm text-muted-foreground">
                            Capacidad total
                        </p>
                        <p class="mt-1 text-xl font-semibold">
                            {{ capacity.total_capacity }}
                        </p>
                    </div>
                    <div class="rounded-lg border border-border p-4">
                        <p class="text-sm text-muted-foreground">
                            Colaboradores habilitados
                        </p>
                        <p class="mt-1 text-xl font-semibold">
                            {{ capacity.active_members }}
                        </p>
                    </div>
                    <div class="rounded-lg border border-border p-4">
                        <p class="text-sm text-muted-foreground">
                            Plazas disponibles
                        </p>
                        <p class="mt-1 text-xl font-semibold">
                            {{ capacity.available_slots }}
                        </p>
                    </div>
                    <div
                        class="rounded-lg border border-border p-4 sm:col-span-2 lg:col-span-3"
                    >
                        <p class="text-sm text-muted-foreground">Contrato</p>
                        <p class="mt-1 font-medium">
                            {{ formatDate(subscription.contract_started_on) }} —
                            {{ formatDate(subscription.contract_ends_on) }}
                        </p>
                        <p class="text-xs text-muted-foreground">
                            Renovación:
                            {{
                                subscription.renewal_mode === 'express_only'
                                    ? 'solo expresa'
                                    : 'renovación expresa registrada'
                            }}
                        </p>
                    </div>
                </div>

                <div
                    v-if="subscription.scheduled_additional_capacity !== null"
                    class="mt-4 rounded-lg border border-border p-3 text-sm"
                >
                    Reducción programada a
                    {{ subscription.scheduled_additional_capacity }} adicionales
                    para
                    {{
                        formatDate(
                            subscription.scheduled_capacity_effective_on,
                        )
                    }}.
                </div>

                <div class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-2">
                    <form
                        class="flex flex-col gap-3 rounded-lg border border-border p-4"
                        @submit.prevent="requestQuote"
                    >
                        <h3 class="font-semibold">
                            Solicitar ampliación de capacidad
                        </h3>
                        <label class="text-sm" for="expand-delta"
                            >Plazas adicionales a contratar</label
                        >
                        <input
                            id="expand-delta"
                            v-model.number="capacityForm.delta"
                            @input="quote = null"
                            :disabled="
                                capacityForm.processing ||
                                confirmation.processing
                            "
                            type="number"
                            min="1"
                            class="w-full min-w-0 rounded border border-border px-3 py-2"
                        />
                        <label class="text-sm" for="expand-reason"
                            >Motivo</label
                        >
                        <input
                            id="expand-reason"
                            v-model="capacityForm.reason"
                            @input="quote = null"
                            :disabled="
                                capacityForm.processing ||
                                confirmation.processing
                            "
                            type="text"
                            class="w-full min-w-0 rounded border border-border px-3 py-2"
                        />
                        <button
                            type="submit"
                            :disabled="
                                capacityForm.processing ||
                                confirmation.processing
                            "
                            class="rounded-lg bg-primary px-4 py-2 text-primary-foreground"
                        >
                            {{
                                capacityForm.processing
                                    ? 'Cotizando…'
                                    : 'Solicitar cotización'
                            }}
                        </button>
                        <p v-if="quoteError" role="alert" class="text-sm">
                            {{ quoteError }}
                        </p>
                        <p v-if="quoteStatus" role="status" class="text-sm">
                            {{ quoteStatus }}
                        </p>
                        <section
                            v-if="quote"
                            aria-label="Cotización de ampliación"
                            class="space-y-3 text-sm"
                        >
                            <dl class="space-y-1">
                                <div>
                                    <dt class="font-semibold">
                                        Capacidad actual y disponible
                                    </dt>
                                    <dd>
                                        {{ quote.current }} contratadas ·
                                        {{ quote.available }} disponibles
                                    </dd>
                                </div>
                                <div>
                                    <dt class="font-semibold">
                                        Ampliación y nueva capacidad
                                    </dt>
                                    <dd>
                                        {{ quote.delta }} adicionales ·
                                        {{ quote.new_capacity }} en total
                                    </dd>
                                </div>
                                <div>
                                    <dt class="font-semibold">
                                        Precio unitario mensual
                                    </dt>
                                    <dd>
                                        {{
                                            formatGuaranies(
                                                quote.terms.price_per_member,
                                            )
                                        }}
                                    </dd>
                                </div>
                                <div>
                                    <dt class="font-semibold">
                                        Período contractual
                                    </dt>
                                    <dd>
                                        {{ formatDate(quote.period_start) }}
                                        hasta el inicio del
                                        {{ formatDate(quote.period_end) }}
                                    </dd>
                                </div>
                                <div>
                                    <dt class="font-semibold">
                                        Fecha efectiva
                                    </dt>
                                    <dd>
                                        {{ formatDate(quote.effective_on) }}
                                    </dd>
                                </div>
                                <div>
                                    <dt class="font-semibold">
                                        Condiciones de cobro
                                    </dt>
                                    <dd>
                                        {{
                                            quote.annual
                                                ? `Complemento por ${quote.months} meses restantes, incluido el de activación`
                                                : 'Cargo por el período completo, sin prorrateo'
                                        }}
                                    </dd>
                                </div>
                                <div>
                                    <dt class="font-semibold">Subtotal</dt>
                                    <dd>
                                        {{ formatGuaranies(quote.subtotal) }}
                                    </dd>
                                </div>
                                <div>
                                    <dt class="font-semibold">Descuento</dt>
                                    <dd>
                                        {{ formatGuaranies(quote.discount) }}
                                    </dd>
                                </div>
                                <div>
                                    <dt class="font-semibold">Neto</dt>
                                    <dd>{{ formatGuaranies(quote.net) }}</dd>
                                </div>
                                <div>
                                    <dt class="font-semibold">Impuestos</dt>
                                    <dd>{{ formatGuaranies(quote.tax) }}</dd>
                                </div>
                                <div>
                                    <dt class="font-semibold">
                                        Total a autorizar
                                    </dt>
                                    <dd>{{ formatGuaranies(quote.total) }}</dd>
                                </div>
                                <div v-if="!quote.annual">
                                    <dt class="font-semibold">
                                        Nueva mensualidad neta
                                    </dt>
                                    <dd>
                                        {{ formatGuaranies(quote.monthly_net) }}
                                    </dd>
                                </div>
                            </dl>
                            <button
                                type="button"
                                class="rounded-lg bg-primary px-4 py-2 text-primary-foreground"
                                :disabled="confirmation.processing"
                                @click="expandCapacity"
                            >
                                {{
                                    confirmation.processing
                                        ? 'Confirmando…'
                                        : 'Confirmar ampliación'
                                }}
                            </button>
                            <button
                                type="button"
                                class="block rounded-lg border border-border px-4 py-2"
                                :disabled="confirmation.processing"
                                @click="quote = null"
                            >
                                Descartar cotización
                            </button>
                        </section>
                    </form>
                    <form
                        class="flex flex-col gap-3 rounded-lg border border-border p-4"
                        @submit.prevent="scheduleReduction"
                    >
                        <h3 class="font-semibold">Programar reducción</h3>
                        <label class="text-sm" for="reduce-target"
                            >Capacidad adicional objetivo</label
                        >
                        <input
                            id="reduce-target"
                            v-model.number="reductionForm.target_additional"
                            type="number"
                            min="0"
                            class="w-full min-w-0 rounded border border-border px-3 py-2"
                        />
                        <label class="text-sm" for="reduce-date"
                            >Fecha efectiva (opcional)</label
                        >
                        <input
                            id="reduce-date"
                            v-model="reductionForm.effective_on"
                            type="date"
                            class="w-full min-w-0 rounded border border-border px-3 py-2"
                        />
                        <button
                            type="submit"
                            class="rounded-lg border border-border px-4 py-2"
                        >
                            Programar reducción
                        </button>
                    </form>
                </div>

                <div class="mt-6 rounded-lg border border-border p-4">
                    <h3 class="font-semibold">Cancelación de suscripción</h3>
                    <p
                        v-if="subscription.cancellation_effective_on"
                        class="mt-2 text-sm text-muted-foreground"
                    >
                        Cancelación programada para
                        {{
                            formatDate(subscription.cancellation_effective_on)
                        }}. El acceso continúa hasta esa fecha.
                    </p>
                    <div class="mt-3 flex flex-wrap gap-3">
                        <form
                            class="flex min-w-0 flex-1 flex-wrap gap-2"
                            @submit.prevent="requestCancellation"
                        >
                            <label class="sr-only" for="cancel-reason"
                                >Motivo de cancelación</label
                            >
                            <input
                                id="cancel-reason"
                                v-model="cancellationForm.reason"
                                type="text"
                                placeholder="Motivo (opcional)"
                                class="min-w-0 flex-[1_1_12rem] rounded border border-border px-3 py-2"
                            />
                            <button
                                type="submit"
                                class="rounded-lg border border-border px-4 py-2"
                            >
                                Solicitar cancelación
                            </button>
                        </form>
                        <button
                            v-if="subscription.cancellation_effective_on"
                            type="button"
                            class="rounded-lg border border-border px-4 py-2"
                            @click="withdrawCancellation"
                        >
                            Retirar cancelación
                        </button>
                    </div>
                </div>

                <div v-if="capacityChanges.length" class="mt-6">
                    <h3 class="font-semibold">Historial de capacidad</h3>
                    <ul class="mt-2 space-y-1 text-sm text-muted-foreground">
                        <li v-for="change in capacityChanges" :key="change.id">
                            {{ formatDate(change.effective_on) }} ·
                            {{ change.event_type }} ·
                            {{ change.delta >= 0 ? '+' : ''
                            }}{{ change.delta }} → {{ change.capacity_after }}
                        </li>
                    </ul>
                </div>
            </section>

            <section class="rounded-lg bg-surface p-6 shadow">
                <h2 class="text-lg font-semibold text-foreground">
                    Historial de facturación
                </h2>
                <p class="mt-1 text-sm text-muted-foreground">
                    Registros internos, no son facturas tributarias.
                </p>

                <div class="mt-4 overflow-x-auto">
                    <table class="min-w-full divide-y divide-border text-sm">
                        <thead
                            class="bg-surface text-left text-muted-foreground"
                        >
                            <tr>
                                <th class="px-3 py-2">Registro</th>
                                <th class="px-3 py-2">Detalle</th>
                                <th class="px-3 py-2">Miembros</th>
                                <th class="px-3 py-2">Importe</th>
                                <th class="px-3 py-2">Estado</th>
                                <th class="px-3 py-2">Pagos</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-border">
                            <tr v-for="record in records" :key="record.id">
                                <td class="px-3 py-2">Período facturado</td>
                                <td class="px-3 py-2">
                                    <ul
                                        class="space-y-1 text-xs text-muted-foreground"
                                    >
                                        <li
                                            v-for="(
                                                line, index
                                            ) in record.line_items || []"
                                            :key="index"
                                        >
                                            {{ kindLabel(line.kind) }}:
                                            {{ line.billable_members }} ×
                                            {{
                                                formatGs(line.price_per_member)
                                            }}
                                            =
                                            {{ formatGs(line.subtotal) }}
                                        </li>
                                    </ul>
                                </td>
                                <td class="px-3 py-2">
                                    {{ record.billable_members }}
                                </td>
                                <td class="px-3 py-2">
                                    {{ formatGs(record.amount) }}
                                </td>
                                <td class="px-3 py-2">
                                    <span
                                        :class="
                                            paymentStatuses[record.id] ===
                                            'paid'
                                                ? 'text-primary'
                                                : 'text-warning'
                                        "
                                    >
                                        {{
                                            paymentLabels[
                                                paymentStatuses[record.id]
                                            ] || 'Pendiente'
                                        }}
                                    </span>
                                </td>
                                <td class="px-3 py-2">
                                    <span
                                        :class="
                                            paid(record) >= record.amount
                                                ? 'text-primary'
                                                : 'text-warning'
                                        "
                                    >
                                        {{ formatGs(paid(record)) }}
                                    </span>
                                </td>
                            </tr>
                            <tr v-if="records.length === 0">
                                <td
                                    colspan="6"
                                    class="px-3 py-6 text-center text-muted-foreground"
                                >
                                    Todavía no hay registros.
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </section>

            <section class="rounded-lg bg-surface p-6 shadow">
                <h2 class="text-lg font-semibold text-foreground">Períodos</h2>
                <p class="mt-1 text-sm text-muted-foreground">
                    Rango y estado de cada período de facturación.
                </p>

                <div class="mt-4 overflow-x-auto">
                    <table class="min-w-full divide-y divide-border text-sm">
                        <thead
                            class="bg-surface text-left text-muted-foreground"
                        >
                            <tr>
                                <th class="px-3 py-2">Desde</th>
                                <th class="px-3 py-2">Hasta</th>
                                <th class="px-3 py-2">Estado</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-border">
                            <tr v-for="item in periods.data" :key="item.id">
                                <td class="px-3 py-2">
                                    {{ formatDate(item.starts_on) }}
                                </td>
                                <td class="px-3 py-2">
                                    {{ formatDate(item.ends_on) }}
                                </td>
                                <td class="px-3 py-2">
                                    {{ statusLabel(item.status) }}
                                </td>
                            </tr>
                            <tr v-if="periods.data.length === 0">
                                <td
                                    colspan="3"
                                    class="px-3 py-6 text-center text-muted-foreground"
                                >
                                    Sin períodos registrados.
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>

                <div class="mt-4 flex flex-wrap items-center gap-3 text-sm">
                    <a
                        v-if="periods.prev_page_url"
                        :href="periods.prev_page_url"
                        class="text-primary hover:underline"
                        >Anterior</a
                    >
                    <span class="text-muted-foreground"
                        >Página {{ periods.current_page }} de
                        {{ periods.last_page }}</span
                    >
                    <a
                        v-if="periods.next_page_url"
                        :href="periods.next_page_url"
                        class="text-primary hover:underline"
                        >Siguiente</a
                    >
                </div>
            </section>
        </div>
    </main>
</template>
