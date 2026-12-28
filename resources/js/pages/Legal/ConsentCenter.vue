<script setup lang="ts">
import { computed, ref } from 'vue'
import type { ConsentCenterProps } from '../../types/legal'

const props = defineProps<ConsentCenterProps>()

const selected = ref<Record<string, boolean>>({})

function toggle(scope: string) {
    selected.value[scope] = !selected.value[scope]
}

const effective = computed(() => {
    const state: Record<string, string> = {}
    for (const event of [...props.events].reverse()) {
        if (event.event_type === 'consent_withdrawal') {
            state['withdrawn'] = 'Retirado'
        } else if (event.event_type === 'marketing_consent') {
            state['marketing'] = 'Otorgado'
        } else if (event.event_type === 'cookie_consent') {
            state['cookies'] = 'Otorgado'
        }
    }
    return state
})
</script>

<template>
    <main class="mx-auto flex max-w-2xl flex-col gap-6 px-4 py-8">
        <h1 class="text-2xl font-bold">Centro de consentimientos</h1>
        <p class="text-sm text-muted-foreground">
            Elegí de forma independiente cada finalidad. Rechazar una opción no
            bloquea el uso de la plataforma.
        </p>

        <section
            v-for="option in props.consents"
            :key="option.scope"
            class="flex flex-col gap-2 rounded-xl border p-4"
        >
            <label
                :for="`consent-${option.scope}`"
                class="flex items-center gap-3"
            >
                <input
                    :id="`consent-${option.scope}`"
                    type="checkbox"
                    class="h-5 w-5 accent-primary"
                    :checked="selected[option.scope] === true"
                    :aria-describedby="`consent-${option.scope}-help`"
                    @change="toggle(option.scope)"
                />
                <span>{{ option.label }}</span>
            </label>
            <p :id="`consent-${option.scope}-help`" class="text-xs">
                Estado actual:
                {{
                    option.scope === 'marketing'
                        ? (effective['marketing'] ?? 'No otorgado')
                        : (effective['cookies'] ?? 'No otorgado')
                }}
            </p>
        </section>

        <section class="flex flex-col gap-2">
            <h2 class="text-lg font-semibold">
                Historial de versiones aceptadas
            </h2>
            <p v-if="props.events.length === 0" class="text-sm">
                Todavía no hay aceptaciones registradas.
            </p>
            <ul v-else class="flex flex-col gap-2">
                <li
                    v-for="event in props.events"
                    :key="event.id"
                    class="rounded-lg border p-3 text-sm"
                >
                    <span class="font-medium">{{ event.event_type }}</span>
                    <span> · {{ event.occurred_at }}</span>
                    <span class="block break-all text-xs">
                        Evidencia: {{ event.evidence_ref }}
                    </span>
                </li>
            </ul>
        </section>
    </main>
</template>
