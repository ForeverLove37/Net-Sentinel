<script setup lang="ts">
import { ref, onMounted, watch, nextTick } from 'vue'

type BgMode = 'fixed' | 'scroll'
type Resolution = '1080p' | '2k' | '4k'

interface BgSettings {
  mode: BgMode
  resolution: Resolution
  originalWidth: number
  originalHeight: number
}

const emit = defineEmits<{
  close: []
  logoChanged: [string]
  backgroundChanged: [string, BgSettings]
}>()

const logoFile = ref<File | null>(null)
const logoPreview = ref<string>('')
const backgroundFile = ref<File | null>(null)
const backgroundPreview = ref<string>('')
const bgSettings = ref<BgSettings>({
  mode: 'fixed',
  resolution: '1080p',
  originalWidth: 0,
  originalHeight: 0
})

// Cropper state
const showCropper = ref(false)
const cropperImage = ref<string>('')
const cropperCanvas = ref<HTMLCanvasElement | null>(null)
const cropArea = ref({ x: 0, y: 0, width: 0, height: 0 })
const isDragging = ref(false)
const dragStart = ref({ x: 0, y: 0 })
const imageNaturalSize = ref({ width: 0, height: 0 })
let cropperImg: HTMLImageElement | null = null

const resolutions: { key: Resolution; label: string; w: number; h: number }[] = [
  { key: '1080p', label: '1920 x 1080', w: 1920, h: 1080 },
  { key: '2k', label: '2560 x 1440', w: 2560, h: 1440 },
  { key: '4k', label: '3840 x 2160', w: 3840, h: 2160 }
]

function getTargetRes(): { w: number; h: number } {
  const r = resolutions.find(r => r.key === bgSettings.value.resolution) ?? resolutions[0]
  const ow = bgSettings.value.originalWidth
  const oh = bgSettings.value.originalHeight
  // If original image is smaller than target, use original
  if (ow > 0 && oh > 0 && (ow < r.w || oh < r.h)) {
    return { w: ow, h: oh }
  }
  return { w: r.w, h: r.h }
}

function handleLogoUpload(e: Event) {
  const target = e.target as HTMLInputElement
  if (target.files && target.files[0]) {
    logoFile.value = target.files[0]
    const reader = new FileReader()
    reader.onload = (ev) => {
      logoPreview.value = ev.target?.result as string
      localStorage.setItem('custom-logo', logoPreview.value)
      emit('logoChanged', logoPreview.value)
    }
    reader.readAsDataURL(logoFile.value)
  }
}

function handleBackgroundUpload(e: Event) {
  const target = e.target as HTMLInputElement
  if (target.files && target.files[0]) {
    backgroundFile.value = target.files[0]
    const reader = new FileReader()
    reader.onload = (ev) => {
      const dataUrl = ev.target?.result as string
      const img = new Image()
      img.onload = () => {
        const aspectRatio = img.width / img.height
        const target169 = 16 / 9
        const tolerance = 0.05

        bgSettings.value.originalWidth = img.width
        bgSettings.value.originalHeight = img.height

        if (aspectRatio <= target169 * (1 + tolerance)) {
          // Aspect ratio <= 16:9 (including tall images like 1:2)
          // Tall images → scroll mode, ~16:9 → fixed mode
          if (Math.abs(aspectRatio - target169) / target169 < tolerance) {
            bgSettings.value.mode = 'fixed'
          } else {
            bgSettings.value.mode = 'scroll'
          }
          processAndSaveBackground(img)
        } else {
          // Wider than 16:9 → need cropping
          cropperImage.value = dataUrl
          imageNaturalSize.value = { width: img.width, height: img.height }
          cropperImg = img
          initializeCropArea(img.width, img.height)
          showCropper.value = true
        }
      }
      img.src = dataUrl
    }
    reader.readAsDataURL(backgroundFile.value)
  }
}

function processAndSaveBackground(img: HTMLImageElement) {
  const res = getTargetRes()
  const canvas = document.createElement('canvas')

  if (bgSettings.value.mode === 'scroll') {
    // For scroll mode: scale width to target, keep aspect ratio
    const scale = Math.min(res.w / img.width, 1)
    canvas.width = Math.round(img.width * scale)
    canvas.height = Math.round(img.height * scale)
  } else {
    // For fixed mode: fit to target resolution
    canvas.width = res.w
    canvas.height = res.h
  }

  const ctx = canvas.getContext('2d')!
  ctx.drawImage(img, 0, 0, canvas.width, canvas.height)

  const quality = canvas.width > 2560 ? 0.85 : 0.9
  const dataUrl = canvas.toDataURL('image/jpeg', quality)
  backgroundPreview.value = dataUrl
  saveBgToStorage(dataUrl)
}

