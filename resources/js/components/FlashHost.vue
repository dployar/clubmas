<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

const page = usePage();
const status = computed(() => {
    const value = (page.props as Record<string, unknown> | undefined)?.status;
    return typeof value === 'string' ? value : '';
});
</script>

<template>
    <div v-if="status" role="status" aria-live="polite"
        class="mx-auto mt-4 max-w-6xl rounded border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-900">
        {{ status }}
    </div>
    <slot />
</template>
