import { describe, expect, test } from 'bun:test'

import {
    formatAsuncionDate,
    formatDate,
    formatGuaranies,
} from '../../resources/js/lib/format'
import {
    benefitTypeLabel,
    programKindLabel,
    roleLabel,
    statusLabel,
} from '../../resources/js/lib/labels'

describe('formato paraguayo', () => {
    test('formatea guaraníes sin decimales', () => {
        const formatted = formatGuaranies(1234)
        expect(formatted).toContain('1.234')
        expect(formatted).toContain('Gs.')
    })

    test('formatea fechas de calendario sin desfase de zona horaria', () => {
        expect(formatDate('2026-12-16')).toBe('16/12/2026')
        expect(formatDate(null)).toBe('—')
        expect(formatAsuncionDate('2026-12-16T12:30:00Z')).toContain('2026')
    })
})

describe('etiquetas legibles en español', () => {
    test('traduce estados, roles, tipos y programas', () => {
        expect(statusLabel('pending_approval')).toBe('En revisión')
        expect(statusLabel('active')).toBe('Activo')
        expect(statusLabel('unknown')).toBe('unknown')
        expect(roleLabel('merchant_operator')).toBe('Operador de comercio')
        expect(benefitTypeLabel('percentage')).toBe('Descuento')
        expect(programKindLabel('employees')).toBe('Empleados')
        expect(programKindLabel(null)).toBe('General')
    })
})
