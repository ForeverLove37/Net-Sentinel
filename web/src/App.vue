<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import LatencyChart from './components/LatencyChart.vue'
import TcpChart from './components/TcpChart.vue'
import NodeManager from './components/NodeManager.vue'
import LuxurianceBackground from './components/LuxurianceBackground.vue'
import SettingsPanel from './components/SettingsPanel.vue'
import axios from 'axios'

interface Node {
  id: number
  name: string
  host: string
  port: number
  sort_order: number
}

interface PingResult {
  id: number
  node_id: number
  check_type: string
  latency: number
  packet_loss: number
  status: boolean
  created_at: string
}

interface BgSettings {
  mode: 'fixed' | 'scroll'
  resolution: string
  originalWidth: number
  originalHeight: number
}

type Theme = 'light' | 'dark' | 'luxuriance' | 'diy'

const nodes = ref<Node[]>([])
const stats = ref<PingResult[]>([])
const theme = ref<Theme>('light')
const triggering = ref<boolean>(false)
const showManager = ref<boolean>(false)
const showSettings = ref<boolean>(false)
const customLogo = ref<string>('')
const customBackground = ref<string>('')
const bgMode = ref<'fixed' | 'scroll'>('fixed')
let pollTimer: ReturnType<typeof setInterval> | null = null

function getLatest(nodeId: number, checkType: string): PingResult | undefined {
  return [...stats.value].reverse().find(s => s.node_id === nodeId && s.check_type === checkType)
}

function setTheme(newTheme: Theme) {
  if (newTheme === 'diy' && !customBackground.value) return
  theme.value = newTheme
  localStorage.setItem('theme', newTheme)

  const html = document.documentElement
  html.classList.remove('dark', 'luxuriance')

  if (newTheme === 'dark' || newTheme === 'luxuriance' || newTheme === 'diy') {
    html.classList.add('dark')
  }
  if (newTheme === 'luxuriance') {
    html.classList.add('luxuriance')
  }
}

function onLogoChanged(logo: string) {
  customLogo.value = logo
}

function onBackgroundChanged(bg: string, settings?: BgSettings) {
  customBackground.value = bg
  if (settings) {
    bgMode.value = settings.mode
  }
}

async function fetchNodes() {
  try {
    const res = await axios.get<Node[]>('/api/nodes')
    nodes.value = res.data ?? []
  } catch (e) {
    console.error('Failed to fetch nodes', e)
  }
}

async function fetchStats() {
  try {
    const res = await axios.get<PingResult[]>('/api/stats')
    stats.value = res.data ?? []
  } catch (e) {
    console.error('Failed to fetch stats', e)
  }
}

async function triggerCheck() {
  triggering.value = true
  try {
    await axios.post('/api/trigger')
    await new Promise(r => setTimeout(r, 2000))
    await fetchStats()
  } catch (e) {
    console.error('Trigger failed', e)
  } finally {
    triggering.value = false
  }
}

async function refresh() {
  await Promise.all([fetchNodes(), fetchStats()])
}

