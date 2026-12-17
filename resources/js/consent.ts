type ConsentRecord = {
    analytics: boolean
    decidedAt: string
    policyVersion: string
    schemaVersion: number
}

type Gtag = (...args: unknown[]) => void

declare global {
    interface Window {
        dataLayer?: unknown[]
        gtag?: Gtag
        __nonifyAnalyticsOff?: boolean
    }
}

const STORAGE_KEY = 'nonify_consent'
const POLICY_VERSION = '0.2'
const SCHEMA_VERSION = 1
// Plazo propuesto: pendiente de aprobación del propietario y revisión jurídica.
const VALIDITY_DAYS = 365

const root = document.getElementById('nonify-consent')
const banner = document.getElementById('consent-banner')
const dialog = document.getElementById(
    'consent-dialog',
) as HTMLDialogElement | null
const analyticsInput = document.getElementById(
    'consent-analytics',
) as HTMLInputElement | null
const status = document.getElementById('consent-status')

const gaId = root?.dataset.ga4Id ?? ''
const gaEnabled = root?.dataset.ga4Enabled === 'true' && gaId !== ''

function readConsent(): ConsentRecord | null {
    try {
        const raw = window.localStorage.getItem(STORAGE_KEY)
        if (!raw) return null
        const parsed = JSON.parse(raw) as Partial<ConsentRecord>
        if (
            parsed.schemaVersion !== SCHEMA_VERSION ||
            parsed.policyVersion !== POLICY_VERSION ||
            typeof parsed.analytics !== 'boolean' ||
            typeof parsed.decidedAt !== 'string'
        ) {
            return null
        }
        const ageDays = (Date.now() - Date.parse(parsed.decidedAt)) / 86_400_000
        if (!Number.isFinite(ageDays) || ageDays > VALIDITY_DAYS) return null
        return parsed as ConsentRecord
    } catch {
        return null
    }
}

function saveConsent(analytics: boolean): ConsentRecord {
    const record: ConsentRecord = {
        analytics,
        decidedAt: new Date().toISOString(),
        policyVersion: POLICY_VERSION,
        schemaVersion: SCHEMA_VERSION,
    }
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(record))
    return record
}

function clearConsent(): void {
    window.localStorage.removeItem(STORAGE_KEY)
}

function ensureGtag(): Gtag {
    window.dataLayer = window.dataLayer ?? []
    if (!window.gtag) {
        window.gtag = (...args: unknown[]) => {
            window.dataLayer?.push(args)
        }
    }
    return window.gtag
}

function applyConsentModeDefault(): void {
    ensureGtag()('consent', 'default', {
        ad_storage: 'denied',
        ad_user_data: 'denied',
        ad_personalization: 'denied',
        analytics_storage: 'denied',
    })
}

function loadAnalytics(): void {
    if (!gaEnabled) return

    window.__nonifyAnalyticsOff = false
    applyConsentModeDefault()
    const gtag = ensureGtag()
    gtag('consent', 'update', {
        ad_storage: 'denied',
        ad_user_data: 'denied',
        ad_personalization: 'denied',
        analytics_storage: 'granted',
    })

    if (!document.querySelector('script[data-nonify-ga4]')) {
        const script = document.createElement('script')
        script.async = true
        script.dataset.nonifyGa4 = 'true'
        script.src = `https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(gaId)}`
        document.head.appendChild(script)
    }

    gtag('js', new Date())
    gtag('config', gaId, {
        anonymize_ip: true,
        allow_google_signals: false,
        allow_ad_personalization_signals: false,
    })
}

function deleteAnalyticsCookies(): void {
    const domain = location.hostname.split('.').slice(-2).join('.')
    for (const part of document.cookie.split(';')) {
        const name = part.split('=')[0]?.trim()
        if (!name) continue
        if (name === '_ga' || name === '_gid' || name.startsWith('_ga_')) {
            document.cookie = `${name}=; Max-Age=0; path=/`
            document.cookie = `${name}=; Max-Age=0; path=/; domain=.${domain}`
        }
    }
}

function disableAnalytics(): void {
    window.__nonifyAnalyticsOff = true
    window.gtag?.('consent', 'update', {
        ad_storage: 'denied',
        ad_user_data: 'denied',
        ad_personalization: 'denied',
        analytics_storage: 'denied',
    })
    document
        .querySelectorAll('script[data-nonify-ga4]')
        .forEach((script) => script.remove())
    deleteAnalyticsCookies()
}

function track(name: string): void {
    if (!name || !gaEnabled || window.__nonifyAnalyticsOff) return
    if (!readConsent()?.analytics) return
    window.gtag?.('event', name)
}

function showBanner(): void {
    if (banner) banner.hidden = false
}

function hideBanner(): void {
    if (banner) banner.hidden = true
}

function setStatus(message: string): void {
    if (status) status.textContent = message
}

function openPreferences(): void {
    if (!dialog) return
    if (analyticsInput) {
        analyticsInput.checked = readConsent()?.analytics ?? false
        analyticsInput.disabled = !gaEnabled
    }
    dialog.showModal()
}

function closePreferences(): void {
    dialog?.close()
}

function handleAction(action: string): void {
    switch (action) {
        case 'accept':
            saveConsent(true)
            loadAnalytics()
            hideBanner()
            setStatus('Analítica aceptada.')
            closePreferences()
            break
        case 'reject':
            saveConsent(false)
            disableAnalytics()
            hideBanner()
            setStatus('Analítica rechazada.')
            closePreferences()
            break
        case 'save': {
            const allowed = gaEnabled && analyticsInput?.checked === true
            saveConsent(allowed)
            if (allowed) loadAnalytics()
            else disableAnalytics()
            hideBanner()
            setStatus(allowed ? 'Analítica aceptada.' : 'Analítica rechazada.')
            closePreferences()
            break
        }
        case 'revoke':
            clearConsent()
            disableAnalytics()
            showBanner()
            setStatus('Consentimiento revocado.')
            closePreferences()
            break
        case 'open':
            openPreferences()
            break
        case 'close':
            closePreferences()
            break
    }
}

document.addEventListener('click', (event) => {
    const actionElement = (
        event.target as Element | null
    )?.closest<HTMLElement>('[data-consent-action]')
    if (actionElement?.dataset.consentAction) {
        handleAction(actionElement.dataset.consentAction)
    }

    const eventElement = (event.target as Element | null)?.closest<HTMLElement>(
        '[data-analytics-event]',
    )
    if (eventElement?.dataset.analyticsEvent) {
        track(eventElement.dataset.analyticsEvent)
    }
})

function init(): void {
    const record = readConsent()
    if (record?.analytics) loadAnalytics()
    if (!record && gaEnabled) showBanner()

    const success = document.querySelector<HTMLElement>(
        '[data-analytics-success]',
    )
    if (success?.dataset.analyticsSuccess)
        track(success.dataset.analyticsSuccess)
}

init()

export {}
