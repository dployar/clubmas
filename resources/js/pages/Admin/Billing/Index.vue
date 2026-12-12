<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { reactive } from 'vue';
import PortalLayout from '../../../layouts/PortalLayout.vue';

interface Payment {
    id: number;
    amount: number;
    paid_on: string;
    method: string;
    receipt_path: string | null;
}

interface BillingRecord {
    id: number;
    billable_members: number;
    price_per_member: number;
    amount: number;
    is_internal: boolean;
    billing_period: {
        starts_on: string;
        ends_on: string;
        subscription?: {
            organization?: { trade_name: string } | null;
        } | null;
    } | null;
    payments: Payment[];
}

const props = defineProps<{ records: BillingRecord[] }>();

const amounts = reactive<Record<number, number>>({});
const paidOn = reactive<Record<number, string>>({});
const methods = reactive<Record<number, string>>({});
const receipts = reactive<Record<number, string>>({});

function paid(record: BillingRecord): number {
    return record.payments.reduce((total, payment) => total + payment.amount, 0);
}

function registerPayment(recordID: number): void {
    router.post(`/admin/billing/${recordID}/payments`, {
        amount: amounts[recordID] || 0,
        paid_on: paidOn[recordID] || '',
        method: methods[recordID] || 'transfer',
        receipt_path: receipts[recordID] || '',
    });
}

function formatGs(amount: number): string {
    return `Gs. ${amount.toLocaleString('es-PY')}`;
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <header class="cm-page-header">
        <div>
            <h1 class="cm-title">Facturación interna</h1>
            <p class="cm-subtitle">Seguimiento de cobros por institución</p>
        </div>
        <a href="/admin/subscriptions" class="cm-btn cm-btn-outline">Suscripciones</a>
    </header>

    <p class="cm-alert-warning">
        Estos registros son internos de Club Más y no constituyen facturas tributarias válidas.
    </p>

    <article v-for="record in props.records" :key="record.id" class="cm-card" style="padding: 26px 28px; display: flex; flex-direction: column; gap: 22px">
        <div class="cm-page-header" style="align-items: flex-start">
            <div>
                <h2 class="cm-title-sm">{{ record.billing_period?.subscription?.organization?.trade_name || 'Institución' }}</h2>
                <div class="cm-muted">Período {{ record.billing_period?.starts_on?.slice(0, 10) }} al {{ record.billing_period?.ends_on?.slice(0, 10) }}</div>
            </div>
            <div style="text-align: right">
                <h2 class="cm-title-sm">{{ formatGs(record.amount) }}</h2>
                <div style="margin-top: 6px">
                    <span :class="['cm-badge', paid(record) >= record.amount ? 'cm-badge-success' : 'cm-badge-warning']">
                        {{ paid(record) >= record.amount ? 'Pagado' : 'Pendiente' }} · {{ formatGs(paid(record)) }}
                    </span>
                </div>
            </div>
        </div>

        <dl class="cm-grid" style="grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); border-top: 1px solid #EAECF0; padding-top: 18px">
            <div><dt class="cm-muted">Miembros facturables</dt><dd><strong>{{ record.billable_members }}</strong></dd></div>
            <div><dt class="cm-muted">Tarifa aplicada</dt><dd><strong>{{ formatGs(record.price_per_member) }}</strong></dd></div>
            <div><dt class="cm-muted">Tipo</dt><dd><strong>{{ record.is_internal ? 'Registro interno' : 'Externo' }}</strong></dd></div>
        </dl>

        <div v-if="record.payments.length" style="border-top: 1px solid #EAECF0; padding-top: 18px">
            <strong>Pagos</strong>
            <ul style="margin-top: 8px; font-size: 15px; color: #344054">
                <li v-for="payment in record.payments" :key="payment.id">
                    {{ payment.paid_on.slice(0, 10) }} · {{ formatGs(payment.amount) }} · {{ payment.method }}
                    <span v-if="payment.receipt_path"> · {{ payment.receipt_path }}</span>
                </li>
            </ul>
        </div>

        <form class="cm-toolbar" style="border-top: 1px solid #EAECF0; padding-top: 18px" @submit.prevent="registerPayment(record.id)">
            <input v-model.number="amounts[record.id]" type="number" min="1" placeholder="Importe" class="cm-input" style="max-width: 160px" aria-label="Importe" />
            <input v-model="paidOn[record.id]" type="date" class="cm-input" style="max-width: 170px" aria-label="Fecha de pago" />
            <select v-model="methods[record.id]" class="cm-input" style="max-width: 170px" aria-label="Método">
                <option value="transfer">Transferencia</option>
                <option value="cash">Efectivo</option>
                <option value="other">Otro</option>
            </select>
            <input v-model="receipts[record.id]" type="text" placeholder="Comprobante" class="cm-input" style="max-width: 200px" aria-label="Comprobante" />
            <button type="submit" class="cm-btn cm-btn-success">Registrar pago</button>
        </form>
    </article>

    <p v-if="props.records.length === 0" class="cm-card cm-empty">No hay registros de facturación.</p>
</template>
