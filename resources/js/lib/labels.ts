export const statusLabels: Record<string, string> = {
    active: 'Activo',
    inactive: 'Inactivo',
    pending: 'Pendiente',
    pending_approval: 'En revisión',
    pending_review: 'Pendiente de revisión',
    trialing: 'En prueba',
    published: 'Publicado',
    suspended: 'Suspendido',
    cancelled: 'Cancelado',
    expired: 'Vencido',
    rejected: 'Rechazado',
    archived: 'Archivado',
    draft: 'Borrador',
    generated: 'Generado',
    used: 'Usado',
    approved: 'Aprobado',
    new: 'Nuevo',
    contacted: 'Contactado',
    qualified: 'Calificado',
    demo_scheduled: 'Demo agendada',
    converted: 'Convertido',
    discarded: 'Descartado',
    paid: 'Pagado',
    partial: 'Parcial',
}

export const roleLabels: Record<string, string> = {
    superadmin: 'Superadministrador',
    org_admin: 'Administrador empresarial',
    merchant_admin: 'Administrador de comercio',
    merchant_operator: 'Operador de comercio',
    beneficiary: 'Beneficiario',
}

export const benefitTypeLabels: Record<string, string> = {
    percentage: 'Descuento',
    fixed_amount: 'Monto fijo',
    preferred_price: 'Precio preferencial',
    promotion: 'Promoción',
    free: 'Gratis',
    courtesy: 'Cortesía',
}

export const programKindLabels: Record<string, string> = {
    employees: 'Empleados',
    customers: 'Clientes',
    partners: 'Socios',
}

export const paymentMethodLabels: Record<string, string> = {
    cash: 'Efectivo',
    transfer: 'Transferencia',
    transferencia: 'Transferencia',
    card: 'Tarjeta',
    tarjeta: 'Tarjeta',
    other: 'Otro',
}

export const currencyLabels: Record<string, string> = {
    PYG: 'Guaraníes (PYG)',
    USD: 'Dólares (USD)',
}

export function statusLabel(value: string | null | undefined): string {
    if (!value) {
        return '—'
    }
    return statusLabels[value] ?? value
}

export function roleLabel(value: string | null | undefined): string {
    if (!value) {
        return '—'
    }
    return roleLabels[value] ?? value
}

export function benefitTypeLabel(value: string | null | undefined): string {
    if (!value) {
        return '—'
    }
    return benefitTypeLabels[value] ?? value
}

export function programKindLabel(value: string | null | undefined): string {
    if (!value) {
        return 'General'
    }
    return programKindLabels[value] ?? value
}

export function paymentMethodLabel(value: string | null | undefined): string {
    if (!value) {
        return '—'
    }
    return paymentMethodLabels[value] ?? value
}

export function currencyLabel(value: string | null | undefined): string {
    if (!value) {
        return '—'
    }
    return currencyLabels[value] ?? value
}
