<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { router, useForm } from '@inertiajs/vue3'
import { ref } from 'vue'

interface Category {
    id: number
    name: string
    slug: string
    sort_order: number
}

defineProps<{
    categories: Category[]
}>()

const createForm = useForm({ name: '', slug: '', sort_order: 0 })
const editing = ref<Category | null>(null)
const editForm = useForm({ name: '', slug: '', sort_order: 0 })

function create() {
    createForm.post('/admin/categories', {
        preserveScroll: true,
        onSuccess: () => createForm.reset(),
    })
}

function startEdit(category: Category) {
    editing.value = category
    editForm.name = category.name
    editForm.slug = category.slug
    editForm.sort_order = category.sort_order
}

function update() {
    if (!editing.value) return
    editForm.put(`/admin/categories/${editing.value.id}`, {
        preserveScroll: true,
        onSuccess: () => (editing.value = null),
    })
}

function destroy(category: Category) {
    if (confirm(`¿Eliminar la categoría ${category.name}?`)) {
        router.delete(`/admin/categories/${category.id}`, {
            preserveScroll: true,
        })
    }
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <main class="min-h-screen bg-surface py-8 px-4 sm:px-6 lg:px-8">
        <div class="max-w-3xl mx-auto space-y-6">
            <h1 class="text-2xl font-bold text-primary">Categorías</h1>

            <section class="bg-surface shadow rounded-lg p-6">
                <h2 class="text-lg font-semibold text-foreground">
                    Nueva categoría
                </h2>
                <form
                    class="mt-3 grid grid-cols-1 sm:grid-cols-4 gap-3"
                    @submit.prevent="create"
                >
                    <input
                        v-model="createForm.name"
                        type="text"
                        placeholder="Nombre"
                        required
                        class="sm:col-span-2 rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                    />
                    <input
                        v-model="createForm.slug"
                        type="text"
                        placeholder="slug"
                        required
                        class="rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                    />
                    <input
                        v-model.number="createForm.sort_order"
                        type="number"
                        min="0"
                        placeholder="Orden"
                        class="rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                    />
                    <p
                        v-if="createForm.errors.name"
                        class="sm:col-span-4 text-sm text-danger"
                    >
                        {{ createForm.errors.name }}
                    </p>
                    <button
                        type="submit"
                        :disabled="createForm.processing"
                        class="sm:col-span-4 justify-self-start bg-primary hover:bg-primary-hover disabled:opacity-50 text-primary-foreground px-4 py-2 rounded"
                    >
                        Crear
                    </button>
                </form>
            </section>

            <section class="bg-surface shadow rounded-lg p-6">
                <ul class="divide-y divide-border text-sm">
                    <li
                        v-for="category in categories"
                        :key="category.id"
                        class="py-3"
                    >
                        <div
                            v-if="editing && editing.id === category.id"
                            class="flex flex-wrap items-center gap-2"
                        >
                            <input
                                v-model="editForm.name"
                                type="text"
                                class="rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                            />
                            <input
                                v-model="editForm.slug"
                                type="text"
                                class="rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                            />
                            <input
                                v-model.number="editForm.sort_order"
                                type="number"
                                min="0"
                                class="w-20 rounded border-border-interactive focus:border-focus-ring focus:ring-focus-ring"
                            />
                            <button
                                type="button"
                                class="text-primary hover:underline"
                                @click="update"
                            >
                                Guardar
                            </button>
                            <button
                                type="button"
                                class="text-muted-foreground hover:underline"
                                @click="editing = null"
                            >
                                Cancelar
                            </button>
                        </div>
                        <div v-else class="flex items-center justify-between">
                            <span
                                >{{ category.sort_order }}. {{ category.name }}
                                <span class="text-muted-foreground"
                                    >({{ category.slug }})</span
                                ></span
                            >
                            <span class="space-x-3">
                                <button
                                    type="button"
                                    class="text-primary hover:underline"
                                    @click="startEdit(category)"
                                >
                                    Editar
                                </button>
                                <button
                                    type="button"
                                    class="text-danger hover:underline"
                                    @click="destroy(category)"
                                >
                                    Eliminar
                                </button>
                            </span>
                        </div>
                    </li>
                    <li
                        v-if="categories.length === 0"
                        class="py-3 text-muted-foreground"
                    >
                        Sin categorías.
                    </li>
                </ul>
            </section>
        </div>
    </main>
</template>
