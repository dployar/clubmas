<script setup lang="ts">
withDefaults(
    defineProps<{
        subtitle?: string;
        size?: 'sm' | 'md' | 'lg';
    }>(),
    {
        subtitle: '',
        size: 'md',
    },
);
</script>

<template>
    <span class="inline-flex items-center gap-2 font-display font-bold tracking-tight text-text">
        <span
            aria-hidden="true"
            class="inline-flex items-center justify-center rounded-lg bg-brand"
            :class="{
                'h-6 w-6 text-sm': size === 'sm',
                'h-8 w-8 text-base': size === 'md',
                'h-10 w-10 text-lg': size === 'lg',
            }"
        >
            <span class="block rounded-full bg-on-brand" :class="{
                'h-2 w-2': size === 'sm',
                'h-2.5 w-2.5': size === 'md',
                'h-3 w-3': size === 'lg',
            }"></span>
        </span>
        <span class="inline-flex flex-col leading-tight">
            <span :class="{
                'text-base': size === 'sm',
                'text-xl': size === 'md',
                'text-2xl': size === 'lg',
            }">Nonify</span>
            <span v-if="subtitle" class="font-sans text-xs font-medium text-muted">{{ subtitle }}</span>
        </span>
    </span>
</template>
