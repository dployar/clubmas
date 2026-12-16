<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { Link, router } from '@inertiajs/vue3'
import { ref } from 'vue'
import { formatAsuncionDate, formatGuaranies } from '../../../lib/format'
import type { RedemptionResult } from '../../../types/redemption'

const props = defineProps<{
    result: RedemptionResult
    redeemed: boolean
    coupon_id?: string
}>()

const reasonLabels: Record<string, string> = {
    not_found: 'El cupón no existe o el código no corresponde a ningún cupón.',
    used: 'Este cupón ya fue utilizado.',
    expired: 'El cupón venció.',
    cancelled: 'El cupón fue cancelado.',
    wrong_merchant: 'El cupón pertenece a otro comercio.',
    wrong_branch: 'La sucursal no está habilitada para este beneficio.',
    membership_inactive: 'La membresía del empleado no está activa.',
    membership_suspended: 'La membresía del empleado está suspendida.',
    subscription_inactive: 'La empresa no tiene beneficios activos.',
    benefit_unavailable: 'El beneficio no está disponible.',
    merchant_inactive: 'El comercio está inactivo.',
    no_stock: 'El beneficio no tiene cupos disponibles.',
    member_limit: 'El empleado alcanzó el límite de usos de este beneficio.',
    daily_limit: 'El empleado alcanzó el límite diario de este beneficio.',
}

const branchID = ref<string>(
    props.result.branch ? String(props.result.branch.id) : '',
)

const branches = props.result.branches ?? []

function confirm() {
    if (!branchID.value) {
        return
    }

    router.post('/merchant/coupons/redeem', {
        code: props.coupon_id ? '' : (props.result.code ?? ''),
        coupon_id: props.coupon_id,
        branch_id: branchID.value,
    })
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <div class="flex flex-col gap-6 pb-24 lg:pb-0">
        <Link
            href="/merchant/coupons"
            class="text-sm font-semibold text-warning"
            >← Validar otro cupón</Link
        >

        <section
            v-if="redeemed"
            class="cm-card cm-card-body border-l-4 border-primary"
        >
            <h1 class="cm-title-sm">Canje confirmado</h1>
            <p class="mt-1 text-sm text-muted-foreground">
                El cupón quedó utilizado de forma permanente.
            </p>
        </section>

        <section
            v-else-if="result.valid"
            class="cm-card cm-card-body border-l-4 border-primary"
        >
            <h1 class="cm-title-sm">Cupón válido</h1>
            <p class="mt-1 text-sm text-muted-foreground">
                Revisá los datos del empleado y confirmá la entrega.
            </p>
        </section>

        <section v-else class="cm-card cm-card-body border-l-4 border-danger">
            <h1 class="cm-title-sm text-danger">Cupón no válido</h1>
            <p class="mt-1 text-sm text-muted-foreground">
                {{
                    reasonLabels[result.reason || ''] ||
                    'No se pudo validar el cupón.'
                }}
            </p>
        </section>

        <section
            v-if="result.valid && result.employee && !redeemed"
            class="cm-card cm-card-body flex flex-col gap-4"
        >
            <h2 class="cm-title-sm">Empleado</h2>
            <dl class="grid gap-4 text-sm sm:grid-cols-2">
                <div>
                    <dt class="cm-muted">Nombre</dt>
                    <dd class="font-semibold">
                        {{ result.employee.name || 'Sin datos' }}
                    </dd>
                </div>
                <div>
                    <dt class="cm-muted">WhatsApp</dt>
                    <dd class="font-semibold">
                        <a
                            v-if="result.employee.phone"
                            :href="`https://wa.me/${result.employee.phone.replace(/[^0-9]/g, '')}`"
                            target="_blank"
                            rel="noopener"
                            class="text-primary underline"
                        >
                            {{ result.employee.phone }}
                        </a>
                        <span v-else class="text-muted-foreground"
                            >No informado</span
                        >
                    </dd>
                </div>
                <div>
                    <dt class="cm-muted">Empresa</dt>
                    <dd class="font-semibold">
                        {{ result.employee.organization }}
                    </dd>
                </div>
                <div>
                    <dt class="cm-muted">Membresía</dt>
                    <dd class="font-semibold">
                        {{
                            result.employee.membership_active
                                ? 'Activa'
                                : 'Inactiva'
                        }}
                    </dd>
                </div>
            </dl>
        </section>

        <section
            v-if="result.benefit && (result.valid || redeemed)"
            class="cm-card cm-card-body flex flex-col gap-4"
        >
            <div>
                <h2 class="cm-title-sm">{{ result.benefit.title }}</h2>
                <p class="text-sm text-muted-foreground">
                    {{ result.merchant?.name }}
                </p>
            </div>

            <dl class="grid gap-4 text-sm sm:grid-cols-2">
                <div
                    v-if="result.prices && result.prices.regular_price != null"
                >
                    <dt class="cm-muted">Precio habitual</dt>
                    <dd class="font-semibold">
                        {{ formatGuaranies(result.prices.regular_price ?? 0) }}
                    </dd>
                </div>
                <div v-if="result.prices && result.prices.final_price != null">
                    <dt class="cm-muted">Precio final a pagar</dt>
                    <dd class="text-lg font-bold text-primary">
                        {{ formatGuaranies(result.prices.final_price ?? 0) }}
                    </dd>
                </div>
                <div v-if="result.prices">
                    <dt class="cm-muted">Ahorro</dt>
                    <dd class="font-semibold">
                        {{ formatGuaranies(result.prices.savings) }}
                    </dd>
                </div>
                <div v-if="result.expires_at">
                    <dt class="cm-muted">Vence</dt>
                    <dd class="font-semibold">
                        {{ formatAsuncionDate(result.expires_at) }}
                    </dd>
                </div>
            </dl>

            <p
                v-if="result.conditions"
                class="whitespace-pre-line text-sm text-muted-foreground"
            >
                {{ result.conditions }}
            </p>

            <div v-if="result.valid && !redeemed">
                <label v-if="!result.branch" for="branch" class="cm-label"
                    >Sucursal</label
                >
                <select
                    v-if="!result.branch"
                    id="branch"
                    v-model="branchID"
                    class="cm-input"
                >
                    <option value="" disabled>Seleccioná una sucursal</option>
                    <option
                        v-for="branch in branches"
                        :key="branch.id"
                        :value="String(branch.id)"
                    >
                        {{ branch.name }} · {{ branch.city }}
                    </option>
                </select>
                <p v-else class="text-sm text-muted-foreground">
                    Sucursal:
                    <strong
                        >{{ result.branch.name }} ·
                        {{ result.branch.city }}</strong
                    >
                </p>

                <button
                    type="button"
                    :disabled="!branchID"
                    class="cm-btn mt-4 w-full justify-center px-6 py-3 disabled:opacity-50"
                    @click="confirm"
                >
                    Confirmar canje
                </button>
            </div>
        </section>
    </div>
</template>
