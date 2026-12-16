<script setup lang="ts">
import jsQR from 'jsqr'
import { onBeforeUnmount, ref } from 'vue'

interface DetectedBarcode {
    rawValue: string
}

interface BarcodeDetectorInstance {
    detect(source: CanvasImageSource): Promise<DetectedBarcode[]>
}

type BarcodeDetectorConstructor = new (options?: {
    formats?: string[]
}) => BarcodeDetectorInstance

const emit = defineEmits<{ detected: [raw: string] }>()

const video = ref<HTMLVideoElement | null>(null)
const canvas = ref<HTMLCanvasElement | null>(null)
const scanning = ref(false)
const message = ref('')

let stream: MediaStream | null = null
let frame = 0

function detectorConstructor(): BarcodeDetectorConstructor | null {
    const browser = window as unknown as {
        BarcodeDetector?: BarcodeDetectorConstructor
    }

    return browser.BarcodeDetector ?? null
}

async function start() {
    if (!navigator.mediaDevices?.getUserMedia) {
        message.value =
            'Este dispositivo no tiene cámara disponible. Ingresá el código manualmente.'
        return
    }

    try {
        stream = await navigator.mediaDevices.getUserMedia({
            video: { facingMode: 'environment' },
        })
    } catch {
        message.value =
            'No pudimos abrir la cámara. Revisá los permisos o ingresá el código manualmente.'
        return
    }

    if (video.value) {
        video.value.srcObject = stream
        await video.value.play()
    }

    scanning.value = true
    message.value = ''

    const Detector = detectorConstructor()
    const detector = Detector ? new Detector({ formats: ['qr_code'] }) : null

    const tick = async () => {
        if (!scanning.value) {
            return
        }

        const element = video.value
        const surface = canvas.value
        const context = surface?.getContext('2d', { willReadFrequently: true })

        if (element && surface && context && element.readyState === 4) {
            surface.width = element.videoWidth
            surface.height = element.videoHeight
            context.drawImage(element, 0, 0, surface.width, surface.height)

            let raw = ''
            if (detector) {
                const codes = await detector.detect(surface)
                raw = codes[0]?.rawValue ?? ''
            } else {
                const image = context.getImageData(
                    0,
                    0,
                    surface.width,
                    surface.height,
                )
                raw =
                    jsQR(image.data, surface.width, surface.height)?.data ?? ''
            }

            if (raw) {
                emit('detected', raw)
                stop()
                return
            }
        }

        frame = requestAnimationFrame(() => {
            void tick()
        })
    }

    frame = requestAnimationFrame(() => {
        void tick()
    })
}

function stop() {
    scanning.value = false
    cancelAnimationFrame(frame)
    stream?.getTracks().forEach((track) => track.stop())
    stream = null
}

onBeforeUnmount(stop)

defineExpose({ start, stop })
</script>

<template>
    <section class="cm-card cm-card-body flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="cm-title-sm">Escanear QR</h2>
            <button
                v-if="!scanning"
                type="button"
                class="cm-btn cm-btn-sm"
                @click="start"
            >
                Abrir cámara
            </button>
            <button
                v-else
                type="button"
                class="cm-btn cm-btn-sm cm-btn-outline"
                @click="stop"
            >
                Detener
            </button>
        </div>

        <video
            v-show="scanning"
            ref="video"
            class="w-full rounded-xl bg-black"
            playsinline
            muted
        />
        <canvas ref="canvas" class="hidden" />

        <p v-if="message" class="text-sm text-warning">{{ message }}</p>
        <p v-else class="text-sm text-muted-foreground">
            Apuntá la cámara al QR del empleado o ingresá el código manualmente.
        </p>
    </section>
</template>
