export const WEEK_DAYS = [
    { key: 'lunes', label: 'Lunes' },
    { key: 'martes', label: 'Martes' },
    { key: 'miercoles', label: 'Miércoles' },
    { key: 'jueves', label: 'Jueves' },
    { key: 'viernes', label: 'Viernes' },
    { key: 'sabado', label: 'Sábado' },
    { key: 'domingo', label: 'Domingo' },
] as const

export type WeekDayKey = (typeof WEEK_DAYS)[number]['key']

export interface DayHours {
    enabled: boolean
    open: string
    close: string
}

export type EditableSchedule = Record<WeekDayKey, DayHours>

export type WeeklySchedule = Record<string, string>

const TIME_PATTERN = /^([01]\d|2[0-3]):([0-5]\d)$/

export function isValidTime(value: string): boolean {
    return TIME_PATTERN.test(value)
}

export function defaultWeeklySchedule(): EditableSchedule {
    const schedule = {} as EditableSchedule
    for (const day of WEEK_DAYS) {
        const weekday = day.key !== 'sabado' && day.key !== 'domingo'
        schedule[day.key] = {
            enabled: weekday,
            open: '08:00',
            close: '18:00',
        }
    }
    return schedule
}

interface TimeRange {
    open: string
    close: string
}

function parseRanges(value: string): TimeRange[] | null {
    const segments = value.split(',').map((part) => part.trim())
    if (segments.length === 0 || segments.some((segment) => !segment)) {
        return null
    }
    const ranges: TimeRange[] = []
    for (const segment of segments) {
        const parts = segment.split('-').map((part) => part.trim())
        if (parts.length !== 2) {
            return null
        }
        const [open, close] = parts
        if (!isValidTime(open) || !isValidTime(close)) {
            return null
        }
        ranges.push({ open, close })
    }
    return ranges
}

export function parseWeeklySchedule(
    input: Record<string, string> | null | undefined,
): EditableSchedule {
    const schedule = defaultWeeklySchedule()
    if (!input) {
        for (const day of WEEK_DAYS) {
            schedule[day.key].enabled = false
        }
        return schedule
    }

    for (const day of WEEK_DAYS) {
        schedule[day.key].enabled = false
    }

    for (const day of WEEK_DAYS) {
        const raw = input[day.key]
        if (typeof raw !== 'string') {
            continue
        }
        const ranges = parseRanges(raw)
        if (!ranges) {
            continue
        }
        schedule[day.key] = {
            enabled: true,
            open: ranges[0].open,
            close: ranges[0].close,
        }
    }
    return schedule
}

export function parseWeeklyScheduleJSON(
    raw: string | null | undefined,
): EditableSchedule {
    if (!raw || !raw.trim()) {
        return parseWeeklySchedule(null)
    }
    try {
        const parsed: unknown = JSON.parse(raw)
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
            return parseWeeklySchedule(null)
        }
        const schedule: Record<string, string> = {}
        for (const [key, value] of Object.entries(
            parsed as Record<string, unknown>,
        )) {
            if (typeof value === 'string') {
                schedule[key] = value
            }
        }
        return parseWeeklySchedule(schedule)
    } catch {
        return parseWeeklySchedule(null)
    }
}

export function serializeWeeklySchedule(
    schedule: EditableSchedule,
): WeeklySchedule {
    const result: WeeklySchedule = {}
    for (const day of WEEK_DAYS) {
        const hours = schedule[day.key]
        if (!hours.enabled) {
            continue
        }
        result[day.key] = `${hours.open}-${hours.close}`
    }
    return result
}

export function extractWeeklyScheduleRanges(
    raw: string | null | undefined,
): Partial<Record<WeekDayKey, string>> {
    const preserved: Partial<Record<WeekDayKey, string>> = {}
    if (!raw || !raw.trim()) {
        return preserved
    }
    try {
        const parsed: unknown = JSON.parse(raw)
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
            return preserved
        }
        const source = parsed as Record<string, unknown>
        for (const day of WEEK_DAYS) {
            const value = source[day.key]
            if (typeof value !== 'string') {
                continue
            }
            const ranges = parseRanges(value)
            if (ranges && ranges.length > 1) {
                preserved[day.key] = ranges
                    .map((range) => `${range.open}-${range.close}`)
                    .join(',')
            }
        }
    } catch {
        return preserved
    }
    return preserved
}

