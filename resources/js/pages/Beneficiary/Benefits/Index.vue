<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import BeneficiaryLayout from '../../../layouts/Beneficiary.vue'
import MerchantAvatar from '../../../components/MerchantAvatar.vue'
import Pagination from '../../../components/Pagination.vue'
import type {
    Benefit,
    CatalogFilters,
    Category,
    Merchant,
} from '../../../types/catalog'

defineProps<{
    benefits: Benefit[]
    categories: Category[]
    merchants: Merchant[]
    cities: string[]
    filters: CatalogFilters
    next_cursor?: string | null
    previous_cursor?: string | null
    per_page?: number
    merchant_avatars?: Record<
        string,
        import('../../../types/avatar').AvatarProps
    >
}>()

const typeLabels: Record<string, string> = {
    percentage: 'Descuento',
    fixed_amount: 'Monto fijo',
    preferred_price: 'Precio preferencial',
    promotion: 'Promoción',
    free: 'Gratis',
    courtesy: 'Cortesía',
}
</script>

<template>
    <BeneficiaryLayout>
        <div class="flex flex-col gap-7 pb-24 lg:pb-0">
            <h1 class="text-[32px] font-bold leading-tight">Beneficios</h1>

            <form
                method="get"
                action="/app/benefits"
                class="flex flex-col gap-3.5 rounded-2xl bg-surface px-[22px] py-5 shadow-soft"
            >
                <div class="grid gap-3.5 sm:grid-cols-3">
                    <input
                        name="q"
                        :value="filters.q"
                        type="search"
                        placeholder="Buscar por nombre"
                        class="cm-input sm:col-span-2"
                    />
                    <select
                        name="category"
                        :value="filters.category"
                        class="cm-input"
                    >
                        <option value="">Categoría</option>
                        <option
                            v-for="category in categories"
                            :key="category.id"
                            :value="category.id"
                        >
                            {{ category.name }}
                        </option>
                    </select>
                </div>
                <div class="grid gap-3.5 sm:grid-cols-2 lg:grid-cols-4">
                    <select
                        name="merchant"
                        :value="filters.merchant"
                        class="cm-input"
                    >
                        <option value="">Todos los comercios</option>
                        <option
                            v-for="merchant in merchants"
                            :key="merchant.id"
                            :value="merchant.id"
                        >
                            {{ merchant.name }}
                        </option>
                    </select>
                    <select name="city" :value="filters.city" class="cm-input">
                        <option value="">Todas las ciudades</option>
                        <option
                            v-for="city in cities"
                            :key="city"
                            :value="city"
                        >
                            {{ city }}
                        </option>
                    </select>
                    <select name="type" :value="filters.type" class="cm-input">
                        <option value="">Todos los tipos</option>
                        <option
                            v-for="(label, value) in typeLabels"
                            :key="value"
                            :value="value"
                        >
                            {{ label }}
                        </option>
                    </select>
                    <select
                        name="availability"
                        :value="filters.availability"
                        class="cm-input"
                    >
                        <option value="">Disponibles</option>
                        <option value="con_stock">Con stock</option>
                    </select>
                </div>
                <div>
                    <button type="submit" class="cm-btn px-7 py-3">
                        Aplicar filtros
                    </button>
                </div>
            </form>

            <Pagination
                :next-cursor="next_cursor"
                :previous-cursor="previous_cursor"
                :per-page="per_page"
                base-url="/app/benefits"
            />

            <div
                v-if="benefits.length"
                class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
            >
                <Link
                    v-for="benefit in benefits"
                    :key="benefit.id"
                    :href="`/app/benefits/${benefit.id}`"
                    class="flex flex-col gap-2 rounded-2xl bg-surface px-[22px] py-5 shadow-soft transition hover:shadow-md"
                >
                    <div class="flex items-start justify-between gap-2">
                        <span
                            class="text-xs font-bold uppercase tracking-[0.06em] text-benefits"
                        >
                            {{ benefit.category?.name || 'Beneficio' }}
                        </span>
                        <span
                            aria-hidden="true"
                            class="text-lg text-muted-foreground"
                            >♡</span
                        >
                    </div>
                    <h2 class="text-[19px] font-bold leading-snug">
                        {{ benefit.title }}
                    </h2>
                    <p class="line-clamp-2 text-sm text-muted-foreground">
                        {{ benefit.description }}
                    </p>
                    <div class="mt-1 flex items-center gap-2">
                        <MerchantAvatar
                            :merchant="benefit.merchant"
                            :avatar="
                                benefit.merchant
                                    ? merchant_avatars?.[
                                          String(benefit.merchant.id)
                                      ]
                                    : null
                            "
                            size="sm"
                        />
                        <p class="font-semibold">
                            {{ benefit.merchant?.name }}
                        </p>
                    </div>
                    <p class="text-[13px] text-muted-foreground">
                        {{ typeLabels[benefit.type] || benefit.type }}
                    </p>
                    <div class="mt-2">
                        <span class="cm-btn cm-btn-outline cm-btn-sm"
                            >Ver beneficio</span
                        >
                    </div>
                </Link>
            </div>
            <div
                v-else
                class="flex flex-col items-center gap-2 rounded-2xl bg-surface px-6 py-8 text-center shadow-soft"
            >
                <span
                    class="h-9 w-9 rounded-full border-2 border-border-interactive"
                ></span>
                <b class="text-base">No encontramos beneficios</b>
                <span class="text-sm text-muted-foreground"
                    >Probá con otros filtros o una búsqueda distinta.</span
                >
            </div>
        </div>
    </BeneficiaryLayout>
</template>
