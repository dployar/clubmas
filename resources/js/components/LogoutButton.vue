<script setup lang="ts">
import { router } from '@inertiajs/vue3';

function signOut(): void {
    router.post('/logout');
}
</script>

<template>
    <button type="button"
        class="rounded border border-border-strong bg-surface px-3 py-2 text-sm text-muted hover:border-danger hover:text-danger"
        @click="signOut">
        Cerrar sesión
    </button>
</template>
