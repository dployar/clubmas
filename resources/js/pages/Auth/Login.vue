<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';

const form = useForm({
    email: '',
    password: '',
    remember: false,
});

const highlights = [
    'Descuentos reales en comercios de tu zona',
    'Cupones digitales, sin instalar nada',
    'Ahorro verificable para tu empresa',
];

function submit() {
    form.post('/login', {
        onFinish: () => form.reset('password'),
    });
}
</script>

<template>
    <main class="cm-auth">
        <aside class="cm-auth-aside">
            <Link href="/" class="cm-auth-brand">
                Club Más
                <div class="cm-auth-brand-sub">Beneficios para equipos</div>
            </Link>

            <div>
                <h1 class="cm-auth-title">El club de beneficios que tu equipo sí usa.</h1>
                <p class="cm-auth-lead">
                    Encontrá una oferta, generá tu cupón y usalo en caja. Tu empresa se encarga del resto.
                </p>

                <ul class="cm-auth-chips" style="margin-top: 24px">
                    <li v-for="highlight in highlights" :key="highlight" class="cm-auth-chip">{{ highlight }}</li>
                </ul>
            </div>

            <p class="cm-auth-foot">Club Más · Paraguay</p>
        </aside>

        <section class="cm-auth-panel">
            <div class="cm-auth-card">
                <h2 class="cm-title-sm">Iniciar sesión</h2>
                <p class="cm-subtitle">Accedé a tu cuenta de Club Más.</p>

                <form class="cm-auth-form" @submit.prevent="submit">
                    <div>
                        <label for="email" class="cm-label">Correo electrónico</label>
                        <input id="email" v-model="form.email" type="email" autocomplete="username" required
                            class="cm-input" />
                        <p v-if="form.errors.email" class="cm-auth-error">{{ form.errors.email }}</p>
                    </div>

                    <div>
                        <label for="password" class="cm-label">Contraseña</label>
                        <input id="password" v-model="form.password" type="password" autocomplete="current-password"
                            required class="cm-input" />
                        <p v-if="form.errors.password" class="cm-auth-error">{{ form.errors.password }}</p>
                    </div>

                    <label class="cm-auth-check">
                        <input v-model="form.remember" type="checkbox"
                            class="rounded border-gray-300 text-green-700 focus:ring-green-700" />
                        Recordarme
                    </label>

                    <button type="submit" :disabled="form.processing" class="cm-btn" style="width: 100%">
                        {{ form.processing ? 'Ingresando…' : 'Entrar' }}
                    </button>
                </form>

                <div class="cm-auth-links">
                    <Link href="/forgot-password" class="cm-link">Olvidé mi contraseña</Link>
                    <Link href="/" class="cm-link" style="color: #475467; font-weight: 500">Volver al inicio</Link>
                </div>
            </div>
        </section>
    </main>
</template>
