<script setup lang="ts">
import { router } from '@inertiajs/vue3'
import { reactive } from 'vue'
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { formatDate, formatGuaranies } from '../../../lib/format'
import { paymentMethodLabel } from '../../../lib/labels'

interface Payment {
    id: number
    amount: number
    paid_on: string
    method: string
    reference: string | null
    receipt_path: string | null
    status: string
    reversed_at?: string | null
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
    due_on: string | null
    line_items: LineItem[] | null
    status: string
    review_note: string | null
    is_internal: boolean
    billing_period: {
        starts_on: string
        ends_on: string
        status: string
        subscription?: {
            organization?: { trade_name: string } | null
        } | null
    } | null
    payments: Payment[]
}

const props = defineProps<{ records: BillingRecord[] }>()

const amounts = reactive<Record<number, number>>({})
const paidOn = reactive<Record<number, string>>({})
const methods = reactive<Record<number, string>>({})
const references = reactive<Record<number, string>>({})
const receipts = reactive<Record<number, string>>({})
const confirmAmounts = reactive<Record<number, number>>({})
const confirmNotes = reactive<Record<number, string>>({})
const adjustmentAmounts = reactive<Record<number, number>>({})
const adjustmentReasons = reactive<Record<number, string>>({})
const reversalReasons = reactive<Record<number, string>>({})

const paymentLabels: Record<string, string> = {
    pending: 'Pendiente',
    partial: 'Parcial',
    paid: 'Pagado',
}
const kindLabels: Record<string, string> = {
    employees: 'Empleados',
    customers: 'Clientes',
    partners: 'Socios',
}

function paid(record: BillingRecord): number {
    return record.payments
        .filter((payment) => payment.status !== 'reversed')
        .reduce((total, payment) => total + payment.amount, 0)
}

function reconcilePayment(paymentID: number): void {
    router.post(`/admin/billing/payments/${paymentID}/reconcile`, {})
}

function reversePayment(paymentID: number): void {
    router.post(`/admin/billing/payments/${paymentID}/reverse`, {
        reason: reversalReasons[paymentID] || '',
    })
}

function createAdjustment(recordID: number): void {
    const amount = adjustmentAmounts[recordID] || 0
    router.post(`/admin/billing/${recordID}/adjustments`, {
        kind: 'credit',
        net_amount: amount,
        tax_amount: 0,
        total_amount: amount,
        reason: adjustmentReasons[recordID] || 'Ajuste administrativo',
    })
}

function paymentStatus(record: BillingRecord): string {
    const total = paid(record)
    if (total <= 0) {
        return 'pending'
    }
    return total >= record.amount ? 'paid' : 'partial'
}

function registerPayment(recordID: number): void {
    router.post(`/admin/billing/${recordID}/payments`, {
        amount: amounts[recordID] || 0,
        paid_on: paidOn[recordID] || '',
        method: methods[recordID] || 'transfer',
        reference: references[recordID] || '',
        receipt_path: receipts[recordID] || '',
    })
}

function confirmRecord(recordID: number): void {
    router.post(`/admin/billing/${recordID}/confirm`, {
        amount: confirmAmounts[recordID] || 0,
        note: confirmNotes[recordID] || '',
    })
}

