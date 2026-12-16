<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
</script>

<template>
    <main class="min-h-screen bg-background py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-md mx-auto">
            <div class="bg-surface shadow rounded-lg p-6">
                <h1 class="text-xl font-bold text-primary">Nonify</h1>
                <p class="mt-2 text-muted-foreground">
                    Bienvenido a Nonify — beneficios corporativos y
                    fidelización.
                </p>
                <nav class="mt-6 space-y-2">
                    <Link
                        :href="route('login')"
                        class="block w-full text-center bg-primary hover:bg-primary-hover text-primary-foreground px-4 py-2 rounded"
                    >
                        Iniciar sesión
                    </Link>
                </nav>
            </div>
        </div>
    </main>
</template>
