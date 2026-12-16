import { describe, expect, test } from 'bun:test'

import {
    defaultWeeklySchedule,
    formatScheduleText,
    parseWeeklySchedule,
    parseWeeklyScheduleJSON,
    scheduleToJSON,
    serializeWeeklySchedule,
    validateWeeklySchedule,
} from '../../resources/js/lib/schedule'

describe('horarios comerciales', () => {
    test('parsea el JSON almacenado y conserva el orden semanal', () => {
        const schedule = parseWeeklySchedule({
            lunes: '08:00-18:00',
            martes: '08:00-18:00',
            miercoles: '08:00-18:00',
            jueves: '08:00-18:00',
            viernes: '08:00-18:00',
            sabado: '09:00-13:00',
        })
        expect(schedule.lunes).toEqual({
            enabled: true,
            open: '08:00',
            close: '18:00',
        })
        expect(schedule.domingo.enabled).toBe(false)
        expect(formatScheduleText(serializeWeeklySchedule(schedule))).toBe(
            'Lunes a viernes: 08:00–18:00 · Sábado: 09:00–13:00',
        )
    })

    test('serializa solo días activos con formato HH:mm-HH:mm', () => {
        const schedule = defaultWeeklySchedule()
        schedule.domingo = { enabled: true, open: '10:00', close: '14:00' }
        expect(serializeWeeklySchedule(schedule)).toEqual({
            lunes: '08:00-18:00',
            martes: '08:00-18:00',
            miercoles: '08:00-18:00',
            jueves: '08:00-18:00',
            viernes: '08:00-18:00',
            domingo: '10:00-14:00',
        })
        expect(parseWeeklySchedule(JSON.parse(scheduleToJSON(schedule))).domingo).toEqual({
            enabled: true,
            open: '10:00',
            close: '14:00',
        })
    })

    test('muestra días cerrados omitidos y valores inválidos sin romper', () => {
        expect(formatScheduleText({})).toBe('Horario no definido')
        expect(
            parseWeeklySchedule({ lunes: '25:00-18:00' }).lunes.enabled,
        ).toBe(false)
        expect(
            parseWeeklyScheduleJSON('no-es-json').lunes.enabled,
        ).toBe(false)
        expect(
            formatScheduleText({ lunes: '08:00-18:00', martes: '08:00-18:00' }),
        ).toBe('Lunes y martes: 08:00–18:00')
        expect(formatScheduleText({ domingo: '09:00-12:00' })).toBe(
            'Domingo: 09:00–12:00',
        )
    })

    test('valida horas inválidas y rangos vacíos por día', () => {
        const schedule = defaultWeeklySchedule()
        schedule.lunes = { enabled: true, open: '18:00', close: '18:00' }
        schedule.martes = { enabled: true, open: '8:00', close: '18:00' }
        const errors = validateWeeklySchedule(schedule)
        expect(errors.lunes).toContain('no pueden ser iguales')
        expect(errors.martes).toContain('HH:mm')
        expect(errors.miercoles).toBeUndefined()
    })
})
