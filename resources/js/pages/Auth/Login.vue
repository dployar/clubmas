<script setup lang="ts">
import BrandWordmark from '../../components/BrandWordmark.vue'
import { Link, useForm } from '@inertiajs/vue3'

const form = useForm({
    email: '',
    password: '',
    remember: false,
})

const highlights = [
    'Descuentos reales en comercios de tu zona',
    'Cupones digitales, sin instalar nada',
    'Ahorro verificable para tu empresa',
]

function submit() {
    form.post('/login', {
        onFinish: () => form.reset('password'),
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
                <h1 class="cm-auth-title">
                    El club de beneficios que tu equipo sí usa.
                </h1>
                <p class="cm-auth-lead">
                    Encontrá una oferta, generá tu cupón y usalo en caja. Tu
                    empresa se encarga del resto.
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
                <h2 class="cm-title-sm">Iniciar sesión</h2>
                <p class="cm-subtitle">Accedé a tu cuenta de Nonify.</p>

                <form class="cm-auth-form" @submit.prevent="submit">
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
                    </div>

                    <div>
                        <label for="password" class="cm-label"
                            >Contraseña</label
                        >
                        <input
                            id="password"
                            v-model="form.password"
                            type="password"
                            autocomplete="current-password"
                            required
                            class="cm-input"
                        />
                        <p v-if="form.errors.password" class="cm-auth-error">
                            {{ form.errors.password }}
                        </p>
                    </div>

                    <label class="cm-auth-check">
                        <input
                            v-model="form.remember"
                            type="checkbox"
                            class="rounded border-border-interactive text-primary focus:ring-focus-ring"
                        />
                        Recordarme
                    </label>

                    <button
                        type="submit"
                        :disabled="form.processing"
                        class="cm-btn"
                        style="width: 100%"
                    >
                        {{ form.processing ? 'Ingresando…' : 'Entrar' }}
                    </button>
                </form>

                <div class="cm-auth-links">
                    <Link href="/forgot-password" class="cm-link"
                        >Olvidé mi contraseña</Link
                    >
                    <Link
                        href="/"
                        class="cm-link"
                        style="
                            color: var(--color-muted-foreground);
                            font-weight: 500;
                        "
                        >Volver al inicio</Link
                    >
                </div>
            </div>
        </section>
    </main>
</template>
