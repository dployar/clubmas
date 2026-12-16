<script setup lang="ts">
import { computed, ref } from 'vue'
import type { AvatarProps } from '../types/avatar'

const props = withDefaults(
    defineProps<{
        avatar?: AvatarProps | null
        size?: 'sm' | 'md' | 'lg'
        /** Cuando el avatar acompaña a un nombre visible, es decorativo. */
        decorative?: boolean
    }>(),
    { size: 'md', decorative: false },
)

const failed = ref(false)

const pixels = { sm: 40, md: 96, lg: 256 } as const
const dimension = computed(() => pixels[props.size])

const url = computed(() => props.avatar?.urls?.[props.size] ?? '')
const showImage = computed(() => Boolean(url.value) && !failed.value)
const initials = computed(() =>
    props.avatar?.initials ? props.avatar.initials : '?',
)
</script>

<template>
    <span
        class="inline-flex shrink-0 items-center justify-center overflow-hidden rounded-full bg-primary font-semibold text-foreground select-none"
        :style="{
            width: `${dimension}px`,
            height: `${dimension}px`,
            fontSize: `${Math.max(12, Math.round(dimension / 2.6))}px`,
        }"
    >
        <img
            v-if="showImage"
            :src="url"
            :alt="decorative ? '' : `Avatar de ${initials}`"
            :aria-hidden="decorative ? 'true' : undefined"
            :width="dimension"
            :height="dimension"
            loading="lazy"
            decoding="async"
            class="h-full w-full object-cover"
            @error="failed = true"
        />
        <span v-else aria-hidden="true">{{ initials }}</span>
    </span>
</template>
