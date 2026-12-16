<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import { computed } from 'vue'

const props = defineProps<{
    /** Cursor de la página siguiente; vacío cuando no hay más. */
    nextCursor?: string | null
    /** Cursor de la página anterior; vacío cuando está en la primera. */
    previousCursor?: string | null
    /** Base de la URL (sin query) a la que se agrega el cursor. */
    baseUrl?: string
    perPage?: number
}>()

const hasNext = computed(() => Boolean(props.nextCursor))
const hasPrevious = computed(() => Boolean(props.previousCursor))
const perPage = computed(() => props.perPage ?? 20)

function url(cursor: string): string {
    const [path, query] = (props.baseUrl ?? window.location.pathname).split('?')
    const params = new URLSearchParams(query ?? '')
    params.set('cursor', cursor)

    return `${path}?${params.toString()}`
}
</script>

<template>
    <nav
        v-if="hasNext || hasPrevious"
        class="flex items-center justify-between gap-3"
        aria-label="Paginación"
    >
        <Link
            v-if="hasPrevious"
            :href="url(previousCursor ?? '')"
            class="cm-btn cm-btn-outline cm-btn-sm"
            preserve-scroll
        >
            ← Anterior
        </Link>
        <span v-else class="text-sm text-muted-foreground"></span>

        <span class="text-xs text-muted-foreground"
            >Máximo {{ perPage }} por página</span
        >

        <Link
            v-if="hasNext"
            :href="url(nextCursor ?? '')"
            class="cm-btn cm-btn-outline cm-btn-sm"
            preserve-scroll
        >
            Siguiente →
        </Link>
        <span v-else class="text-sm text-muted-foreground"></span>
    </nav>
</template>
