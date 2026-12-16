<script setup lang="ts">
import { Link } from '@inertiajs/vue3'

defineProps<{
    reason: string
    token: string
}>()

const titles: Record<string, string> = {
    accepted: 'Esta invitación ya fue utilizada',
    expired: 'Esta invitación venció',
}
</script>

<template>
    <main class="cm-auth-panel min-h-screen">
        <div class="cm-auth-card text-center">
            <h1 class="cm-auth-title">
                {{ titles[reason] || 'Invitación no válida' }}
            </h1>
            <p class="cm-auth-lead mt-3">
                {{
                    reason === 'accepted'
                        ? 'La cuenta ya existe. Iniciá sesión con tu correo y contraseña.'
                        : 'Pedile a la empresa que te invitó que reenvíe la invitación desde su panel de Nonify.'
                }}
            </p>

            <Link href="/login" class="cm-btn mt-6 w-full justify-center"
                >Ir a iniciar sesión</Link
            >
            <Link
                href="/"
                class="mt-4 inline-block text-sm text-muted-foreground underline"
                >Volver al inicio</Link
            >
        </div>
    </main>
</template>
