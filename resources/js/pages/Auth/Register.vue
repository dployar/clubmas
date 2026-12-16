<script setup lang="ts">
import BrandWordmark from '../../components/BrandWordmark.vue'
import { Link, useForm } from '@inertiajs/vue3'

const props = defineProps<{
    token: string
    email: string
}>()

const form = useForm({
    token: props.token,
    name: '',
    email: props.email,
    password: '',
    password_confirmation: '',
})

const highlights = [
    'Acceso sin cargo para empleados',
    'Cupones en el celular, sin instalar apps',
    'Ofertas de comercios aliados de tu zona',
]

function submit() {
    form.post('/register', {
        onFinish: () => form.reset('password', 'password_confirmation'),
    })
}
</script>

<template>
    <main class="cm-auth">
        <aside class="cm-auth-aside">
            <Link href="/" class="cm-auth-brand"
                ><BrandWordmark
                    subtitle="Beneficios para equipos"
                    size="lg"
                    signature
            /></Link>
            <p class="text-sm font-medium text-muted-foreground">
                Conectá. Compartí. Fidelizá.
            </p>

            <div>
                <h1 class="cm-auth-title">Sumate al club de tu empresa.</h1>
                <p class="cm-auth-lead">
                    Fuiste invitado a Nonify. Creá tu cuenta y empezá a usar los
                    beneficios de tu equipo.
                </p>

                <ul class="cm-auth-chips" style="margin-top: 24px">
                    <li
                        v-for="highlight in highlights"
                        :key="highlight"
                        class="cm-auth-chip"
                    >
                        {{ highlight }}
                    </li>
                </ul>
            </div>

            <p class="cm-auth-foot">Nonify · Paraguay</p>
        </aside>

        <section class="cm-auth-panel">
            <div class="cm-auth-card">
                <template v-if="!token">
                    <h2 class="cm-title-sm">Registro por invitación</h2>
                    <p class="cm-subtitle">
                        El registro en Nonify es solo por invitación. Revisá el
                        enlace de tu correo de invitación o iniciá sesión si ya
                        tenés cuenta.
                    </p>
                    <div style="margin-top: 24px">
                        <Link href="/login" class="cm-btn"
                            >Ir a iniciar sesión</Link
                        >
                    </div>
                </template>

                <template v-else>
                    <h2 class="cm-title-sm">Crear cuenta</h2>
                    <p class="cm-subtitle">
                        Completá tus datos para empezar a usar los beneficios.
                    </p>

                    <form class="cm-auth-form" @submit.prevent="submit">
                        <input v-model="form.token" type="hidden" />

                        <div>
                            <label for="name" class="cm-label">Nombre</label>
                            <input
                                id="name"
                                v-model="form.name"
                                type="text"
                                autocomplete="name"
                                required
                                class="cm-input"
                            />
                            <p v-if="form.errors.name" class="cm-auth-error">
                                {{ form.errors.name }}
                            </p>
                        </div>

                        <div>
                            <label for="email" class="cm-label"
                                >Correo electrónico</label
                            >
                            <input
                                id="email"
                                v-model="form.email"
                                type="email"
                                autocomplete="username"
                                required
                                class="cm-input"
                            />
                            <p v-if="form.errors.email" class="cm-auth-error">
                                {{ form.errors.email }}
                            </p>
                            <p v-if="form.errors.token" class="cm-auth-error">
                                {{ form.errors.token }}
                            </p>
                        </div>

                        <div>
                            <label for="password" class="cm-label"
                                >Contraseña</label
                            >
                            <input
                                id="password"
                                v-model="form.password"
                                type="password"
                                autocomplete="new-password"
                                required
                                class="cm-input"
                            />
                            <p
                                v-if="form.errors.password"
                                class="cm-auth-error"
                            >
                                {{ form.errors.password }}
                            </p>
                        </div>

                        <div>
                            <label for="password_confirmation" class="cm-label"
                                >Confirmá la contraseña</label
                            >
                            <input
                                id="password_confirmation"
                                v-model="form.password_confirmation"
                                type="password"
                                autocomplete="new-password"
                                required
                                class="cm-input"
                            />
                        </div>

                        <button
                            type="submit"
                            :disabled="form.processing"
                            class="cm-btn"
                            style="width: 100%"
                        >
                            {{
                                form.processing
                                    ? 'Creando cuenta…'
                                    : 'Crear cuenta'
                            }}
                        </button>
                    </form>

                    <p class="cm-auth-alt">
                        <Link href="/login" class="cm-link"
                            >Ya tengo cuenta</Link
                        >
                    </p>
                </template>
            </div>
        </section>
    </main>
</template>
