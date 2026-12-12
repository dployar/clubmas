<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { ref } from 'vue';
import Avatar from './Avatar.vue';
import type { AvatarProps } from '../types/avatar';

const props = withDefaults(
    defineProps<{
        avatar?: AvatarProps | null;
        uploadUrl: string;
        deleteUrl?: string;
        label?: string;
    }>(),
    { label: 'Imagen de perfil' },
);

const form = useForm<{ avatar: File | null }>({ avatar: null });
const input = ref<HTMLInputElement | null>(null);

function pick(event: Event) {
    const element = event.target as HTMLInputElement;
    form.avatar = element.files?.[0] ?? null;
    if (!form.avatar) {
        return;
    }

    form.post(props.uploadUrl, {
        forceFormData: true,
        preserveScroll: true,
        onFinish: () => {
            form.reset();
            if (input.value) {
                input.value.value = '';
            }
        },
    });
}

function remove() {
    router.delete(props.deleteUrl ?? props.uploadUrl, { preserveScroll: true });
}
</script>

<template>
    <section class="rounded-lg bg-white p-6 shadow">
        <h2 class="text-lg font-semibold text-gray-900">{{ label }}</h2>
        <div class="mt-4 flex flex-wrap items-center gap-4">
            <Avatar :avatar="props.avatar" size="lg" decorative />
            <div class="space-y-2">
                <label class="inline-block cursor-pointer rounded bg-green-800 px-4 py-2 text-sm text-white hover:bg-green-700">
                    {{ props.avatar?.has_image ? 'Cambiar imagen' : 'Subir imagen' }}
                    <input
                        ref="input"
                        type="file"
                        accept="image/jpeg,image/png,image/webp"
                        class="sr-only"
                        @change="pick"
                    />
                </label>
                <button
                    v-if="props.avatar?.has_image"
                    type="button"
                    class="block text-sm text-red-700 hover:underline"
                    @click="remove"
                >
                    Quitar imagen
                </button>
                <p v-if="form.errors.avatar" class="text-sm text-red-600">{{ form.errors.avatar }}</p>
                <p class="text-xs text-gray-500">JPEG, PNG o WebP de hasta 2 MB.</p>
            </div>
        </div>
    </section>
</template>
