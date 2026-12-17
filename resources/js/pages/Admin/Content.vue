<script setup lang="ts">
import { useForm } from '@inertiajs/vue3'
import PortalLayout from '../../layouts/PortalLayout.vue'

interface LandingSettings {
    contact_email: string
    contact_phone: string
    instagram: string
    facebook: string
    terms_url: string
    privacy_url: string
    faq_url: string
    featured_benefit_id: number
    verified_profiles: string[]
    published_pages: string[]
}

interface BenefitOption {
    id: number
    title: string
}

const props = defineProps<{
    settings: LandingSettings
    benefits: BenefitOption[]
}>()

const form = useForm({
    contact_email: props.settings.contact_email,
    contact_phone: props.settings.contact_phone,
    instagram: props.settings.instagram,
    facebook: props.settings.facebook,
    terms_url: props.settings.terms_url,
    privacy_url: props.settings.privacy_url,
    faq_url: props.settings.faq_url,
    featured_benefit_id: props.settings.featured_benefit_id || '',
    verified_profiles: (props.settings.verified_profiles ?? []).join(', '),
    published_pages: (props.settings.published_pages ?? []).join(', '),
})

function submit(): void {
    form.put('/admin/content')
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <header class="cm-page-header">
        <div>
            <h1 class="cm-title">Contenido público</h1>
            <p class="cm-subtitle">
                Datos de contacto, redes y enlaces que se muestran en la landing
            </p>
        </div>
        <a href="/admin/leads" class="cm-btn cm-btn-outline"
            >Solicitudes comerciales</a
        >
    </header>

    <form class="cm-card cm-card-body" @submit.prevent="submit">
        <div
            class="cm-grid"
            style="grid-template-columns: repeat(auto-fit, minmax(260px, 1fr))"
        >
            <label>
                <span class="cm-label">Correo de contacto</span>
                <input
                    v-model="form.contact_email"
                    type="email"
                    class="cm-input"
                />
                <span
                    v-if="form.errors.contact_email"
                    class="cm-muted"
                    style="color: var(--color-danger)"
                    >{{ form.errors.contact_email }}</span
                >
            </label>

            <label>
                <span class="cm-label">Teléfono de contacto</span>
                <input
                    v-model="form.contact_phone"
                    type="text"
                    class="cm-input"
                />
            </label>

            <label>
                <span class="cm-label">Instagram (URL)</span>
                <input v-model="form.instagram" type="text" class="cm-input" />
            </label>

            <label>
                <span class="cm-label">Facebook (URL)</span>
                <input v-model="form.facebook" type="text" class="cm-input" />
            </label>

            <label>
                <span class="cm-label">Términos y condiciones (URL)</span>
                <input v-model="form.terms_url" type="text" class="cm-input" />
            </label>

            <label>
                <span class="cm-label">Política de privacidad (URL)</span>
                <input
                    v-model="form.privacy_url"
                    type="text"
                    class="cm-input"
                />
            </label>

            <label>
                <span class="cm-label">Preguntas frecuentes (URL)</span>
                <input v-model="form.faq_url" type="text" class="cm-input" />
            </label>

            <label>
                <span class="cm-label">Beneficio destacado</span>
                <select v-model="form.featured_benefit_id" class="cm-input">
                    <option value="">Sin beneficio destacado</option>
                    <option
                        v-for="benefit in benefits"
                        :key="benefit.id"
                        :value="benefit.id"
                    >
                        {{ benefit.title }}
                    </option>
                </select>
            </label>

            <label>
                <span class="cm-label">Perfiles oficiales verificados</span>
                <input
                    v-model="form.verified_profiles"
                    type="text"
                    class="cm-input"
                    placeholder="https://..., https://..."
                />
                <span class="cm-muted"
                    >Solo URLs verificadas; se usan en sameAs. Vacío = no se
                    declara ninguno.</span
                >
            </label>

            <label>
                <span class="cm-label">Páginas publicadas</span>
                <input
                    v-model="form.published_pages"
                    type="text"
                    class="cm-input"
                    placeholder="privacy, terms, commercial, resources"
                />
                <span class="cm-muted"
                    >Publica contenido ya aprobado. No aprueba textos
                    legales.</span
                >
            </label>
        </div>

        <div style="margin-top: 22px">
            <button type="submit" :disabled="form.processing" class="cm-btn">
                Guardar contenido
            </button>
        </div>
    </form>
</template>
