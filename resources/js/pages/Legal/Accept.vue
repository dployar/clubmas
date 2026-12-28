<script setup lang="ts">
import { ref } from 'vue'
import type { AcceptPageProps } from '../../types/legal'

const props = defineProps<AcceptPageProps>()

const accepted = ref(false)

function confirmAcceptance() {
    accepted.value = true
}
</script>

<template>
    <main class="mx-auto flex max-w-2xl flex-col gap-6 px-4 py-8">
        <header class="flex flex-col gap-1">
            <p class="text-xs font-semibold uppercase tracking-wide">
                Documento legal
            </p>
            <h1 class="text-2xl font-bold">{{ props.document.document_id }}</h1>
            <p class="text-sm">
                Versión {{ props.document.version }} · Idioma
                {{ props.document.language }}
            </p>
            <p class="break-all text-xs">
                SHA-256: {{ props.document.sha256 }}
            </p>
        </header>

        <article
            class="whitespace-pre-wrap rounded-xl border p-4 text-sm leading-relaxed"
            aria-label="Texto completo del documento presentado"
        >
            {{ props.document.presented_text }}
        </article>

        <form
            v-if="!accepted"
            class="flex flex-col gap-3"
            @submit.prevent="confirmAcceptance"
        >
            <label for="accept-checkbox" class="flex items-start gap-3">
                <input
                    id="accept-checkbox"
                    v-model="accepted"
                    type="checkbox"
                    class="mt-1 h-5 w-5 accent-primary"
                />
                <span>
                    Leí el documento completo de la versión
                    {{ props.document.version }} y acepto su contenido.
                </span>
            </label>
            <button
                type="submit"
                class="rounded-lg bg-primary px-4 py-2 text-primary-foreground"
            >
                Aceptar documento
            </button>
        </form>
        <p v-else role="status">
            Aceptación registrada para la versión {{ props.document.version }}.
        </p>
    </main>
</template>
