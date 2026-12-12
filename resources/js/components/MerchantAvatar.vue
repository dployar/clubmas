<script setup lang="ts">
import { computed } from 'vue';
import Avatar from './Avatar.vue';
import type { AvatarProps } from '../types/avatar';
import type { Merchant } from '../types/catalog';

const props = withDefaults(
    defineProps<{
        merchant?: Merchant | null;
        avatar?: AvatarProps | null;
        size?: 'sm' | 'md' | 'lg';
    }>(),
    { size: 'sm' },
);

// El avatar puede venir en el comercio o por separado; sin imagen se muestran iniciales.
const resolved = computed(() => props.avatar ?? props.merchant?.avatar ?? null);

const name = computed(() => props.merchant?.name ?? '');
</script>

<template>
    <Avatar :avatar="resolved" :size="size" decorative />
    <span class="sr-only">{{ name }}</span>
</template>
