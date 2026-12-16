<script setup lang="ts">
import PortalLayout from '../../layouts/PortalLayout.vue'
import { Link } from '@inertiajs/vue3'
import LogoutButton from '../../components/LogoutButton.vue'
import Avatar from '../../components/Avatar.vue'
import AvatarField from '../../components/AvatarField.vue'
import type { AvatarProps } from '../../types/avatar'

interface Organization {
    id: number
    trade_name: string
    status: string
    enrollment_token: string
}

defineProps<{
    organization: Organization
    members: number
    activeMembers: number
    pendingRequests: number
    pendingInvitations: number
    usedCoupons: number
    savings: number
    subscription: { id: number; status: string }
    subscriptionStatus: string
    nextBillingDate: string
    avatar: AvatarProps | null
}>()

const statusLabel: Record<string, string> = {
    pending: 'Pendiente',
    active: 'Activa',
    suspended: 'Suspendida',
    cancelled: 'Cancelada',
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-5xl mx-auto space-y-6">
            <AvatarField
                :avatar="avatar"
                upload-url="/organization/avatar"
                label="Imagen de la organización"
            />
            <header class="flex flex-wrap items-center justify-between gap-3">
                <div class="flex items-center gap-3">
                    <Avatar :avatar="avatar" size="md" decorative />
                    <div>
                        <h1 class="text-2xl font-bold text-primary">
                            {{ organization.trade_name }}
                        </h1>
                        <p class="text-sm text-muted-foreground">
                            Panel de la institución ·
                            {{
                                statusLabel[organization.status] ||
                                organization.status
                            }}
                        </p>
                    </div>
                </div>
                <nav class="flex flex-wrap gap-2 text-sm">
                    <Link
                        href="/organization/members"
                        class="rounded bg-surface px-3 py-2 shadow hover:bg-connect-surface hover:text-connect"
                        >Beneficiarios</Link
                    >
                    <Link
                        href="/organization/invitations"
                        class="rounded bg-surface px-3 py-2 shadow hover:bg-identity-surface hover:text-identity"
                        >Invitaciones</Link
                    >
                    <Link
                        href="/organization/enrollment-requests"
                        class="rounded bg-surface px-3 py-2 shadow hover:bg-primary/10"
                        >Solicitudes</Link
                    >
                    <Link
                        href="/organization/subscription"
                        class="rounded bg-surface px-3 py-2 shadow hover:bg-benefits-surface hover:text-benefits"
                        >Suscripción</Link
                    >
                    <LogoutButton />
                </nav>
            </header>

            <section class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">Membresías</p>
                    <p class="mt-2 text-3xl font-bold text-foreground">
                        {{ members }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">Activas</p>
                    <p class="mt-2 text-3xl font-bold text-primary">
                        {{ activeMembers }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Solicitudes pendientes
                    </p>
                    <p class="mt-2 text-3xl font-bold text-warning">
                        {{ pendingRequests }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Invitaciones emitidas
                    </p>
                    <p class="mt-2 text-3xl font-bold text-foreground">
                        {{ pendingInvitations }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Cupones utilizados
                    </p>
                    <p class="mt-2 text-3xl font-bold text-foreground">
                        {{ usedCoupons }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Ahorro total verificable
                    </p>
                    <p class="mt-2 text-3xl font-bold text-primary">
                        Gs. {{ savings.toLocaleString('es-PY') }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Estado de suscripción
                    </p>
                    <p class="mt-2 text-xl font-bold text-foreground">
                        {{ subscriptionStatus }}
                    </p>
                </article>
                <article class="rounded-lg bg-surface p-5 shadow">
                    <p class="text-sm text-muted-foreground">
                        Próxima facturación
                    </p>
                    <p class="mt-2 text-xl font-bold text-foreground">
                        {{
                            new Date(nextBillingDate).toLocaleDateString(
                                'es-PY',
                            )
                        }}
                    </p>
                </article>
            </section>

            <section class="rounded-lg bg-surface p-6 shadow">
                <h2 class="text-lg font-semibold text-foreground">
                    Enlace de afiliación
                </h2>
                <p class="mt-1 text-sm text-muted-foreground">
                    Compartí este enlace con las personas que quieran sumarse.
                    La solicitud queda pendiente de tu aprobación.
                </p>
                <code
                    class="mt-3 block overflow-x-auto rounded bg-surface-elevated px-3 py-2 text-sm text-foreground"
                >
                    /enroll/{{ organization.enrollment_token }}
                </code>
            </section>
        </div>
    </main>
</template>
