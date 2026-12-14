<script setup lang="ts">
import PortalLayout from '../../layouts/PortalLayout.vue';
import { Link } from '@inertiajs/vue3';

interface Subscription {
    id: number;
    status: string;
    billing_interval: string;
    trial_started_at: string | null;
    trial_ends_at: string | null;
    commercial_acceptance_at: string | null;
    protected_until: string | null;
    annual_prepaid_at: string | null;
    accepted_price_per_member: number | null;
    billing_starts_on: string | null;
    cutoff_day: number;
}

interface Terms {
    plan_id: number;
    minimum_fee: number;
    included_members: number;
    price_per_member: number;
    annual_discount_percent: number;
    protection_months: number;
    currency: string;
}

interface LineItem {
    benefit_program_id: number | null;
    kind: string;
    billable_members: number;
    price_per_member: number;
    subtotal: number;
}

interface BillingRecord {
    id: number;
    billable_members: number;
    price_per_member: number;
    amount: number;
    is_internal: boolean;
    line_items?: LineItem[] | null;
    payments?: { id: number; amount: number; paid_on: string; method: string }[];
}

interface Period {
    id: number;
    starts_on: string;
    ends_on: string;
    status: string;
}

interface Paginator {
    data: Period[];
    current_page: number;
    last_page: number;
    prev_page_url: string | null;
    next_page_url: string | null;
    total: number;
}

defineProps<{
    organization: { trade_name: string };
    subscription: Subscription;
    status: string;
    enabled: boolean;
    price: number;
    terms: Terms;
    protectedUntil: string | null;
    period: { starts_on: string; ends_on: string; status: string } | null;
    periods: Paginator;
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

function intervalLabel(interval: string): string {
    return interval === 'annual' ? 'Anual' : 'Mensual';
}

function kindLabel(kind: string): string {
    const labels: Record<string, string> = {
        minimum: 'Mínimo mensual',
        members: 'Colaboradores adicionales',
        employees: 'Empleados',
        customers: 'Clientes',
        partners: 'Socios',
    };
    return labels[kind] || kind;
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
                    <p class="text-sm text-gray-500">Facturación</p>
                    <p class="mt-1 font-semibold">
                        {{ intervalLabel(subscription.billing_interval) }}
                        <span v-if="subscription.billing_interval === 'annual'">· {{ terms.annual_discount_percent }}% descuento</span>
                    </p>
                    <p class="text-xs text-gray-500">
                        {{ subscription.annual_prepaid_at ? 'Pago anual registrado' : 'Descuento anual al registrarse el pago completo' }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-gray-500">Mínimo mensual</p>
                    <p class="mt-1 font-semibold">{{ formatGs(terms.minimum_fee) }}</p>
                    <p class="text-xs text-gray-500">{{ terms.included_members }} colaboradores incluidos</p>
                </div>
                <div>
                    <p class="text-sm text-gray-500">Tarifa por adicional</p>
                    <p class="mt-1 font-semibold">{{ formatGs(terms.price_per_member) }}</p>
                </div>
                <div>
                    <p class="text-sm text-gray-500">Protección de condiciones</p>
                    <p class="mt-1 font-semibold">
                        {{ (protectedUntil || subscription.protected_until) ? new Date(protectedUntil || subscription.protected_until || '').toLocaleDateString('es-PY') : '—' }}
                    </p>
                </div>
                <div>
                    <p class="text-sm text-gray-500">Aceptación comercial</p>
                    <p class="mt-1 font-semibold">
                        {{ subscription.commercial_acceptance_at ? new Date(subscription.commercial_acceptance_at).toLocaleDateString('es-PY') : 'Pendiente' }}
                    </p>
                    <p class="text-xs text-gray-500">
                        {{ subscription.commercial_acceptance_at ? 'Condiciones aceptadas y registradas por Club Más' : 'Club Más registra la aceptación de las condiciones' }}
                    </p>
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
                            <th class="px-3 py-2">Detalle</th>
                            <th class="px-3 py-2">Miembros</th>
                            <th class="px-3 py-2">Importe</th>
                            <th class="px-3 py-2">Estado</th>
                            <th class="px-3 py-2">Pagos</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        <tr v-for="record in records" :key="record.id">
                            <td class="px-3 py-2">#{{ record.id }}</td>
                            <td class="px-3 py-2">
                                <ul class="space-y-1 text-xs text-gray-600">
                                    <li v-for="(line, index) in record.line_items || []" :key="index">
                                        {{ kindLabel(line.kind) }}: {{ line.billable_members }} × {{ formatGs(line.price_per_member) }} = {{ formatGs(line.subtotal) }}
                                    </li>
                                </ul>
                            </td>
                            <td class="px-3 py-2">{{ record.billable_members }}</td>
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

            <section class="rounded-lg bg-white p-6 shadow">
                <h2 class="text-lg font-semibold text-gray-900">Períodos</h2>
                <p class="mt-1 text-sm text-gray-500">Rango y estado de cada período de facturación.</p>

                <table class="mt-4 min-w-full divide-y divide-gray-200 text-sm">
                    <thead class="bg-gray-50 text-left text-gray-600">
                        <tr>
                            <th class="px-3 py-2">Desde</th>
                            <th class="px-3 py-2">Hasta</th>
                            <th class="px-3 py-2">Estado</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        <tr v-for="item in periods.data" :key="item.id">
                            <td class="px-3 py-2">{{ new Date(item.starts_on).toLocaleDateString('es-PY') }}</td>
                            <td class="px-3 py-2">{{ new Date(item.ends_on).toLocaleDateString('es-PY') }}</td>
                            <td class="px-3 py-2">{{ item.status }}</td>
                        </tr>
                        <tr v-if="periods.data.length === 0">
                            <td colspan="3" class="px-3 py-6 text-center text-gray-500">Sin períodos registrados.</td>
                        </tr>
                    </tbody>
                </table>

                <div class="mt-4 flex flex-wrap items-center gap-3 text-sm">
                    <a v-if="periods.prev_page_url" :href="periods.prev_page_url" class="text-green-800 hover:underline">Anterior</a>
                    <span class="text-gray-500">Página {{ periods.current_page }} de {{ periods.last_page }}</span>
                    <a v-if="periods.next_page_url" :href="periods.next_page_url" class="text-green-800 hover:underline">Siguiente</a>
                </div>
            </section>
        </div>
    </main>
</template>
