<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3'
import { computed, onBeforeUnmount, ref } from 'vue'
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

const MAX_BYTES = 2 * 1024 * 1024
const ALLOWED = ['image/jpeg', 'image/png', 'image/webp']

const form = useForm<{ avatar: File | null }>({ avatar: null })
const input = ref<HTMLInputElement | null>(null)
const selectedFile = ref<File | null>(null)
const previewUrl = ref<string | null>(null)
const uploading = ref(false)
const deleting = ref(false)
const errorMessage = ref('')
const confirmDelete = ref(false)
const statusMessage = ref('')

const busy = computed(() => uploading.value || deleting.value)
const hasImage = computed(() => Boolean(props.avatar?.has_image))

function revokePreview() {
    if (previewUrl.value) {
        URL.revokeObjectURL(previewUrl.value)
        previewUrl.value = null
    }
}

function resetInput() {
    if (input.value) {
        input.value.value = ''
    }
}

function clearSelection() {
    revokePreview()
    selectedFile.value = null
    form.avatar = null
    resetInput()
}

function pick(event: Event) {
    const element = event.target as HTMLInputElement
    const file = element.files?.[0] ?? null
    errorMessage.value = ''
    statusMessage.value = ''
    confirmDelete.value = false

    if (!file) {
        return
    }
    if (!ALLOWED.includes(file.type)) {
        errorMessage.value = 'La imagen debe ser JPEG, PNG o WebP.'
        clearSelection()
        return
    }
    if (file.size > MAX_BYTES) {
        errorMessage.value = 'La imagen supera el límite de 2 MB.'
        clearSelection()
        return
    }

    revokePreview()
    selectedFile.value = file
    previewUrl.value = URL.createObjectURL(file)
    upload()
}

function upload() {
    if (!selectedFile.value || uploading.value) {
        return
    }
    uploading.value = true
    errorMessage.value = ''
    statusMessage.value = 'Subiendo imagen…'
    form.avatar = selectedFile.value
    form.post(props.uploadUrl, {
        forceFormData: true,
        preserveScroll: true,
        onSuccess: () => {
            statusMessage.value = 'Imagen actualizada.'
            clearSelection()
        },
        onError: (errors) => {
            errorMessage.value =
                errors.avatar ??
                'No se pudo guardar la imagen. Revisá el archivo e intentá de nuevo.'
            statusMessage.value = ''
        },
        onFinish: () => {
            uploading.value = false
        },
    })
}

function retry() {
    if (uploading.value || !selectedFile.value) {
        return
    }
    // Limpia el error previo del formulario e intenta nuevamente el archivo.
    form.clearErrors()
    upload()
}

function requestRemove() {
    errorMessage.value = ''
    statusMessage.value = ''
    confirmDelete.value = true
}

function cancelRemove() {
    confirmDelete.value = false
}

function remove() {
    if (deleting.value || !hasImage.value) {
        return
    }
    confirmDelete.value = false
    deleting.value = true
    errorMessage.value = ''
    statusMessage.value = 'Quitando imagen…'
    router.delete(props.deleteUrl ?? props.uploadUrl, {
        preserveScroll: true,
        onSuccess: () => {
            statusMessage.value = 'Imagen eliminada.'
            clearSelection()
        },
        onError: () => {
            errorMessage.value =
                'No se pudo quitar la imagen. Intentá de nuevo.'
            statusMessage.value = ''
        },
        onFinish: () => {
            deleting.value = false
        },
    })
}

onBeforeUnmount(revokePreview)
</script>

<template>
    <section class="cm-card cm-card-body flex flex-col gap-4">
        <h2 class="cm-title-sm">{{ label }}</h2>
        <div class="flex flex-wrap items-center gap-5">
            <Avatar
                :avatar="props.avatar"
                :preview-url="previewUrl"
                size="lg"
                decorative
            />
            <div class="flex min-w-0 flex-1 flex-col items-start gap-2">
                <label
                    class="cm-btn cursor-pointer focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-primary"
                    :class="{ 'pointer-events-none opacity-60': busy }"
                >
                    {{
                        uploading
                            ? 'Subiendo…'
                            : props.avatar?.has_image
                              ? 'Cambiar imagen'
                              : 'Subir imagen'
                    }}
                    <input
                        ref="input"
                        type="file"
                        accept="image/jpeg,image/png,image/webp"
                        class="sr-only"
                        :disabled="busy"
                        aria-label="Seleccionar imagen de avatar"
                        @change="pick"
                    />
                </label>

                <button
                    v-if="hasImage && !confirmDelete"
                    type="button"
                    class="inline-flex min-h-11 items-center text-sm font-semibold text-danger hover:underline disabled:opacity-60"
                    :disabled="busy"
                    @click="requestRemove"
                >
                    Quitar imagen
                </button>

                <div
                    v-if="confirmDelete"
                    class="flex flex-wrap items-center gap-3 rounded-xl border border-border p-3"
                    role="group"
                    aria-label="Confirmar eliminación de imagen"
                >
                    <span class="text-sm text-foreground"
                        >¿Quitar la imagen actual?</span
                    >
                    <button
                        type="button"
                        class="inline-flex min-h-11 items-center rounded-full bg-danger px-4 text-sm font-semibold text-primary-foreground disabled:opacity-60"
                        :disabled="busy"
                        @click="remove"
                    >
                        Confirmar
                    </button>
                    <button
                        type="button"
                        class="inline-flex min-h-11 items-center rounded-full border border-border-interactive px-4 text-sm font-semibold text-foreground disabled:opacity-60"
                        :disabled="busy"
                        @click="cancelRemove"
                    >
                        Cancelar
                    </button>
                </div>

                <button
                    v-if="errorMessage && selectedFile && !uploading"
                    type="button"
                    class="inline-flex min-h-11 items-center rounded-full border border-border-interactive px-4 text-sm font-semibold text-foreground"
                    @click="retry"
                >
                    Reintentar
                </button>

                <p v-if="errorMessage" class="text-sm text-danger" role="alert">
                    {{ errorMessage }}
                </p>
                <p
                    v-else-if="statusMessage"
                    class="text-sm text-muted-foreground"
                    role="status"
                    aria-live="polite"
                >
                    {{ statusMessage }}
                </p>
                <p class="text-xs text-muted-foreground">
                    JPEG, PNG o WebP de hasta 2 MB. Si no hay imagen se muestran
                    las iniciales.
                </p>
            </div>
        </div>
    </section>
</template>
