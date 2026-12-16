<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3'
import { ref } from 'vue'
import Avatar from './Avatar.vue'
import type { AvatarProps } from '../types/avatar'

const props = withDefaults(
    defineProps<{
        avatar?: AvatarProps | null
        uploadUrl: string
        deleteUrl?: string
        label?: string
    }>(),
    { label: 'Imagen de perfil' },
)

const form = useForm<{ avatar: File | null }>({ avatar: null })
const input = ref<HTMLInputElement | null>(null)

function pick(event: Event) {
    const element = event.target as HTMLInputElement
    form.avatar = element.files?.[0] ?? null
    if (!form.avatar) {
        return
    }

    form.post(props.uploadUrl, {
        forceFormData: true,
        preserveScroll: true,
        onFinish: () => {
            form.reset()
            if (input.value) {
                input.value.value = ''
            }
        },
    })
}

function remove() {
    router.delete(props.deleteUrl ?? props.uploadUrl, { preserveScroll: true })
}
</script>

<template>
    <section class="cm-card cm-card-body flex flex-col gap-4">
        <h2 class="cm-title-sm">{{ label }}</h2>
        <div class="flex flex-wrap items-center gap-5">
            <Avatar :avatar="props.avatar" size="lg" decorative />
            <div class="flex flex-col items-start gap-2">
                <label class="cm-btn cursor-pointer">
                    {{
                        props.avatar?.has_image
                            ? 'Cambiar imagen'
                            : 'Subir imagen'
                    }}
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
                    class="text-sm font-semibold text-danger hover:underline"
                    @click="remove"
                >
                    Quitar imagen
                </button>
                <p v-if="form.errors.avatar" class="text-sm text-danger">
                    {{ form.errors.avatar }}
                </p>
                <p class="text-xs text-muted-foreground">
                    JPEG, PNG o WebP de hasta 2 MB.
                </p>
            </div>
        </div>
    </section>
</template>