function formatGs(amount: number): string {
    return formatGuaranies(amount)
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <header class="cm-page-header">
        <div>
            <h1 class="cm-title">Facturación interna</h1>
            <p class="cm-subtitle">Seguimiento de cobros por institución</p>
        </div>
        <a href="/admin/subscriptions" class="cm-btn cm-btn-outline"
            >Suscripciones</a
        >
    </header>

    <p class="cm-alert-warning">
        Estos registros son internos de Nonify y no constituyen facturas
        tributarias válidas.
    </p>

    <article
        v-for="record in props.records"
        :key="record.id"
        class="cm-card"
        style="
            padding: 26px 28px;
            display: flex;
            flex-direction: column;
            gap: 22px;
        "
    >
        <div class="cm-page-header" style="align-items: flex-start">
            <div>
                <h2 class="cm-title-sm">
                    {{
                        record.billing_period?.subscription?.organization
                            ?.trade_name || 'Institución'
                    }}
                </h2>
                <div class="cm-muted">
                    Período
                    {{ formatDate(record.billing_period?.starts_on) }} al
                    {{ formatDate(record.billing_period?.ends_on) }}
                </div>
            </div>
            <div style="text-align: right">
                <h2 class="cm-title-sm">
                    {{
                        record.status === 'pending_review'
                            ? 'Pendiente de revisión'
                            : formatGs(record.total_amount || record.amount)
                    }}
                </h2>
                <div class="cm-muted">
                    Neto {{ formatGs(record.net_amount) }} · IVA
                    {{ formatGs(record.tax_amount) }}
                    <span v-if="record.discount_amount">
                        · Descuento {{ formatGs(record.discount_amount) }}</span
                    >
                    ·
                    {{
                        record.fiscal_document_status ===
                        'not_applicable_internal'
                            ? 'Comprobante interno no fiscal'
                            : record.fiscal_document_status
                    }}
                </div>
                <div style="margin-top: 6px">
                    <span
                        :class="[
                            'cm-badge',
                            paymentStatus(record) === 'paid'
                                ? 'cm-badge-success'
                                : 'cm-badge-warning',
                        ]"
                    >
                        {{ paymentLabels[paymentStatus(record)] }} ·
                        {{ formatGs(paid(record)) }}
                    </span>
                </div>
            </div>
        </div>

        <div v-if="record.status === 'pending_review'" class="cm-alert-warning">
            {{
                record.review_note ||
                'El cierre atrasado no pudo reconstruirse con los datos históricos.'
            }}
        </div>

        <table
            v-if="record.line_items && record.line_items.length"
            class="cm-table"
        >
            <thead>
                <tr>
                    <th>Programa</th>
                    <th>Miembros</th>
                    <th>Tarifa</th>
                    <th>Subtotal</th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="(line, index) in record.line_items" :key="index">
                    <td>
                        {{
                            line.kind
                                ? kindLabels[line.kind] || line.kind
                                : 'Sin programa'
                        }}
                    </td>
                    <td>{{ line.billable_members }}</td>
                    <td>{{ formatGs(line.price_per_member) }}</td>
                    <td>{{ formatGs(line.subtotal) }}</td>
                </tr>
            </tbody>
        </table>

        <div
            v-if="record.payments.length"
            style="border-top: 1px solid var(--color-border); padding-top: 18px"
        >
            <strong>Pagos</strong>
            <ul
                style="
                    margin-top: 8px;
                    font-size: 15px;
                    color: var(--color-muted-foreground);
                "
            >
                <li
                    v-for="payment in record.payments"
                    :key="payment.id"
                    class="flex flex-wrap items-center gap-2"
                >
                    {{ formatDate(payment.paid_on) }} ·
                    {{ formatGs(payment.amount) }} ·
                    {{ paymentMethodLabel(payment.method) }}
                    <span v-if="payment.reference">
                        · {{ payment.reference }}</span
                    >
                    <span v-if="payment.receipt_path">
                        · {{ payment.receipt_path }}</span
                    >
                    <span>· {{ payment.status || 'registered' }}</span>
                    <button
                        v-if="payment.status === 'registered'"
                        type="button"
                        class="cm-btn cm-btn-outline"
                        @click="reconcilePayment(payment.id)"
                    >
                        Conciliar
                    </button>
                    <template v-if="payment.status !== 'reversed'">
                        <input
                            v-model="reversalReasons[payment.id]"
                            type="text"
                            placeholder="Motivo reversión"
                            class="cm-input"
                            style="max-width: 160px"
                            :aria-label="`Motivo de reversión del pago ${payment.id}`"
                        />
                        <button
                            type="button"
                            class="cm-btn cm-btn-outline"
                            @click="reversePayment(payment.id)"
                        >
                            Revertir
                        </button>
                    </template>
                </li>
            </ul>
        </div>

        <form
            v-if="record.status === 'pending_review'"
            class="cm-toolbar"
            style="border-top: 1px solid var(--color-border); padding-top: 18px"
            @submit.prevent="confirmRecord(record.id)"
        >
            <input
                v-model.number="confirmAmounts[record.id]"
                type="number"
                min="0"
                placeholder="Importe confirmado"
                class="cm-input"
                style="max-width: 180px"
                aria-label="Importe confirmado"
            />
            <input
                v-model="confirmNotes[record.id]"
                type="text"
                placeholder="Nota de revisión"
                class="cm-input"
                style="max-width: 260px"
                aria-label="Nota de revisión"
            />
            <button type="submit" class="cm-btn cm-btn-success">
                Confirmar cierre
            </button>
        </form>

        <form
            v-else
            class="cm-toolbar"
            style="border-top: 1px solid var(--color-border); padding-top: 18px"
            @submit.prevent="registerPayment(record.id)"
        >
            <input
                v-model.number="amounts[record.id]"
                type="number"
                min="1"
                placeholder="Importe"
                class="cm-input"
                style="max-width: 150px"
                aria-label="Importe"
            />
            <input
                v-model="paidOn[record.id]"
                type="date"
                class="cm-input"
                style="max-width: 160px"
                aria-label="Fecha de pago"
            />
            <select
                v-model="methods[record.id]"
                class="cm-input"
                style="max-width: 160px"
                aria-label="Método"
            >
                <option value="" disabled>Método</option>
                <option value="transfer">Transferencia</option>
                <option value="cash">Efectivo</option>
                <option value="other">Otro</option>
            </select>
            <input
                v-model="references[record.id]"
                type="text"
                placeholder="Referencia"
                class="cm-input"
                style="max-width: 180px"
                aria-label="Referencia de la transferencia"
            />
            <input
                v-model="receipts[record.id]"
                type="text"
                placeholder="Comprobante"
                class="cm-input"
                style="max-width: 180px"
                aria-label="Comprobante"
            />
            <button type="submit" class="cm-btn cm-btn-success">
                Registrar pago
            </button>
        </form>

        <form
            v-if="record.status === 'issued'"
            class="cm-toolbar"
            style="border-top: 1px solid var(--color-border); padding-top: 18px"
            @submit.prevent="createAdjustment(record.id)"
        >
            <input
                v-model.number="adjustmentAmounts[record.id]"
                type="number"
                min="0"
                placeholder="Importe ajuste"
                class="cm-input"
                style="max-width: 160px"
                :aria-label="`Importe de ajuste del registro ${record.id}`"
            />
            <input
                v-model="adjustmentReasons[record.id]"
                type="text"
                placeholder="Motivo del ajuste"
                class="cm-input"
                style="max-width: 240px"
                :aria-label="`Motivo de ajuste del registro ${record.id}`"
            />
            <button type="submit" class="cm-btn cm-btn-outline">
                Registrar ajuste
            </button>
        </form>
    </article>

    <p v-if="props.records.length === 0" class="cm-card cm-empty">
        No hay registros de facturación.
    </p>
</template>
