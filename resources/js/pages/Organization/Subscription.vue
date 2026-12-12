<script setup lang="ts">
import PortalLayout from '../../layouts/PortalLayout.vue';
import { Link } from '@inertiajs/vue3';

interface Subscription {
    id: number;
    status: string;
    trial_started_at: string | null;
    trial_ends_at: string | null;
    commercial_acceptance_at: string | null;
    accepted_price_per_member: number | null;
    billing_starts_on: string | null;
    cutoff_day: number;
}

interface BillingRecord {
    id: number;
    billable_members: number;
    price_per_member: number;
    amount: number;
    is_internal: boolean;
    payments?: { id: number; amount: number; paid_on: string; method: string }[];
}

defineProps<{
    organization: { trade_name: string };
    subscription: Subscription;
    status: string;
    enabled: boolean;
    price: number;
    period: { starts_on: string; ends_on: string; status: string } | null;
    records: BillingRecord[];
    paymentStatuses: Record<number, string>;
}>();

const statusLabels: Record<string, string> = {
    pending: 'Pendiente',
    trialing: 'En prueba',
    active: 'Activa',
    expired: 'Vencida',
    suspended: 'Suspendida',
    cancelled: 'Cancelada',
};

const paymentLabels: Record<string, string> = {
    pending: 'Pendiente',
    partial: 'Parcial',
    paid: 'Pagado',
};

function formatGs(amount: number): string {
    return `Gs. ${amount.toLocaleString('es-PY')}`;
}

function paid(record: BillingRecord): number {
    return (record.payments || []).reduce((total, payment) => total + payment.amount, 0);
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-4xl space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 class="text-2xl font-bold text-green-800">Mi suscripción</h1>
                    <p class="text-sm text-gray-600">{{ organization.trade_name }}</p>
                </div>
                <Link href="/organization" class="text-sm text-green-800 hover:underline">Volver al panel</Link>
            </div>

            <section class="grid gap-4 rounded-lg bg-white p-6 shadow sm:grid-cols-2 lg:grid-cols-4">
                <div>
                    <p class="text-sm text-gray-500">Estado</p>
                    <p class="mt-1 font-semibold" :class="enabled ? 'text-green-700' : 'text-red-600'">{{ statusLabels[status] || status }}</p>
                </div>
                <div>
                    <p class="text-sm text-gray-500">Tarifa por miembro</p>
                    <p class="mt-1 font-semibold">{{ formatGs(price) }}</p>
                </div>
                <div>
                    <p class="text-sm text-gray-500">Día de corte</p>
                    <p class="mt-1 font-semibold">{{ subscription.cutoff_day }}</p>
                </div>
                <div>
                    <p class="text-sm text-gray-500">Prueba hasta</p>
                    <p class="mt-1 font-semibold">
                        {{ subscription.trial_ends_at ? new Date(subscription.trial_ends_at).toLocaleDateString('es-PY') : '—' }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-gray-500">Primer período pago</p>
                    <p class="mt-1 font-semibold">
                        {{ subscription.billing_starts_on ? new Date(subscription.billing_starts_on).toLocaleDateString('es-PY') : '—' }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-gray-500">Tarifa acordada</p>
                    <p class="mt-1 font-semibold">
                        {{ subscription.accepted_price_per_member ? formatGs(subscription.accepted_price_per_member) : formatGs(price) }}
                    </p>
                </div>
            </section>

            <section class="rounded-lg bg-white p-6 shadow">
                <h2 class="text-lg font-semibold text-gray-900">Historial de facturación</h2>
                <p class="mt-1 text-sm text-gray-500">Registros internos, no son facturas tributarias.</p>

                <table class="mt-4 min-w-full divide-y divide-gray-200 text-sm">
                    <thead class="bg-gray-50 text-left text-gray-600">
                        <tr>
                            <th class="px-3 py-2">Registro</th>
                            <th class="px-3 py-2">Miembros</th>
                            <th class="px-3 py-2">Tarifa</th>
                            <th class="px-3 py-2">Importe</th>
                            <th class="px-3 py-2">Estado</th>
                            <th class="px-3 py-2">Pagos</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        <tr v-for="record in records" :key="record.id">
                            <td class="px-3 py-2">#{{ record.id }}</td>
                            <td class="px-3 py-2">{{ record.billable_members }}</td>
                            <td class="px-3 py-2">{{ formatGs(record.price_per_member) }}</td>
                            <td class="px-3 py-2">{{ formatGs(record.amount) }}</td>
                            <td class="px-3 py-2">
                                <span :class="paymentStatuses[record.id] === 'paid' ? 'text-green-700' : 'text-amber-600'">
                                    {{ paymentLabels[paymentStatuses[record.id]] || 'Pendiente' }}
                                </span>
                            </td>
                            <td class="px-3 py-2">
                                <span :class="paid(record) >= record.amount ? 'text-green-700' : 'text-amber-600'">
                                    {{ formatGs(paid(record)) }}
                                </span>
                            </td>
                        </tr>
                        <tr v-if="records.length === 0">
                            <td colspan="6" class="px-3 py-6 text-center text-gray-500">Todavía no hay registros.</td>
                        </tr>
                    </tbody>
                </table>
            </section>
        </div>
    </main>
</template>