function saveBgToStorage(dataUrl: string) {
  localStorage.setItem('custom-background', dataUrl)
  localStorage.setItem('custom-bg-settings', JSON.stringify(bgSettings.value))
  emit('backgroundChanged', dataUrl, { ...bgSettings.value })
}

function onResolutionChange(res: Resolution) {
  bgSettings.value.resolution = res
  // Re-process if we have a background
  if (backgroundPreview.value && bgSettings.value.originalWidth > 0) {
    // Reload from original stored raw image or just update settings
    localStorage.setItem('custom-bg-settings', JSON.stringify(bgSettings.value))
    emit('backgroundChanged', backgroundPreview.value, { ...bgSettings.value })
  }
}

function initializeCropArea(imgWidth: number, imgHeight: number) {
  const targetRatio = 16 / 9
  let cropWidth = imgWidth
  let cropHeight = imgWidth / targetRatio

  if (cropHeight > imgHeight) {
    cropHeight = imgHeight
    cropWidth = imgHeight * targetRatio
  }

  cropArea.value = {
    x: (imgWidth - cropWidth) / 2,
    y: (imgHeight - cropHeight) / 2,
    width: cropWidth,
    height: cropHeight
  }
}

function drawCropperPreview() {
  const canvas = cropperCanvas.value
  if (!canvas || !cropperImg) return

  const ctx = canvas.getContext('2d')!
  ctx.clearRect(0, 0, canvas.width, canvas.height)
  ctx.drawImage(cropperImg, 0, 0)

  ctx.fillStyle = 'rgba(0, 0, 0, 0.5)'
  ctx.fillRect(0, 0, canvas.width, canvas.height)

  const c = cropArea.value
  ctx.clearRect(c.x, c.y, c.width, c.height)
  ctx.drawImage(cropperImg, c.x, c.y, c.width, c.height, c.x, c.y, c.width, c.height)

  ctx.strokeStyle = '#10b981'
  ctx.lineWidth = 3
  ctx.strokeRect(c.x, c.y, c.width, c.height)

  const hs = 12
  ctx.fillStyle = '#10b981'
  const corners = [
    [c.x, c.y], [c.x + c.width, c.y],
    [c.x, c.y + c.height], [c.x + c.width, c.y + c.height]
  ]
  corners.forEach(([cx, cy]) => {
    ctx.fillRect(cx - hs / 2, cy - hs / 2, hs, hs)
  })

  ctx.fillStyle = 'rgba(16, 185, 129, 0.9)'
  ctx.font = 'bold 14px sans-serif'
  ctx.fillText('16:9', c.x + 8, c.y + 20)
}

function startDrag(e: MouseEvent) {
  isDragging.value = true
  const canvas = cropperCanvas.value
  if (!canvas) return

  const rect = canvas.getBoundingClientRect()
  const scaleX = imageNaturalSize.value.width / rect.width
  const scaleY = imageNaturalSize.value.height / rect.height

  dragStart.value = {
    x: (e.clientX - rect.left) * scaleX - cropArea.value.x,
    y: (e.clientY - rect.top) * scaleY - cropArea.value.y
  }
}

function onDrag(e: MouseEvent) {
  if (!isDragging.value) return
  const canvas = cropperCanvas.value
  if (!canvas) return

  const rect = canvas.getBoundingClientRect()
  const scaleX = imageNaturalSize.value.width / rect.width
  const scaleY = imageNaturalSize.value.height / rect.height

  let newX = (e.clientX - rect.left) * scaleX - dragStart.value.x
  let newY = (e.clientY - rect.top) * scaleY - dragStart.value.y

  newX = Math.max(0, Math.min(newX, imageNaturalSize.value.width - cropArea.value.width))
  newY = Math.max(0, Math.min(newY, imageNaturalSize.value.height - cropArea.value.height))

  cropArea.value.x = newX
  cropArea.value.y = newY
  drawCropperPreview()
}

function stopDrag() {
  isDragging.value = false
}

