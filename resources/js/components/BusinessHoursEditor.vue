<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import {
    WEEK_DAYS,
    extractWeeklyScheduleRanges,
    parseWeeklyScheduleJSON,
    scheduleToJSON,
    validateWeeklySchedule,
    type EditableSchedule,
    type WeekDayKey,
} from '../lib/schedule'

const props = withDefaults(
    defineProps<{
        modelValue?: string | null
        error?: string
        idPrefix?: string
        title?: string
        description?: string
    }>(),
    {
        modelValue: '',
        error: '',
        idPrefix: 'schedule',
        title: 'Horario semanal',
        description:
            'Horario local de Paraguay (America/Asunción), en formato de 24 horas.',
    },
)

const emit = defineEmits<{
    'update:modelValue': [value: string]
}>()

const daySchedule = reactive<EditableSchedule>(
    parseWeeklyScheduleJSON(props.modelValue),
)
const preservedRanges = reactive<Partial<Record<WeekDayKey, string>>>(
    extractWeeklyScheduleRanges(props.modelValue),
)

let lastEmitted = props.modelValue ?? ''

function resetPreservedRanges(source: string | null | undefined): void {
    const next = extractWeeklyScheduleRanges(source)
    for (const day of WEEK_DAYS) {
        const value = next[day.key]
        if (value) {
            preservedRanges[day.key] = value
        } else {
            delete preservedRanges[day.key]
        }
    }
}

function applyIncoming(value: string | null | undefined): void {
    const incoming = value ?? ''
    if (incoming === lastEmitted) {
        return
    }
    const parsed = parseWeeklyScheduleJSON(incoming)
    for (const day of WEEK_DAYS) {
        daySchedule[day.key].enabled = parsed[day.key].enabled
        daySchedule[day.key].open = parsed[day.key].open
        daySchedule[day.key].close = parsed[day.key].close
    }
    resetPreservedRanges(incoming)
    lastEmitted = incoming
}

function emitSchedule(): void {
    const next = scheduleToJSON(daySchedule, preservedRanges)
    lastEmitted = next
    emit('update:modelValue', next)
}

watch(
    () => props.modelValue,
    (value) => applyIncoming(value),
)

watch(daySchedule, emitSchedule, { deep: true })

const errors = computed(() => validateWeeklySchedule(daySchedule))
const hasErrors = computed(() => Object.keys(errors.value).length > 0)

const hourOptions = Array.from({ length: 24 }, (_, hour) => {
    const value = String(hour).padStart(2, '0')
    return { label: value, value }
})

const baseMinuteOptions = [0, 5, 10, 15, 20, 25, 30, 35, 40, 45, 50, 55].map(
    (minute) => {
        const value = String(minute).padStart(2, '0')
        return { label: value, value }
    },
)

function minuteOptions(time: string): Array<{ label: string; value: string }> {
    const minute = time.slice(3, 5)
    if (!/^\d{2}$/.test(minute)) {
        return baseMinuteOptions
    }
    if (baseMinuteOptions.some((option) => option.value === minute)) {
        return baseMinuteOptions
    }
    return [...baseMinuteOptions, { label: minute, value: minute }].sort(
        (a, b) => a.value.localeCompare(b.value),
    )
}

function setTimePart(
    day: WeekDayKey,
    field: 'open' | 'close',
    part: 'hour' | 'minute',
    value: string | number,
): void {
    const text = String(value).padStart(2, '0')
    const current = daySchedule[day][field]
    const hour = part === 'hour' ? text : current.slice(0, 2)
    const minute = part === 'minute' ? text : current.slice(3, 5)
    daySchedule[day][field] = `${hour}:${minute}`
}

function copyToAllDays(day: WeekDayKey): void {
    const source = daySchedule[day]
    for (const target of WEEK_DAYS) {
        daySchedule[target.key].enabled = source.enabled
        daySchedule[target.key].open = source.open
        daySchedule[target.key].close = source.close
    }
}

function copyMondayToWeekdays(): void {
    const source = daySchedule.lunes
    for (const target of WEEK_DAYS.slice(0, 5)) {
        daySchedule[target.key].enabled = true
        daySchedule[target.key].open = source.open
        daySchedule[target.key].close = source.close
    }
}
</script>

