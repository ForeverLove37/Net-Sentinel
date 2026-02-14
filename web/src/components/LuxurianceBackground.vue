<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'

const canvasRef = ref<HTMLCanvasElement | null>(null)

interface Particle {
  x: number
  y: number
  vx: number
  vy: number
  size: number
  opacity: number
  hue: number
  life: number
  maxLife: number
  pulsePhase: number
}

interface Wave {
  y: number
  amplitude: number
  frequency: number
  phase: number
  speed: number
}

let animationId: number | null = null

onMounted(() => {
  if (!canvasRef.value) return

  const canvas = canvasRef.value
  const ctx = canvas.getContext('2d')!
  if (!ctx) return

  canvas.width = window.innerWidth
  canvas.height = window.innerHeight

  // Paint initial dark background so particles are visible immediately
  ctx!.fillStyle = '#0f172a'
  ctx!.fillRect(0, 0, canvas.width, canvas.height)

  const particles: Particle[] = []
  const particleCount = 120
  const waves: Wave[] = []

  // Create waves
  for (let i = 0; i < 3; i++) {
    waves.push({
      y: canvas.height * (0.3 + i * 0.2),
      amplitude: 30 + i * 15,
      frequency: 0.002 + i * 0.001,
      phase: Math.random() * Math.PI * 2,
      speed: 0.01 + i * 0.005
    })
  }

  function createParticle(): Particle {
    return {
      x: Math.random() * canvas.width,
      y: Math.random() * canvas.height,
      vx: (Math.random() - 0.5) * 0.8,
      vy: (Math.random() - 0.5) * 0.8,
      size: Math.random() * 4 + 1,
      opacity: Math.random() * 0.6 + 0.4,
      hue: 160 + Math.random() * 40, // Emerald to cyan range
      life: 0,
      maxLife: Math.random() * 400 + 300,
      pulsePhase: Math.random() * Math.PI * 2
    }
  }

  for (let i = 0; i < particleCount; i++) {
    particles.push(createParticle())
  }

  function drawWaves() {
    waves.forEach((wave, index) => {
      ctx!.beginPath()
      ctx!.moveTo(0, wave.y)

      for (let x = 0; x <= canvas.width; x += 5) {
        const y = wave.y + Math.sin(x * wave.frequency + wave.phase) * wave.amplitude
        ctx!.lineTo(x, y)
      }

      const gradient = ctx!.createLinearGradient(0, wave.y - wave.amplitude, 0, wave.y + wave.amplitude)
      gradient.addColorStop(0, `hsla(${170 + index * 10}, 70%, 50%, 0.03)`)
      gradient.addColorStop(1, `hsla(${170 + index * 10}, 70%, 50%, 0)`)

      ctx!.strokeStyle = gradient
      ctx!.lineWidth = 2
      ctx!.stroke()

      wave.phase += wave.speed
    })
  }

  function animate() {
    // Dark background with slight fade
    ctx!.fillStyle = 'rgba(15, 23, 42, 0.08)'
    ctx!.fillRect(0, 0, canvas.width, canvas.height)

    // Draw waves
    drawWaves()

    particles.forEach((p, i) => {
      p.x += p.vx
      p.y += p.vy
      p.life++
      p.pulsePhase += 0.05

      // Wrap around edges
      if (p.x < 0) p.x = canvas.width
      if (p.x > canvas.width) p.x = 0
      if (p.y < 0) p.y = canvas.height
      if (p.y > canvas.height) p.y = 0

      if (p.life > p.maxLife) {
        particles[i] = createParticle()
        return
      }

      const progress = p.life / p.maxLife
      const fadeIn = Math.min(progress * 3, 1)
      const fadeOut = Math.max(1 - (progress - 0.7) * 3, 0)
      const pulse = Math.sin(p.pulsePhase) * 0.3 + 0.7
      const currentOpacity = p.opacity * fadeIn * fadeOut * pulse

      // Draw particle with glow
      const gradient = ctx!.createRadialGradient(p.x, p.y, 0, p.x, p.y, p.size * 3)
      gradient.addColorStop(0, `hsla(${p.hue}, 80%, 60%, ${currentOpacity})`)
      gradient.addColorStop(0.5, `hsla(${p.hue}, 70%, 50%, ${currentOpacity * 0.5})`)
      gradient.addColorStop(1, `hsla(${p.hue}, 60%, 40%, 0)`)

      ctx!.fillStyle = gradient
      ctx!.beginPath()
      ctx!.arc(p.x, p.y, p.size * 3, 0, Math.PI * 2)
      ctx!.fill()

      // Core particle
      ctx!.fillStyle = `hsla(${p.hue}, 90%, 70%, ${currentOpacity * 1.2})`
      ctx!.beginPath()
      ctx!.arc(p.x, p.y, p.size, 0, Math.PI * 2)
      ctx!.fill()

      // Random sparkle effect
      if (Math.random() < 0.01) {
        ctx!.strokeStyle = `hsla(${p.hue}, 100%, 80%, ${currentOpacity * 0.6})`
        ctx!.lineWidth = 1
        ctx!.beginPath()
        ctx!.arc(p.x, p.y, p.size * 4, 0, Math.PI * 2)
        ctx!.stroke()
      }
    })

    // Draw connections between nearby particles
    particles.forEach((p1, i) => {
      particles.slice(i + 1).forEach(p2 => {
        const dx = p1.x - p2.x
        const dy = p1.y - p2.y
        const dist = Math.sqrt(dx * dx + dy * dy)

        if (dist < 150) {
          const opacity = (1 - dist / 150) * 0.15
          const gradient = ctx!.createLinearGradient(p1.x, p1.y, p2.x, p2.y)
          gradient.addColorStop(0, `hsla(${p1.hue}, 70%, 60%, ${opacity})`)
          gradient.addColorStop(1, `hsla(${p2.hue}, 70%, 60%, ${opacity})`)

          ctx!.strokeStyle = gradient
          ctx!.lineWidth = 1
          ctx!.beginPath()
          ctx!.moveTo(p1.x, p1.y)
          ctx!.lineTo(p2.x, p2.y)
          ctx!.stroke()
        }
      })
    })

    animationId = requestAnimationFrame(animate)
  }

  animate()

  const handleResize = () => {
    canvas.width = window.innerWidth
    canvas.height = window.innerHeight
  }

  window.addEventListener('resize', handleResize)

  onUnmounted(() => {
    window.removeEventListener('resize', handleResize)
    if (animationId) cancelAnimationFrame(animationId)
  })
})
</script>

<template>
  <canvas
    ref="canvasRef"
    class="fixed inset-0 pointer-events-none"
    style="z-index: 0"
  />
</template>
