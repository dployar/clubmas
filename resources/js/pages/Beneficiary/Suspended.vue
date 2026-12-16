<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import BeneficiaryLayout from '../../layouts/Beneficiary.vue'

defineOptions({ layout: BeneficiaryLayout })
</script>

<template>
    <main class="cm-card cm-card-body" style="max-width: 640px; margin: 0 auto">
        <h1 class="cm-title">Acceso suspendido</h1>
        <p class="cm-subtitle">
            La suscripción de tu institución no está habilitada en este momento,
            así que el catálogo de beneficios no está disponible.
        </p>

        <p class="cm-muted" style="margin-top: 16px">
            Tus cupones ya generados siguen disponibles hasta su vencimiento y
            podés administrar tu perfil.
        </p>

        <div class="cm-toolbar" style="margin-top: 24px">
            <Link href="/app/coupons" class="cm-btn">Mis cupones</Link>
            <Link href="/app/profile" class="cm-btn cm-btn-outline"
                >Mi perfil</Link
            >
        </div>
    </main>
</template>
