<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { Link, router, useForm } from '@inertiajs/vue3'
import CouponScanner from '../../../components/CouponScanner.vue'
import type { Merchant, MerchantBranch } from '../../../types/catalog'

const props = defineProps<{
    merchant: Merchant
    branches: MerchantBranch[]
}>()

const form = useForm({
    code: '',
    branch_id: props.branches.length === 1 ? String(props.branches[0].id) : '',
})

function detected(raw: string) {
    // El QR contiene una URL con el cupón; si es una ruta interna, la abrimos.
    if (raw.startsWith('/') || raw.startsWith('http')) {
        const path = raw.startsWith('http') ? new URL(raw).pathname : raw
        router.get(path)
        return
    }

    form.code = raw
}

function submit() {
    form.post('/merchant/coupons/validate')
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <div class="flex flex-col gap-6 pb-24 lg:pb-0">
        <header class="cm-page-header">
            <div>
                <h1 class="cm-title">Validar cupón</h1>
                <p class="cm-subtitle">{{ merchant.name }}</p>
            </div>
            <Link href="/merchant" class="cm-btn cm-btn-outline cm-btn-sm"
                >Inicio</Link
            >
        </header>

        <CouponScanner @detected="detected" />

        <form
            class="cm-card cm-card-body flex flex-col gap-4"
            @submit.prevent="submit"
        >
            <div>
                <label for="code" class="cm-label">Código del cupón</label>
                <input
                    id="code"
                    v-model="form.code"
                    type="text"
                    autocomplete="off"
                    placeholder="ABCD-EFGH-JKLM-NPQR"
                    class="cm-input font-mono uppercase"
                />
                <p v-if="form.errors.code" class="mt-1 text-sm text-danger">
                    {{ form.errors.code }}
                </p>
            </div>

            <div>
                <label for="branch" class="cm-label">Sucursal</label>
                <select id="branch" v-model="form.branch_id" class="cm-input">
                    <option value="" disabled>Seleccioná una sucursal</option>
                    <option
                        v-for="branch in branches"
                        :key="branch.id"
                        :value="String(branch.id)"
                    >
                        {{ branch.name }} · {{ branch.city }}
                    </option>
                </select>
                <p
                    v-if="form.errors.branch_id"
                    class="mt-1 text-sm text-danger"
                >
                    {{ form.errors.branch_id }}
                </p>
            </div>

            <button
                type="submit"
                :disabled="form.processing"
                class="cm-btn justify-center px-6 py-3"
            >
                Consultar cupón
            </button>
        </form>
    </div>
</template>