export function scheduleToJSON(
    schedule: EditableSchedule,
    preservedRanges: Partial<Record<WeekDayKey, string>> = {},
): string {
    const serialized = serializeWeeklySchedule(schedule)
    for (const day of WEEK_DAYS) {
        const hours = serialized[day.key]
        const preserved = preservedRanges[day.key]
        if (!hours || !preserved) {
            continue
        }
        if (preserved.split(',')[0] === hours) {
            serialized[day.key] = preserved
        }
    }
    return JSON.stringify(serialized)
}

export function scheduleJSONFromInput(
    input: Record<string, string> | null | undefined,
): string {
    return JSON.stringify(input ?? {})
}

export function validateWeeklySchedule(
    schedule: EditableSchedule,
): Partial<Record<WeekDayKey, string>> {
    const errors: Partial<Record<WeekDayKey, string>> = {}
    for (const day of WEEK_DAYS) {
        const hours = schedule[day.key]
        if (!hours.enabled) {
            continue
        }
        if (!isValidTime(hours.open) || !isValidTime(hours.close)) {
            errors[day.key] =
                'Usá horas válidas en formato de 24 horas (HH:mm).'
        } else if (hours.open === hours.close) {
            errors[day.key] =
                'La hora de apertura y cierre no pueden ser iguales.'
        }
    }
    return errors
}

interface ScheduleSegment {
    label: string
    hours: string
}

function formatHoursRange(value: string): string {
    return value
        .split(',')
        .map((part) => part.trim().replace('-', '–'))
        .filter(Boolean)
        .join(', ')
}

function dayLabel(key: string, capitalize = true): string {
    const found = WEEK_DAYS.find((day) => day.key === key)
    const label = (found?.label ?? key).toLowerCase()
    return capitalize ? label.charAt(0).toUpperCase() + label.slice(1) : label
}

export function formatScheduleSegments(
    schedule: Record<string, string> | null | undefined,
): ScheduleSegment[] {
    if (!schedule) {
        return []
    }
    const validDays: Array<{ key: WeekDayKey; label: string; hours: string }> =
        []
    for (const day of WEEK_DAYS) {
        const raw = schedule[day.key]
        if (typeof raw !== 'string' || !raw.trim()) {
            continue
        }
        if (!parseRanges(raw)) {
            continue
        }
        validDays.push({
            key: day.key,
            label: day.label,
            hours: formatHoursRange(raw),
        })
    }

    const segments: Array<{
        start: string
        end: string
        endIndex: number
        hours: string
        endLabel: string
    }> = []
    WEEK_DAYS.forEach((day, index) => {
        const entry = validDays.find((item) => item.key === day.key)
        if (!entry) {
            return
        }
        const previous = segments[segments.length - 1]
        const previousIndex = WEEK_DAYS.findIndex(
            (weekDay) => weekDay.key === previous?.end,
        )
        if (
            previous &&
            previous.hours === entry.hours &&
            previousIndex === index - 1
        ) {
            previous.end = entry.key
            previous.endIndex = index
            previous.endLabel = entry.label
            return
        }
        segments.push({
            start: entry.key,
            end: entry.key,
            endIndex: index,
            hours: entry.hours,
            endLabel: entry.label,
        })
    })

    return segments.map((segment) => {
        if (segment.start === segment.end) {
            return {
                label: dayLabel(segment.start),
                hours: segment.hours,
            }
        }
        if (
            segment.endIndex -
                WEEK_DAYS.findIndex((day) => day.key === segment.start) ===
            1
        ) {
            return {
                label: `${dayLabel(segment.start)} y ${dayLabel(segment.end, false)}`,
                hours: segment.hours,
            }
        }
        return {
            label: `${dayLabel(segment.start)} a ${dayLabel(segment.end, false)}`,
            hours: segment.hours,
        }
    })
}

export function formatScheduleText(
    schedule: Record<string, string> | null | undefined,
    emptyLabel = 'Horario no definido',
): string {
    const segments = formatScheduleSegments(schedule)
    if (segments.length === 0) {
        return emptyLabel
    }
    return segments
        .map((segment) => `${segment.label}: ${segment.hours}`)
        .join(' · ')
}