onMounted(() => {
  const savedLogo = localStorage.getItem('custom-logo')
  if (savedLogo) customLogo.value = savedLogo
  const savedBg = localStorage.getItem('custom-background')
  if (savedBg) customBackground.value = savedBg

  const savedBgSettings = localStorage.getItem('custom-bg-settings')
  if (savedBgSettings) {
    try {
      const s = JSON.parse(savedBgSettings)
      bgMode.value = s.mode || 'fixed'
    } catch (_) { /* ignore */ }
  }

  const saved = localStorage.getItem('theme') as Theme | null
  if (saved && ['light', 'dark', 'luxuriance', 'diy'].includes(saved)) {
    if (saved === 'diy' && !customBackground.value) {
      setTheme('light')
    } else {
      setTheme(saved)
    }
  }
  refresh()
  pollTimer = setInterval(fetchStats, 5000)
})

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<template>
  <div :class="theme === 'luxuriance' ? 'luxuriance-mode' : ''">
    <!-- Luxuriance Background -->
    <LuxurianceBackground v-if="theme === 'luxuriance'" />

    <!-- DIY Background - Fixed mode -->
    <div
      v-if="theme === 'diy' && customBackground && bgMode === 'fixed'"
      class="fixed inset-0 bg-cover bg-center bg-no-repeat"
      :style="{ backgroundImage: `url(${customBackground})`, zIndex: 0 }"
    >
      <div class="absolute inset-0 bg-black/40 backdrop-blur-[2px]"></div>
    </div>

    <!-- DIY Background - Scroll mode (tall images) -->
    <div
      v-if="theme === 'diy' && customBackground && bgMode === 'scroll'"
      class="absolute top-0 left-0 w-full"
      style="z-index: 0;"
    >
      <img
        :src="customBackground"
        alt=""
        class="w-full h-auto block"
      />
      <div class="absolute inset-0 bg-black/30"></div>
    </div>

    <div class="min-h-screen transition-all duration-300"
      :class="[
        theme === 'light' ? 'bg-gray-50 text-gray-900' : '',
        theme === 'dark' ? 'bg-gray-950 text-gray-100' : '',
        theme === 'luxuriance' ? 'text-white relative z-10' : '',
        theme === 'diy' ? 'text-white relative z-10' : ''
      ]">
      <!-- Header -->
      <header class="sticky top-0 z-30 backdrop-blur border-b transition-all duration-300"
        :class="[
          theme === 'light' ? 'bg-white/80 border-gray-200' : '',
          theme === 'dark' ? 'bg-gray-900/80 border-gray-800' : '',
          theme === 'luxuriance' ? 'bg-slate-900/90 border-emerald-500/20' : '',
          theme === 'diy' ? 'bg-black/40 border-white/10' : ''
        ]">
        <div class="max-w-7xl mx-auto px-4 sm:px-6 py-3 flex items-center justify-between">
          <div class="flex items-center gap-3">
            <div v-if="customLogo" class="w-8 h-8 rounded-lg overflow-hidden flex items-center justify-center">
              <img :src="customLogo" alt="Logo" class="w-full h-full object-contain" />
            </div>
            <div v-else class="w-8 h-8 rounded-lg bg-emerald-500 flex items-center justify-center">
              <svg class="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"/>
              </svg>
            </div>
            <h1 class="text-lg font-semibold tracking-tight">NetSentinel</h1>
          </div>
          <div class="flex items-center gap-2">
            <button
              @click="triggerCheck"
              :disabled="triggering"
              class="px-4 py-2 text-sm font-medium rounded-lg bg-emerald-500 hover:bg-emerald-600 text-white transition-all duration-300 disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-2"
            >
              <svg v-if="triggering" class="w-4 h-4 animate-spin" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/>
              </svg>
              <svg v-else class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"/>
              </svg>
              {{ triggering ? 'Checking...' : 'Check Now' }}
            </button>
            <button
              @click="showManager = !showManager"
              class="px-4 py-2 text-sm font-medium rounded-lg border transition-all duration-300"
              :class="[
                theme === 'light' ? 'border-gray-300 hover:bg-gray-100' : '',
                theme === 'dark' ? 'border-gray-600 hover:bg-gray-800' : '',
                theme === 'luxuriance' ? 'border-emerald-500/30 hover:bg-emerald-500/10' : '',
                theme === 'diy' ? 'border-white/20 hover:bg-white/10' : ''
              ]"
            >
              Nodes
            </button>
            <button
              @click="showSettings = !showSettings"
              class="px-3 py-2 text-sm font-medium rounded-lg border transition-all duration-300"
              :class="[
                theme === 'light' ? 'border-gray-300 hover:bg-gray-100' : '',
                theme === 'dark' ? 'border-gray-600 hover:bg-gray-800' : '',
                theme === 'luxuriance' ? 'border-emerald-500/30 hover:bg-emerald-500/10' : '',
                theme === 'diy' ? 'border-white/20 hover:bg-white/10' : ''
              ]"
            >
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"/>
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"/>
              </svg>
            </button>
            <!-- Theme Selector -->
            <div class="flex items-center gap-1 px-2 py-1 rounded-lg"
              :class="[
                theme === 'light' ? 'bg-gray-100' : '',
                theme === 'dark' ? 'bg-gray-800' : '',
                theme === 'luxuriance' ? 'bg-slate-800/50' : '',
                theme === 'diy' ? 'bg-black/30' : ''
              ]">
              <button
                @click="setTheme('light')"
                :class="theme === 'light' ? 'bg-white text-gray-900 shadow' : 'text-gray-400 hover:text-gray-300'"
                class="px-2 py-1 rounded text-xs font-medium transition-all duration-300"
              >Light</button>
              <button
                @click="setTheme('dark')"
                :class="theme === 'dark' ? 'bg-gray-700 text-white shadow' : 'text-gray-400 hover:text-gray-300'"
                class="px-2 py-1 rounded text-xs font-medium transition-all duration-300"
              >Dark</button>
              <button
                @click="setTheme('luxuriance')"
                :class="theme === 'luxuriance' ? 'bg-emerald-500 text-white shadow' : 'text-gray-400 hover:text-gray-300'"
                class="px-2 py-1 rounded text-xs font-medium transition-all duration-300"
              >Luxuriance</button>
              <button
                v-if="customBackground"
                @click="setTheme('diy')"
                :class="theme === 'diy' ? 'bg-violet-500 text-white shadow' : 'text-gray-400 hover:text-gray-300'"
                class="px-2 py-1 rounded text-xs font-medium transition-all duration-300"
              >DIY</button>
            </div>
          </div>
        </div>
      </header>

      <main class="max-w-7xl mx-auto px-4 sm:px-6 py-6">
        <!-- Status Cards -->
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-4 mb-6">
          <div class="rounded-xl p-4 border transition-all duration-300"
            :class="[
              theme === 'light' ? 'bg-white border-gray-200' : '',
              theme === 'dark' ? 'bg-gray-900 border-gray-800' : '',
              theme === 'luxuriance' ? 'bg-slate-800/50 border-emerald-500/20 backdrop-blur' : '',
              theme === 'diy' ? 'bg-black/30 border-white/10 backdrop-blur' : ''
            ]">
            <p class="text-xs uppercase tracking-wide" :class="theme === 'light' ? 'text-gray-500' : 'text-gray-400'">Total Nodes</p>
            <p class="text-2xl font-semibold mt-1">{{ nodes.length }}</p>
          </div>
          <div class="rounded-xl p-4 border transition-all duration-300"
            :class="[
              theme === 'light' ? 'bg-white border-gray-200' : '',
              theme === 'dark' ? 'bg-gray-900 border-gray-800' : '',
              theme === 'luxuriance' ? 'bg-slate-800/50 border-emerald-500/20 backdrop-blur' : '',
              theme === 'diy' ? 'bg-black/30 border-white/10 backdrop-blur' : ''
            ]">
            <p class="text-xs uppercase tracking-wide" :class="theme === 'light' ? 'text-gray-500' : 'text-gray-400'">Online (ICMP)</p>
            <p class="text-2xl font-semibold mt-1 text-emerald-500">
              {{ nodes.filter(n => getLatest(n.id, 'icmp')?.status).length }}
            </p>
          </div>
          <div class="rounded-xl p-4 border transition-all duration-300"
            :class="[
              theme === 'light' ? 'bg-white border-gray-200' : '',
              theme === 'dark' ? 'bg-gray-900 border-gray-800' : '',
              theme === 'luxuriance' ? 'bg-slate-800/50 border-emerald-500/20 backdrop-blur' : '',
              theme === 'diy' ? 'bg-black/30 border-white/10 backdrop-blur' : ''
            ]">
            <p class="text-xs uppercase tracking-wide" :class="theme === 'light' ? 'text-gray-500' : 'text-gray-400'">Online (TCP)</p>
            <p class="text-2xl font-semibold mt-1 text-purple-500">
              {{ nodes.filter(n => n.port > 0 && getLatest(n.id, 'tcp')?.status).length }}
            </p>
          </div>
          <div class="rounded-xl p-4 border transition-all duration-300"
            :class="[
              theme === 'light' ? 'bg-white border-gray-200' : '',
              theme === 'dark' ? 'bg-gray-900 border-gray-800' : '',
              theme === 'luxuriance' ? 'bg-slate-800/50 border-emerald-500/20 backdrop-blur' : '',
              theme === 'diy' ? 'bg-black/30 border-white/10 backdrop-blur' : ''
            ]">
            <p class="text-xs uppercase tracking-wide" :class="theme === 'light' ? 'text-gray-500' : 'text-gray-400'">Avg Latency</p>
            <p class="text-2xl font-semibold mt-1">
              {{ stats.length > 0
                ? (stats.filter(s => s.status).reduce((a, b) => a + b.latency, 0) / Math.max(stats.filter(s => s.status).length, 1)).toFixed(1)
                : '—'
              }}<span v-if="stats.length > 0" class="text-sm text-gray-400 ml-1">ms</span>
            </p>
          </div>
        </div>

        <!-- ICMP Chart -->
        <div class="rounded-xl border p-6 mb-6 transition-all duration-300"
          :class="[
            theme === 'light' ? 'bg-white border-gray-200' : '',
            theme === 'dark' ? 'bg-gray-900 border-gray-800' : '',
            theme === 'luxuriance' ? 'bg-slate-800/50 border-emerald-500/20 backdrop-blur' : '',
            theme === 'diy' ? 'bg-black/30 border-white/10 backdrop-blur' : ''
          ]">
          <LatencyChart :nodes="nodes" :stats="stats" :dark="theme !== 'light'" />
        </div>

        <!-- TCP Chart -->
        <div class="rounded-xl border p-6 mb-6 transition-all duration-300"
          :class="[
            theme === 'light' ? 'bg-white border-gray-200' : '',
            theme === 'dark' ? 'bg-gray-900 border-gray-800' : '',
            theme === 'luxuriance' ? 'bg-slate-800/50 border-emerald-500/20 backdrop-blur' : '',
            theme === 'diy' ? 'bg-black/30 border-white/10 backdrop-blur' : ''
          ]">
          <TcpChart :nodes="nodes" :stats="stats" :dark="theme !== 'light'" />
        </div>

        <!-- Node Table -->
        <div class="rounded-xl border overflow-hidden transition-all duration-300"
          :class="[
            theme === 'light' ? 'bg-white border-gray-200' : '',
            theme === 'dark' ? 'bg-gray-900 border-gray-800' : '',
            theme === 'luxuriance' ? 'bg-slate-800/50 border-emerald-500/20 backdrop-blur' : '',
            theme === 'diy' ? 'bg-black/30 border-white/10 backdrop-blur' : ''
          ]">
          <div class="px-6 py-4 border-b"
            :class="[
              theme === 'light' ? 'border-gray-200' : '',
              theme === 'dark' ? 'border-gray-800' : '',
              theme === 'luxuriance' ? 'border-emerald-500/20' : '',
              theme === 'diy' ? 'border-white/10' : ''
            ]">
            <h2 class="text-sm font-semibold uppercase tracking-wide" :class="theme === 'light' ? 'text-gray-500' : 'text-gray-400'">Node Status</h2>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm">
              <thead>
                <tr class="text-left text-xs uppercase tracking-wide border-b"
                  :class="[
                    theme === 'light' ? 'text-gray-500 border-gray-100' : '',
                    theme === 'dark' ? 'text-gray-400 border-gray-800' : '',
                    theme === 'luxuriance' ? 'text-gray-400 border-emerald-500/20' : '',
                    theme === 'diy' ? 'text-gray-300 border-white/10' : ''
                  ]">
                  <th class="px-6 py-3 font-medium">Name</th>
                  <th class="px-6 py-3 font-medium">Host</th>
                  <th class="px-6 py-3 font-medium">ICMP Status</th>
                  <th class="px-6 py-3 font-medium">ICMP Latency</th>
                  <th class="px-6 py-3 font-medium">TCP Status</th>
                  <th class="px-6 py-3 font-medium">TCP Latency</th>
                  <th class="px-6 py-3 font-medium">Packet Loss</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="node in nodes"
                  :key="node.id"
                  class="border-b transition-all duration-300"
                  :class="[
                    theme === 'light' ? 'border-gray-50 hover:bg-gray-50' : '',
                    theme === 'dark' ? 'border-gray-800/50 hover:bg-gray-800/30' : '',
                    theme === 'luxuriance' ? 'border-emerald-500/10 hover:bg-emerald-500/5' : '',
                    theme === 'diy' ? 'border-white/5 hover:bg-white/5' : ''
                  ]"
                >
                  <td class="px-6 py-3 font-medium">{{ node.name }}</td>
                  <td class="px-6 py-3" :class="theme === 'light' ? 'text-gray-500' : 'text-gray-400'">{{ node.host }}{{ node.port > 0 ? ':' + node.port : '' }}</td>
                  <td class="px-6 py-3">
                    <span v-if="getLatest(node.id, 'icmp')" class="inline-flex items-center gap-1.5">
                      <span class="w-2 h-2 rounded-full" :class="getLatest(node.id, 'icmp')?.status ? 'bg-emerald-500' : 'bg-red-500'"></span>
                      {{ getLatest(node.id, 'icmp')?.status ? 'Online' : 'Offline' }}
                    </span>
                    <span v-else class="text-gray-400">—</span>
                  </td>
                  <td class="px-6 py-3">
                    {{ getLatest(node.id, 'icmp')?.status ? getLatest(node.id, 'icmp')?.latency.toFixed(1) + ' ms' : '—' }}
                  </td>
                  <td class="px-6 py-3">
                    <span v-if="node.port > 0">
                      <span v-if="getLatest(node.id, 'tcp')" class="inline-flex items-center gap-1.5">
                        <span class="w-2 h-2 rounded-full" :class="getLatest(node.id, 'tcp')?.status ? 'bg-purple-500' : 'bg-red-500'"></span>
                        {{ getLatest(node.id, 'tcp')?.status ? 'Online' : 'Offline' }}
                      </span>
                      <span v-else class="text-gray-400">—</span>
                    </span>
                    <span v-else class="text-gray-400">N/A</span>
                  </td>
                  <td class="px-6 py-3">
                    <span v-if="node.port > 0">
                      {{ getLatest(node.id, 'tcp')?.status ? getLatest(node.id, 'tcp')?.latency.toFixed(1) + ' ms' : '—' }}
                    </span>
                    <span v-else class="text-gray-400">N/A</span>
                  </td>
                  <td class="px-6 py-3">
                    <span v-if="getLatest(node.id, 'icmp')">
                      {{ getLatest(node.id, 'icmp')?.packet_loss.toFixed(1) }}%
                    </span>
                    <span v-else class="text-gray-400">—</span>
                  </td>
                </tr>
                <tr v-if="nodes.length === 0">
                  <td colspan="7" class="px-6 py-8 text-center text-gray-400">No nodes configured. Click "Nodes" to add one.</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </main>

      <!-- Node Manager Slide-over -->
      <NodeManager
        v-if="showManager"
        :nodes="nodes"
        @close="showManager = false"
        @updated="refresh"
      />

      <!-- Settings Panel -->
      <SettingsPanel
        v-if="showSettings"
        @close="showSettings = false"
        @logo-changed="onLogoChanged"
        @background-changed="onBackgroundChanged"
      />
    </div>
  </div>
</template>

<style scoped>
.luxuriance-mode {
  background: transparent;
  min-height: 100vh;
}
</style>