<template>
    <section
        class="space-y-4 rounded-xl border border-border bg-surface p-4 shadow-soft sm:p-5"
        :aria-labelledby="`${idPrefix}-title`"
    >
        <header
            class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between"
        >
            <div class="space-y-1">
                <h3
                    :id="`${idPrefix}-title`"
                    class="text-base font-semibold text-foreground"
                >
                    {{ title }}
                </h3>
                <p class="text-sm text-muted-foreground">{{ description }}</p>
            </div>
            <UButton
                type="button"
                size="sm"
                color="neutral"
                variant="outline"
                @click="copyMondayToWeekdays"
            >
                Copiar lunes a viernes
            </UButton>
        </header>

        <UAlert
            v-if="props.error"
            color="error"
            variant="subtle"
            :title="props.error"
        />
        <UAlert
            v-else-if="hasErrors"
            color="error"
            variant="subtle"
            title="Revisá los horarios marcados antes de guardar."
        />

        <div class="divide-y divide-border">
            <div
                v-for="day in WEEK_DAYS"
                :key="day.key"
                class="grid gap-3 py-3 first:pt-0 last:pb-0"
            >
                <div
                    class="flex flex-wrap items-center justify-between gap-3 sm:grid-cols-[9rem_1fr]"
                >
                    <div class="flex items-center gap-3">
                        <USwitch
                            v-model="daySchedule[day.key].enabled"
                            :aria-label="`Habilitar ${day.label}`"
                            color="primary"
                        />
                        <span class="text-sm font-medium text-foreground">{{
                            day.label
                        }}</span>
                    </div>

                    <div
                        v-if="daySchedule[day.key].enabled"
                        class="grid grid-cols-[1fr_auto_1fr] items-end gap-2 sm:flex sm:flex-wrap sm:items-center"
                    >
                        <div class="space-y-1">
                            <label
                                :for="`${idPrefix}-${day.key}-open-hour`"
                                class="block text-xs font-medium text-muted-foreground"
                                >Apertura</label
                            >
                            <div class="flex items-center gap-1">
                                <USelect
                                    :id="`${idPrefix}-${day.key}-open-hour`"
                                    :model-value="
                                        daySchedule[day.key].open.slice(0, 2)
                                    "
                                    :items="hourOptions"
                                    :aria-label="`Hora de apertura de ${day.label}`"
                                    :aria-invalid="
                                        Boolean(errors[day.key]) || undefined
                                    "
                                    class="w-[4.75rem]"
                                    @update:model-value="
                                        (value) =>
                                            setTimePart(
                                                day.key,
                                                'open',
                                                'hour',
                                                value,
                                            )
                                    "
                                />
                                <span
                                    aria-hidden="true"
                                    class="text-muted-foreground"
                                    >:</span
                                >
                                <USelect
                                    :model-value="
                                        daySchedule[day.key].open.slice(3, 5)
                                    "
                                    :items="
                                        minuteOptions(daySchedule[day.key].open)
                                    "
                                    :aria-label="`Minutos de apertura de ${day.label}`"
                                    :aria-invalid="
                                        Boolean(errors[day.key]) || undefined
                                    "
                                    class="w-[4.75rem]"
                                    @update:model-value="
                                        (value) =>
                                            setTimePart(
                                                day.key,
                                                'open',
                                                'minute',
                                                value,
                                            )
                                    "
                                />
                            </div>
                        </div>

                        <span
                            class="pb-2 text-sm text-muted-foreground"
                            aria-hidden="true"
                            >a</span
                        >

                        <div class="space-y-1">
                            <label
                                :for="`${idPrefix}-${day.key}-close-hour`"
                                class="block text-xs font-medium text-muted-foreground"
                                >Cierre</label
                            >
                            <div class="flex items-center gap-1">
                                <USelect
                                    :id="`${idPrefix}-${day.key}-close-hour`"
                                    :model-value="
                                        daySchedule[day.key].close.slice(0, 2)
                                    "
                                    :items="hourOptions"
                                    :aria-label="`Hora de cierre de ${day.label}`"
                                    :aria-invalid="
                                        Boolean(errors[day.key]) || undefined
                                    "
                                    class="w-[4.75rem]"
                                    @update:model-value="
                                        (value) =>
                                            setTimePart(
                                                day.key,
                                                'close',
                                                'hour',
                                                value,
                                            )
                                    "
                                />
                                <span
                                    aria-hidden="true"
                                    class="text-muted-foreground"
                                    >:</span
                                >
                                <USelect
                                    :model-value="
                                        daySchedule[day.key].close.slice(3, 5)
                                    "
                                    :items="
                                        minuteOptions(
                                            daySchedule[day.key].close,
                                        )
                                    "
                                    :aria-label="`Minutos de cierre de ${day.label}`"
                                    :aria-invalid="
                                        Boolean(errors[day.key]) || undefined
                                    "
                                    class="w-[4.75rem]"
                                    @update:model-value="
                                        (value) =>
                                            setTimePart(
                                                day.key,
                                                'close',
                                                'minute',
                                                value,
                                            )
                                    "
                                />
                            </div>
                        </div>
                    </div>

                    <div v-else class="flex items-center gap-2 sm:col-start-2">
                        <UBadge color="neutral" variant="subtle"
                            >Cerrado</UBadge
                        >
                    </div>
                </div>

                <div
                    class="flex flex-wrap items-center gap-2 sm:pl-[calc(9rem+0.75rem)]"
                >
                    <UButton
                        type="button"
                        size="xs"
                        color="neutral"
                        variant="ghost"
                        @click="copyToAllDays(day.key)"
                    >
                        Copiar {{ day.label.toLowerCase() }} a todos los días
                    </UButton>
                    <span
                        v-if="errors[day.key]"
                        class="text-xs text-danger"
                        role="alert"
                        >{{ errors[day.key] }}</span
                    >
                </div>
            </div>
        </div>
    </section>
</template>