function applyCrop() {
  if (!cropperImg) return
  bgSettings.value.mode = 'fixed'

  const res = getTargetRes()
  const canvas = document.createElement('canvas')
  canvas.width = res.w
  canvas.height = res.h
  const ctx = canvas.getContext('2d')!

  ctx.drawImage(
    cropperImg,
    cropArea.value.x, cropArea.value.y,
    cropArea.value.width, cropArea.value.height,
    0, 0, res.w, res.h
  )

  const quality = res.w > 2560 ? 0.85 : 0.9
  const croppedDataUrl = canvas.toDataURL('image/jpeg', quality)
  backgroundPreview.value = croppedDataUrl
  saveBgToStorage(croppedDataUrl)
  showCropper.value = false
  cropperImg = null
}

function cancelCrop() {
  showCropper.value = false
  cropperImage.value = ''
  backgroundFile.value = null
  cropperImg = null
}

function resetLogo() {
  logoFile.value = null
  logoPreview.value = ''
  localStorage.removeItem('custom-logo')
  emit('logoChanged', '')
}

function resetBackground() {
  backgroundFile.value = null
  backgroundPreview.value = ''
  bgSettings.value = { mode: 'fixed', resolution: '1080p', originalWidth: 0, originalHeight: 0 }
  localStorage.removeItem('custom-background')
  localStorage.removeItem('custom-bg-settings')
  emit('backgroundChanged', '', bgSettings.value)
}

onMounted(() => {
  const savedLogo = localStorage.getItem('custom-logo')
  if (savedLogo) {
    logoPreview.value = savedLogo
    emit('logoChanged', savedLogo)
  }

  const savedSettings = localStorage.getItem('custom-bg-settings')
  if (savedSettings) {
    try {
      bgSettings.value = JSON.parse(savedSettings)
    } catch (_) { /* ignore */ }
  }

  const savedBackground = localStorage.getItem('custom-background')
  if (savedBackground) {
    backgroundPreview.value = savedBackground
    emit('backgroundChanged', savedBackground, { ...bgSettings.value })
  }
})

watch(showCropper, async (val) => {
  if (val) {
    await nextTick()
    setTimeout(() => drawCropperPreview(), 50)
  }
})
</script>

