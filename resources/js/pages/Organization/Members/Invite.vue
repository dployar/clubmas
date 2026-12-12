<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue';
import { useForm } from '@inertiajs/vue3';

interface BenefitProgram {
    id: number;
    kind: string;
    name: string;
}

interface Invitation {
    id: number;
    email: string;
    expires_at: string;
    accepted_at: string | null;
}

defineProps<{
    organization: { trade_name: string };
    programs: BenefitProgram[];
    invitations: Invitation[];
}>();

const form = useForm({
    email: '',
    benefit_program_id: '',
});

function submit() {
    form.post('/organization/invitations');
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-3xl mx-auto space-y-4">
            <h1 class="text-2xl font-bold text-green-800">Invitar beneficiario</h1>
            <p class="text-sm text-gray-600">{{ organization.trade_name }}</p>

            <form class="space-y-4 rounded-lg bg-white p-6 shadow" @submit.prevent="submit">
                <div>
                    <label for="email" class="block text-sm font-medium text-gray-700">Correo electrónico</label>
                    <input id="email" v-model="form.email" type="email" required
                        class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700" />
                    <p v-if="form.errors.email" class="mt-1 text-sm text-red-600">{{ form.errors.email }}</p>
                </div>

                <div>
                    <label for="program" class="block text-sm font-medium text-gray-700">Programa de beneficios</label>
                    <select id="program" v-model="form.benefit_program_id" required
                        class="mt-1 block w-full rounded border-gray-300 focus:border-green-700 focus:ring-green-700">
                        <option value="" disabled>Seleccioná un programa</option>
                        <option v-for="program in programs" :key="program.id" :value="program.id">{{ program.name }}</option>
                    </select>
                    <p v-if="form.errors.benefit_program_id" class="mt-1 text-sm text-red-600">{{ form.errors.benefit_program_id }}</p>
                </div>

                <button type="submit" :disabled="form.processing"
                    class="rounded bg-green-800 px-4 py-2 text-white hover:bg-green-700 disabled:opacity-50">
                    Enviar invitación
                </button>
            </form>

            <section v-if="invitations.length" class="overflow-hidden rounded-lg bg-white shadow">
                <h2 class="border-b px-4 py-3 text-lg font-semibold text-gray-900">Invitaciones emitidas</h2>
                <table class="min-w-full divide-y divide-gray-200 text-sm">
                    <thead class="bg-gray-50 text-left text-gray-600">
                        <tr>
                            <th class="px-4 py-3">Correo</th>
                            <th class="px-4 py-3">Vence</th>
                            <th class="px-4 py-3">Estado</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        <tr v-for="invitation in invitations" :key="invitation.id">
                            <td class="px-4 py-3">{{ invitation.email }}</td>
                            <td class="px-4 py-3 text-gray-600">{{ new Date(invitation.expires_at).toLocaleDateString('es-PY') }}</td>
                            <td class="px-4 py-3">
                                <span :class="invitation.accepted_at ? 'text-green-700' : 'text-amber-600'">
                                    {{ invitation.accepted_at ? 'Aceptada' : 'Pendiente' }}
                                </span>
                            </td>
                        </tr>
                    </tbody>
                </table>
            </section>
        </div>
    </main>
</template>
