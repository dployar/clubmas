type Mode = 'monthly' | 'annual'

type PricingConfig = {
    minimum: number
    included: number
    extra: number
    discount: number
    vat: number
    minCollaborators: number
    maxCollaborators: number
}

const root = document.getElementById('pricing-calculator')

function readNumber(dataset: DOMStringMap, key: string): number | null {
    const raw = dataset[key]
    if (raw === undefined || raw.trim() === '') return null
    const value = Number(raw)
    return Number.isFinite(value) && value >= 0 ? value : null
}

function readConfig(dataset: DOMStringMap): PricingConfig | null {
    const minimum = readNumber(dataset, 'minimum')
    const included = readNumber(dataset, 'included')
    const extra = readNumber(dataset, 'extra')
    const discount = readNumber(dataset, 'discount')
    const vat = readNumber(dataset, 'vat')
    const minCollaborators = readNumber(dataset, 'min')
    const maxCollaborators = readNumber(dataset, 'max')

    if (
        minimum === null ||
        included === null ||
        included < 1 ||
        extra === null ||
        discount === null ||
        vat === null ||
        minCollaborators === null ||
        maxCollaborators === null ||
        minCollaborators < 1 ||
        maxCollaborators < minCollaborators
    ) {
        return null
    }

    return {
        minimum,
        included,
        extra,
        discount,
        vat,
        minCollaborators,
        maxCollaborators,
    }
}

function calculate(
    config: PricingConfig,
    collaborators: number,
    mode: Mode,
): { subtotal: number; vat: number; total: number; saving: number } {
    const monthly =
        config.minimum +
        Math.max(0, collaborators - config.included) * config.extra
    let subtotal = monthly
    let saving = 0

    if (mode === 'annual') {
        const gross = monthly * 12
        saving = Math.floor((gross * config.discount) / 100)
        subtotal = gross - saving
    }

    const vat = Math.round((subtotal * config.vat) / 100)
    return { subtotal, vat, total: subtotal + vat, saving }
}

if (root) {
    const config = readConfig(root.dataset)
    const input = document.getElementById(
        'pricing-collaborators',
    ) as HTMLInputElement | null
    const modeInputs = Array.from(
        document.querySelectorAll<HTMLInputElement>(
            'input[name="pricing-mode"]',
        ),
    )
    const subtotalOut = document.getElementById('pricing-subtotal')
    const vatOut = document.getElementById('pricing-vat')
    const totalOut = document.getElementById('pricing-total')
    const savingOut = document.getElementById('pricing-saving')
    const savingRow = document.getElementById('pricing-saving-row')
    const periodOut = document.getElementById('pricing-period')
    const unavailable = document.getElementById('pricing-unavailable')

    const formatter = new Intl.NumberFormat('es-PY', {
        maximumFractionDigits: 0,
    })
    const format = (value: number): string => `Gs. ${formatter.format(value)}`

    if (!config) {
        if (input) input.disabled = true
        for (const modeInput of modeInputs) modeInput.disabled = true
        if (unavailable) unavailable.hidden = false
    } else {
        const render = (): void => {
            const raw = Number(input?.value ?? config.minCollaborators)
            const collaborators = Math.min(
                config.maxCollaborators,
                Math.max(
                    config.minCollaborators,
                    Number.isFinite(raw)
                        ? Math.trunc(raw)
                        : config.minCollaborators,
                ),
            )
            if (input && input.value !== String(collaborators)) {
                input.value = String(collaborators)
            }

            const mode: Mode =
                modeInputs.find((element) => element.checked)?.value ===
                'annual'
                    ? 'annual'
                    : 'monthly'
            const result = calculate(config, collaborators, mode)

            if (subtotalOut) subtotalOut.textContent = format(result.subtotal)
            if (vatOut) vatOut.textContent = format(result.vat)
            if (totalOut) totalOut.textContent = format(result.total)
            if (savingOut) savingOut.textContent = format(result.saving)
            if (savingRow) savingRow.hidden = mode !== 'annual'
            if (periodOut)
                periodOut.textContent =
                    mode === 'annual'
                        ? 'Total anual (12 meses)'
                        : 'Total mensual'
        }

        input?.addEventListener('input', render)
        input?.addEventListener('change', render)
        for (const modeInput of modeInputs) {
            modeInput.addEventListener('change', render)
        }

        render()
    }
}

export {}
