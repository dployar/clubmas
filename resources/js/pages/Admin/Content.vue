<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

interface LandingSettings {
    contact_email: string;
    contact_phone: string;
    instagram: string;
    facebook: string;
    terms_url: string;
    privacy_url: string;
    faq_url: string;
    featured_benefit_id: number;
}

interface BenefitOption {
    id: number;
    title: string;
}

const props = defineProps<{
    settings: LandingSettings;
    benefits: BenefitOption[];
}>();

const form = useForm({
    contact_email: props.settings.contact_email,
    contact_phone: props.settings.contact_phone,
    instagram: props.settings.instagram,
    facebook: props.settings.facebook,
    terms_url: props.settings.terms_url,
    privacy_url: props.settings.privacy_url,
    faq_url: props.settings.faq_url,
    featured_benefit_id: props.settings.featured_benefit_id || '',
});

function submit() {
    form.put('/admin/contenido');
}
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-3xl space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <h1 class="text-2xl font-bold text-green-800">Contenido público</h1>
                <a href="/admin/solicitudes" class="text-sm text-green-800 hover:underline">Solicitudes comerciales</a>
            </div>

            <form class="grid gap-4 rounded-lg bg-white p-6 shadow sm:grid-cols-2" @submit.prevent="submit">
                <label class="block text-sm">
                    <span class="font-medium text-gray-700">Correo de contacto</span>
                    <input v-model="form.contact_email" type="email" class="mt-1 w-full rounded border-gray-300" />
                    <span v-if="form.errors.contact_email" class="text-red-600">{{ form.errors.contact_email }}</span>
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-gray-700">Teléfono de contacto</span>
                    <input v-model="form.contact_phone" type="text" class="mt-1 w-full rounded border-gray-300" />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-gray-700">Instagram (URL)</span>
                    <input v-model="form.instagram" type="text" class="mt-1 w-full rounded border-gray-300" />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-gray-700">Facebook (URL)</span>
                    <input v-model="form.facebook" type="text" class="mt-1 w-full rounded border-gray-300" />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-gray-700">Términos y condiciones (URL)</span>
                    <input v-model="form.terms_url" type="text" class="mt-1 w-full rounded border-gray-300" />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-gray-700">Política de privacidad (URL)</span>
                    <input v-model="form.privacy_url" type="text" class="mt-1 w-full rounded border-gray-300" />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-gray-700">Preguntas frecuentes (URL)</span>
                    <input v-model="form.faq_url" type="text" class="mt-1 w-full rounded border-gray-300" />
                </label>

                <label class="block text-sm">
                    <span class="font-medium text-gray-700">Beneficio destacado</span>
                    <select v-model="form.featured_benefit_id" class="mt-1 w-full rounded border-gray-300">
                        <option value="">Sin beneficio destacado</option>
                        <option v-for="benefit in benefits" :key="benefit.id" :value="benefit.id">{{ benefit.title }}</option>
                    </select>
                </label>

                <button type="submit" :disabled="form.processing"
                    class="rounded bg-green-800 px-5 py-3 font-medium text-white hover:bg-green-700 disabled:opacity-50 sm:col-span-2">
                    Guardar contenido
                </button>
            </form>
        </div>
    </main>
</template>
