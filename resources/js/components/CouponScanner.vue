<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue';

interface DetectedBarcode {
    rawValue: string;
}

interface BarcodeDetectorInstance {
    detect(source: CanvasImageSource): Promise<DetectedBarcode[]>;
}

type BarcodeDetectorConstructor = new (options?: { formats?: string[] }) => BarcodeDetectorInstance;

const emit = defineEmits<{ detected: [code: string] }>();

const video = ref<HTMLVideoElement | null>(null);
const canvas = ref<HTMLCanvasElement | null>(null);
const scanning = ref(false);
const message = ref('');

let stream: MediaStream | null = null;
let frame = 0;

function detectorConstructor(): BarcodeDetectorConstructor | null {
    const browser = window as unknown as { BarcodeDetector?: BarcodeDetectorConstructor };
    return browser.BarcodeDetector ?? null;
}

async function start() {
    const Detector = detectorConstructor();
    if (!Detector) {
        message.value = 'Tu navegador no soporta lectura de QR; ingresá el código manualmente.';
        return;
    }
    if (!navigator.mediaDevices?.getUserMedia) {
        message.value = 'No hay acceso a la cámara; ingresá el código manualmente.';
        return;
    }

    stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' } });
    if (video.value) {
        video.value.srcObject = stream;
        await video.value.play();
    }

    scanning.value = true;
    message.value = '';
    const detector = new Detector({ formats: ['qr_code'] });

    const tick = async () => {
        if (!scanning.value) {
            return;
        }
        const element = video.value;
        const surface = canvas.value;
        const context = surface?.getContext('2d');
        if (element && surface && context && element.readyState === 4) {
            surface.width = element.videoWidth;
            surface.height = element.videoHeight;
            context.drawImage(element, 0, 0, surface.width, surface.height);

            const codes = await detector.detect(surface);
            if (codes.length > 0) {
                emit('detected', codes[0].rawValue);
                stop();
                return;
            }
        }
        frame = requestAnimationFrame(() => {
            void tick();
        });
    };

    frame = requestAnimationFrame(() => {
        void tick();
    });
}

function stop() {
    scanning.value = false;
    cancelAnimationFrame(frame);
    stream?.getTracks().forEach((track) => track.stop());
    stream = null;
}

onBeforeUnmount(stop);

defineExpose({ start, stop });
</script>

<template>
    <div class="space-y-3 rounded-lg border bg-white p-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="font-semibold text-gray-900">Escanear QR</h2>
            <button v-if="!scanning" type="button" class="rounded bg-green-800 px-3 py-1 text-sm text-white hover:bg-green-700" @click="start">
                Abrir cámara
            </button>
            <button v-else type="button" class="rounded border px-3 py-1 text-sm text-gray-700" @click="stop">Detener</button>
        </div>

        <video v-show="scanning" ref="video" class="w-full rounded bg-black" playsinline muted />
        <canvas ref="canvas" class="hidden" />

        <p v-if="message" class="text-sm text-amber-700">{{ message }}</p>
    </div>
</template>
