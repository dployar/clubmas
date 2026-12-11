<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { reactive } from 'vue';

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

function registerPayment(recordID: number) {
    router.post(`/admin/facturacion/${recordID}/pagos`, {
        amount: amounts[recordID] || 0,
        paid_on: paidOn[recordID] || '',
        method: methods[recordID] || 'transfer',
        receipt_path: receipts[recordID] || '',
    });
}

function formatGs(amount: number): string {
    return `Gs. ${amount.toLocaleString('es-PY')}`;
}
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-6xl space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <h1 class="text-2xl font-bold text-green-800">Facturación interna</h1>
                <a href="/admin/suscripciones" class="text-sm text-green-800 hover:underline">Suscripciones</a>
            </div>
            <p class="rounded bg-amber-50 px-4 py-3 text-sm text-amber-800">
                Estos registros son internos de Club Más y no constituyen facturas tributarias válidas.
            </p>

            <div v-for="record in props.records" :key="record.id" class="rounded-lg bg-white p-5 shadow">
                <div class="flex flex-wrap items-start justify-between gap-3">
                    <div>
                        <p class="font-semibold text-gray-900">{{ record.billing_period?.subscription?.organization?.trade_name || 'Institución' }}</p>
                        <p class="text-sm text-gray-500">
                            Período {{ record.billing_period?.starts_on?.slice(0, 10) }} al {{ record.billing_period?.ends_on?.slice(0, 10) }}
                        </p>
                    </div>
                    <div class="text-right text-sm">
                        <p class="font-medium">{{ formatGs(record.amount) }}</p>
                        <p :class="paid(record) >= record.amount ? 'text-green-700' : 'text-amber-600'">
                            {{ paid(record) >= record.amount ? 'Pagado' : 'Pendiente' }} · {{ formatGs(paid(record)) }}
                        </p>
                    </div>
                </div>

                <dl class="mt-3 grid gap-2 text-sm sm:grid-cols-3">
                    <div><dt class="text-gray-500">Miembros facturables</dt><dd>{{ record.billable_members }}</dd></div>
                    <div><dt class="text-gray-500">Tarifa aplicada</dt><dd>{{ formatGs(record.price_per_member) }}</dd></div>
                    <div><dt class="text-gray-500">Tipo</dt><dd>{{ record.is_internal ? 'Registro interno' : 'Externo' }}</dd></div>
                </dl>

                <div v-if="record.payments.length" class="mt-3 border-t pt-3 text-sm">
                    <p class="font-medium text-gray-700">Pagos</p>
                    <ul class="mt-1 space-y-1 text-gray-600">
                        <li v-for="payment in record.payments" :key="payment.id">
                            {{ payment.paid_on.slice(0, 10) }} · {{ formatGs(payment.amount) }} · {{ payment.method }}
                            <span v-if="payment.receipt_path"> · {{ payment.receipt_path }}</span>
                        </li>
                    </ul>
                </div>

                <form class="mt-3 flex flex-wrap gap-2 border-t pt-3" @submit.prevent="registerPayment(record.id)">
                    <input v-model.number="amounts[record.id]" type="number" min="1" placeholder="Importe" class="w-28 rounded border-gray-300 text-sm" />
                    <input v-model="paidOn[record.id]" type="date" class="rounded border-gray-300 text-sm" />
                    <select v-model="methods[record.id]" class="rounded border-gray-300 text-sm">
                        <option value="transfer">Transferencia</option>
                        <option value="cash">Efectivo</option>
                        <option value="other">Otro</option>
                    </select>
                    <input v-model="receipts[record.id]" type="text" placeholder="Comprobante" class="w-40 rounded border-gray-300 text-sm" />
                    <button type="submit" class="rounded bg-green-800 px-4 py-1 text-white">Registrar pago</button>
                </form>
            </div>

            <p v-if="props.records.length === 0" class="rounded-lg bg-white p-8 text-center text-gray-500 shadow">No hay registros de facturación.</p>
        </div>
    </main>
</template>
