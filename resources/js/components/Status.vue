<script setup lang="ts">
interface Props {
    variant?: 'loading' | 'error' | 'success' | 'empty'
    title?: string
    message?: string
    actionLabel?: string
    onAction?: () => void
}

const props = defineProps<Props>()
const variant = props.variant || 'empty'

const iconMap: Record<string, string> = {
    loading: '⟳',
    error: '⚠',
    success: '✓',
    empty: '○',
}

const colorMap: Record<string, string> = {
    loading: 'text-muted-foreground',
    error: 'text-danger',
    success: 'text-primary',
    empty: 'text-muted-foreground',
}
</script>

<template>
    <div class="flex flex-col items-center justify-center py-12 text-center">
        <div :class="['text-4xl mb-3', colorMap[variant]]">
            {{ iconMap[variant] }}
        </div>
        <h3 class="text-lg font-semibold text-foreground">
            {{ props.title || '' }}
        </h3>
        <p v-if="props.message" class="mt-2 text-sm text-muted-foreground">
            {{ props.message }}
        </p>
        <button
            v-if="props.actionLabel"
            class="mt-4 text-sm font-medium text-primary hover:underline"
            @click="props.onAction?.()"
        >
            {{ props.actionLabel }}
        </button>
    </div>
</template>
