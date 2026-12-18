const ASUNCION_TIME_ZONE = 'America/Asuncion'

export function formatGuaranies(amount: number): string {
    return new Intl.NumberFormat('es-PY', {
        style: 'currency',
        currency: 'PYG',
        minimumFractionDigits: 0,
        maximumFractionDigits: 0,
    }).format(amount)
}

export function formatAsuncionDate(iso: string): string {
    return new Date(iso).toLocaleString('es-PY', {
        timeZone: ASUNCION_TIME_ZONE,
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
    })
}

export function formatDate(value: string | null | undefined): string {
    if (!value) {
        return '—'
    }
    if (/^\d{4}-\d{2}-\d{2}$/.test(value)) {
        const [year, month, day] = value.split('-')
        return `${day}/${month}/${year}`
    }
    const date = new Date(value)
    if (Number.isNaN(date.getTime())) {
        return value
    }
    return date.toLocaleDateString('es-PY', {
        timeZone: ASUNCION_TIME_ZONE,
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
    })
}

export function formatShortDate(value: string | null | undefined): string {
    if (!value) {
        return '—'
    }
    if (/^\d{4}-\d{2}-\d{2}/.test(value)) {
        return formatDate(value.slice(0, 10))
    }
    return formatDate(value)
}

export function formatDateTime(value: string | null | undefined): string {
    if (!value) {
        return '—'
    }
    const date = new Date(value)
    if (Number.isNaN(date.getTime())) {
        return value
    }
    return date.toLocaleString('es-PY', {
        timeZone: ASUNCION_TIME_ZONE,
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    })
}

export function formatTime(value: string | null | undefined): string {
    if (!value) {
        return '—'
    }
    const date = new Date(value)
    if (Number.isNaN(date.getTime())) {
        return value
    }
    return date.toLocaleTimeString('es-PY', {
        timeZone: ASUNCION_TIME_ZONE,
        hour: '2-digit',
        minute: '2-digit',
    })
}
