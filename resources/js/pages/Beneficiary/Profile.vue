<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3'
import type { ProfileProps } from '../../types/profile'
import BeneficiaryLayout from '../../layouts/Beneficiary.vue'
import AvatarField from '../../components/AvatarField.vue'

const props = defineProps<ProfileProps>()

const profile = useForm({
    name: props.user.name,
    email: props.user.email,
    phone: props.user.phone ?? '',
})

const password = useForm({
    current_password: '',
    password: '',
    password_confirmation: '',
})

function saveProfile() {
    profile.put('/app/profile', {
        preserveScroll: true,
    })
}

function savePassword() {
    password.put('/app/profile/password', {
        preserveScroll: true,
        onFinish: () => password.reset(),
    })
}

function closeSession(id: string) {
    router.post(`/app/sessions/${id}/logout`, {}, { preserveScroll: true })
}

function formatDate(value: string): string {
    return new Date(value).toLocaleString('es-PY', {
        timeZone: 'America/Asuncion',
    })
}

defineOptions({ layout: BeneficiaryLayout })
</script>

<template>
    <div class="flex flex-col gap-7 pb-24 lg:pb-0">
        <h1 class="text-[32px] font-bold leading-tight">Perfil</h1>

        <div class="grid items-start gap-5 lg:grid-cols-2">
            <div class="flex flex-col gap-5">
                <AvatarField
                    :avatar="props.avatar"
                    upload-url="/app/profile/avatar"
                    label="Foto de perfil"
                />

                <section class="cm-card cm-card-body flex flex-col gap-4">
                    <h2 class="cm-title-sm">Datos personales</h2>
                    <form
                        class="flex flex-col gap-4"
                        @submit.prevent="saveProfile"
                    >
                        <div>
                            <label for="name" class="cm-label">Nombre</label>
                            <input
                                id="name"
                                v-model="profile.name"
                                type="text"
                                autocomplete="name"
                                required
                                class="cm-input"
                            />
                            <p
                                v-if="profile.errors.name"
                                class="mt-1 text-sm text-danger"
                            >
                                {{ profile.errors.name }}
                            </p>
                        </div>
                        <div>
                            <label for="email" class="cm-label"
                                >Correo electrónico</label
                            >
                            <input
                                id="email"
                                v-model="profile.email"
                                type="email"
                                autocomplete="username"
                                required
                                class="cm-input"
                            />
                            <p
                                v-if="profile.errors.email"
                                class="mt-1 text-sm text-danger"
                            >
                                {{ profile.errors.email }}
                            </p>
                        </div>
                        <div>
                            <label for="phone" class="cm-label"
                                >WhatsApp (opcional)</label
                            >
                            <input
                                id="phone"
                                v-model="profile.phone"
                                type="tel"
                                autocomplete="tel"
                                placeholder="+595 981 000 000"
                                class="cm-input"
                            />
                            <p class="mt-1 text-xs text-muted-foreground">
                                Lo ve el comercio solo cuando valida tu cupón.
                            </p>
                            <p
                                v-if="profile.errors.phone"
                                class="mt-1 text-sm text-danger"
                            >
                                {{ profile.errors.phone }}
                            </p>
                        </div>
                        <div>
                            <button
                                type="submit"
                                :disabled="profile.processing"
                                class="cm-btn"
                            >
                                Guardar datos
                            </button>
                        </div>
                    </form>
                </section>
            </div>

            <div class="flex flex-col gap-5">
                <section class="cm-card cm-card-body flex flex-col gap-4">
                    <h2 class="cm-title-sm">Contraseña</h2>
                    <form
                        class="flex flex-col gap-4"
                        @submit.prevent="savePassword"
                    >
                        <div>
                            <label for="current_password" class="cm-label"
                                >Contraseña actual</label
                            >
                            <input
                                id="current_password"
                                v-model="password.current_password"
                                type="password"
                                autocomplete="current-password"
                                required
                                class="cm-input"
                            />
                            <p
                                v-if="password.errors.current_password"
                                class="mt-1 text-sm text-danger"
                            >
                                {{ password.errors.current_password }}
                            </p>
                        </div>
                        <div>
                            <label for="password" class="cm-label"
                                >Contraseña nueva</label
                            >
                            <input
                                id="password"
                                v-model="password.password"
                                type="password"
                                autocomplete="new-password"
                                required
                                class="cm-input"
                            />
                            <p
                                v-if="password.errors.password"
                                class="mt-1 text-sm text-danger"
                            >
                                {{ password.errors.password }}
                            </p>
                        </div>
                        <div>
                            <label for="password_confirmation" class="cm-label"
                                >Confirmá la contraseña</label
                            >
                            <input
                                id="password_confirmation"
                                v-model="password.password_confirmation"
                                type="password"
                                autocomplete="new-password"
                                required
                                class="cm-input"
                            />
                        </div>
                        <div>
                            <button
                                type="submit"
                                :disabled="password.processing"
                                class="cm-btn"
                            >
                                Cambiar contraseña
                            </button>
                        </div>
                    </form>
                </section>

                <section class="cm-card cm-card-body flex flex-col gap-4">
                    <div>
                        <h2 class="cm-title-sm">Sesiones activas</h2>
                        <p class="mt-1 text-sm text-muted-foreground">
                            Si ves un dispositivo que no reconocés, cerrá esa
                            sesión.
                        </p>
                    </div>
                    <ul class="divide-y divide-border">
                        <li
                            v-for="session in sessions"
                            :key="session.id"
                            class="flex items-center justify-between gap-3 py-3"
                        >
                            <div class="min-w-0">
                                <p class="truncate text-sm font-medium">
                                    {{
                                        session.user_agent ||
                                        'Dispositivo desconocido'
                                    }}
                                    <span
                                        v-if="session.current"
                                        class="ml-2 text-xs font-semibold text-primary"
                                        >(esta sesión)</span
                                    >
                                </p>
                                <p class="text-xs text-muted-foreground">
                                    {{ session.ip_address || 'IP desconocida' }}
                                    · {{ formatDate(session.last_activity) }}
                                </p>
                            </div>
                            <button
                                v-if="!session.current"
                                type="button"
                                class="text-sm font-semibold text-danger hover:underline"
                                @click="closeSession(session.id)"
                            >
                                Cerrar
                            </button>
                        </li>
                    </ul>
                </section>
            </div>
        </div>
    </div>
</template>
