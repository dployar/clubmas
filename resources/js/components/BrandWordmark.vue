<script setup lang="ts">
withDefaults(
    defineProps<{
        variant?: 'main' | 'multicolor' | 'mono' | 'negative' | 'isotype'
        size?: 'sm' | 'md' | 'lg'
        signature?: boolean
        slogan?: boolean
        subtitle?: string
    }>(),
    {
        variant: 'main',
        size: 'md',
        signature: false,
        slogan: false,
        subtitle: '',
    },
)
</script>

<template>
    <span
        class="inline-flex items-center gap-2 font-display font-bold tracking-tight"
    >
        <span
            v-if="variant === 'isotype'"
            aria-hidden="true"
            class="relative inline-flex items-center justify-center rounded-xl bg-primary font-bold text-primary-foreground"
            :class="{
                'h-7 w-7 text-base': size === 'sm',
                'h-9 w-9 text-xl': size === 'md',
                'h-12 w-12 text-2xl': size === 'lg',
            }"
        >
            n
            <span
                class="absolute right-1 top-1 h-1.5 w-1.5 rounded-full bg-brand-pink"
            ></span>
        </span>

        <span v-else class="inline-flex flex-col leading-none">
            <span
                :class="[
                    {
                        'text-base': size === 'sm',
                        'text-xl': size === 'md',
                        'text-3xl': size === 'lg',
                    },
                    variant === 'negative' ? 'text-primary-foreground' : '',
                ]"
            >
                <template v-if="variant === 'multicolor'">
                    <span class="text-primary">no</span
                    ><span class="text-brand-blue">ni</span
                    ><span class="text-brand-pink">fy</span
                    ><span class="text-brand-amber">.</span>
                </template>
                <template v-else>
                    nonify<span
                        :class="
                            variant === 'negative'
                                ? 'text-primary-foreground'
                                : 'text-brand-pink'
                        "
                        >.</span
                    >
                </template>
            </span>
            <span
                v-if="signature"
                class="mt-1 font-sans text-[10px] font-medium uppercase tracking-[0.18em]"
                :class="
                    variant === 'negative'
                        ? 'text-primary-foreground/80'
                        : 'text-muted-foreground'
                "
            >
                by dployar
            </span>
            <span
                v-if="subtitle"
                class="mt-1 font-sans text-xs font-medium text-muted-foreground"
            >
                {{ subtitle }}
            </span>
        </span>
    </span>
</template>