<template>
  <div class="fixed inset-0 z-50 overflow-hidden">
    <div class="absolute inset-0 bg-black/50 backdrop-blur-sm transition-opacity" @click="emit('close')"></div>

    <div class="absolute inset-y-0 right-0 max-w-xl w-full bg-white dark:bg-gray-900 shadow-2xl flex flex-col transition-transform">
      <!-- Header -->
      <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-800 flex items-center justify-between">
        <h2 class="text-lg font-semibold">DIY Settings</h2>
        <button
          @click="emit('close')"
          class="p-2 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-800 transition-all duration-300"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
          </svg>
        </button>
      </div>

      <!-- Content -->
      <div class="flex-1 overflow-y-auto p-6 space-y-6">
        <!-- Logo Upload -->
        <div class="p-4 bg-gray-50 dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700">
          <h3 class="text-sm font-semibold mb-4 uppercase tracking-wide text-gray-500 dark:text-gray-400">
            Custom Logo
          </h3>
          <div class="space-y-4">
            <div v-if="logoPreview" class="flex items-center justify-center p-4 bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-700">
              <img :src="logoPreview" alt="Logo Preview" class="max-h-16 max-w-full object-contain" />
            </div>
            <div class="flex gap-2">
              <label class="flex-1 px-4 py-2 rounded-lg bg-emerald-500 hover:bg-emerald-600 text-white font-medium text-center cursor-pointer transition-all duration-300">
                <input type="file" accept="image/*" @change="handleLogoUpload" class="hidden" />
                {{ logoPreview ? 'Change Logo' : 'Upload Logo' }}
              </label>
              <button
                v-if="logoPreview"
                @click="resetLogo"
                class="px-4 py-2 rounded-lg border border-gray-300 dark:border-gray-600 hover:bg-gray-100 dark:hover:bg-gray-800 font-medium transition-all duration-300"
              >
                Reset
              </button>
            </div>
          </div>
        </div>

        <!-- Background Upload -->
        <div class="p-4 bg-gray-50 dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700">
          <h3 class="text-sm font-semibold mb-4 uppercase tracking-wide text-gray-500 dark:text-gray-400">
            Custom Background (DIY Mode)
          </h3>
          <div class="space-y-4">
            <div v-if="backgroundPreview" class="relative h-32 bg-white dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-700 overflow-hidden">
              <img :src="backgroundPreview" alt="Background Preview" class="w-full h-full object-cover" />
              <div class="absolute bottom-1 right-1 px-2 py-0.5 rounded bg-black/60 text-white text-xs">
                {{ bgSettings.mode === 'scroll' ? 'Scrollable' : 'Fixed' }}
                · {{ bgSettings.originalWidth }}x{{ bgSettings.originalHeight }}
              </div>
            </div>
            <div class="flex gap-2">
              <label class="flex-1 px-4 py-2 rounded-lg bg-emerald-500 hover:bg-emerald-600 text-white font-medium text-center cursor-pointer transition-all duration-300">
                <input type="file" accept="image/*" @change="handleBackgroundUpload" class="hidden" />
                {{ backgroundPreview ? 'Change Background' : 'Upload Background' }}
              </label>
              <button
                v-if="backgroundPreview"
                @click="resetBackground"
                class="px-4 py-2 rounded-lg border border-gray-300 dark:border-gray-600 hover:bg-gray-100 dark:hover:bg-gray-800 font-medium transition-all duration-300"
              >
                Reset
              </button>
            </div>

            <!-- Resolution Selector -->
            <div v-if="backgroundPreview">
              <p class="text-xs font-medium text-gray-500 dark:text-gray-400 mb-2">Display Resolution</p>
              <div class="flex gap-2">
                <button
                  v-for="r in resolutions"
                  :key="r.key"
                  @click="onResolutionChange(r.key)"
                  class="flex-1 px-3 py-2 rounded-lg text-xs font-medium border transition-all duration-300"
                  :class="bgSettings.resolution === r.key
                    ? 'bg-emerald-500 text-white border-emerald-500'
                    : 'border-gray-300 dark:border-gray-600 hover:bg-gray-100 dark:hover:bg-gray-700'"
                >
                  <div>{{ r.key.toUpperCase() }}</div>
                  <div class="text-[10px] opacity-70">{{ r.label }}</div>
                  <div v-if="bgSettings.originalWidth > 0 && (bgSettings.originalWidth < r.w || bgSettings.originalHeight < r.h)"
                    class="text-[10px] opacity-60 mt-0.5">
                    (use original)
                  </div>
                </button>
              </div>
            </div>

            <p class="text-xs text-gray-500 dark:text-gray-400">
              Tall images (aspect ratio &le; 16:9) will scroll with the page. Wider images will be cropped to 16:9.
            </p>
          </div>
        </div>

        <!-- Info -->
        <div class="p-4 bg-blue-50 dark:bg-blue-900/20 rounded-xl border border-blue-200 dark:border-blue-800">
          <div class="flex gap-3">
            <svg class="w-5 h-5 text-blue-500 flex-shrink-0 mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/>
            </svg>
            <div class="text-sm text-blue-700 dark:text-blue-300">
              <p class="font-medium mb-1">Tips:</p>
              <ul class="list-disc list-inside space-y-1 text-xs">
                <li>16:9 images → fixed background</li>
                <li>Tall images (e.g. 1:2) → scrollable background that moves with the page</li>
                <li>Wide images (> 16:9) → crop tool to select 16:9 area</li>
                <li>Resolution auto-downgrades if image is smaller than selected</li>
              </ul>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Cropper Modal -->
    <div v-if="showCropper" class="fixed inset-0 z-[60] flex items-center justify-center bg-black/80">
      <div class="bg-white dark:bg-gray-900 rounded-xl shadow-2xl max-w-4xl w-full mx-4 overflow-hidden">
        <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-800">
          <h3 class="text-lg font-semibold">Crop Background (16:9)</h3>
          <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">Drag the highlighted area to choose the region you want to keep</p>
        </div>

        <div class="p-6 flex justify-center">
          <canvas
            ref="cropperCanvas"
            class="border border-gray-300 dark:border-gray-600 rounded cursor-move"
            style="max-width: 100%; max-height: 60vh;"
            :width="imageNaturalSize.width"
            :height="imageNaturalSize.height"
            @mousedown="startDrag"
            @mousemove="onDrag"
            @mouseup="stopDrag"
            @mouseleave="stopDrag"
          ></canvas>
        </div>

        <div class="px-6 py-4 border-t border-gray-200 dark:border-gray-800 flex justify-end gap-2">
          <button
            @click="cancelCrop"
            class="px-4 py-2 rounded-lg border border-gray-300 dark:border-gray-600 hover:bg-gray-100 dark:hover:bg-gray-800 font-medium transition-all duration-300"
          >
            Cancel
          </button>
          <button
            @click="applyCrop"
            class="px-4 py-2 rounded-lg bg-emerald-500 hover:bg-emerald-600 text-white font-medium transition-all duration-300"
          >
            Apply Crop
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
