type Mode = 'monthly' | 'annual'

const root = document.getElementById('pricing-calculator')

if (root) {
    const read = (key: string, fallback: number): number => {
        const value = Number(root.dataset[key])
        return Number.isFinite(value) && value >= 0 ? value : fallback
    }

    const minimum = read('minimum', 150_000)
    const included = read('included', 15)
    const extra = read('extra', 10_000)
    const discount = read('discount', 10)
    const vatRate = read('vat', 10)
    const minCollaborators = read('min', 1)
    const maxCollaborators = read('max', 1000)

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

    const formatter = new Intl.NumberFormat('es-PY', {
        maximumFractionDigits: 0,
    })
    const format = (value: number): string => `Gs. ${formatter.format(value)}`

    function calculate(
        collaborators: number,
        mode: Mode,
    ): { subtotal: number; vat: number; total: number; saving: number } {
        const monthly = minimum + Math.max(0, collaborators - included) * extra
        let subtotal = monthly
        let saving = 0

        if (mode === 'annual') {
            const gross = monthly * 12
            saving = Math.floor((gross * discount) / 100)
            subtotal = gross - saving
        }

        const vat = Math.round((subtotal * vatRate) / 100)
        return { subtotal, vat, total: subtotal + vat, saving }
    }

    function render(): void {
        const raw = Number(input?.value ?? minCollaborators)
        const collaborators = Math.min(
            maxCollaborators,
            Math.max(
                minCollaborators,
                Number.isFinite(raw) ? Math.trunc(raw) : minCollaborators,
            ),
        )
        if (input && input.value !== String(collaborators)) {
            input.value = String(collaborators)
        }

        const mode: Mode =
            modeInputs.find((element) => element.checked)?.value === 'annual'
                ? 'annual'
                : 'monthly'
        const result = calculate(collaborators, mode)

        if (subtotalOut) subtotalOut.textContent = format(result.subtotal)
        if (vatOut) vatOut.textContent = format(result.vat)
        if (totalOut) totalOut.textContent = format(result.total)
        if (savingOut) savingOut.textContent = format(result.saving)
        if (savingRow) savingRow.hidden = mode !== 'annual'
        if (periodOut)
            periodOut.textContent =
                mode === 'annual' ? 'Total anual (12 meses)' : 'Total mensual'
    }

    input?.addEventListener('input', render)
    input?.addEventListener('change', render)
    for (const modeInput of modeInputs) {
        modeInput.addEventListener('change', render)
    }

    render()
}

export {}
