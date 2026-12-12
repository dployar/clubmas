<script setup lang="ts">
import { router } from '@inertiajs/vue3';

function signOut(): void {
    router.post('/logout');
}
</script>

<template>
    <button type="button"
        class="rounded border border-gray-300 bg-white px-3 py-2 text-sm text-gray-600 hover:border-red-300 hover:text-red-700"
        @click="signOut">
        Cerrar sesión
    </button>
</template>
