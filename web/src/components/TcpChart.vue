<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted } from 'vue'
import * as echarts from 'echarts'

interface Node {
  id: number
  name: string
  host: string
  port: number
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

const props = defineProps<{
  nodes: Node[]
  stats: PingResult[]
  dark: boolean
}>()

const chartRef = ref<HTMLDivElement | null>(null)
const selectedNodes = ref<number[]>([])
const smoothOutliers = ref(false)
let chart: echarts.ECharts | null = null

const tcpNodes = () => props.nodes.filter(n => n.port > 0)

function removeOutliers(data: [number, number][]): [number, number][] {
  if (data.length < 4) return data
  const values = data.map(d => d[1]).sort((a, b) => a - b)
  const q1 = values[Math.floor(values.length * 0.25)]
  const q3 = values[Math.floor(values.length * 0.75)]
  const iqr = q3 - q1
  const upper = q3 + 1.5 * iqr
  return data.map((point, i) => {
    if (point[1] <= upper) return point
    // Replace outlier with interpolation from neighbors
    let prev = NaN, next = NaN
    for (let j = i - 1; j >= 0; j--) { if (data[j][1] <= upper) { prev = data[j][1]; break } }
    for (let j = i + 1; j < data.length; j++) { if (data[j][1] <= upper) { next = data[j][1]; break } }
    const replacement = !isNaN(prev) && !isNaN(next) ? (prev + next) / 2 : !isNaN(prev) ? prev : !isNaN(next) ? next : point[1]
    return [point[0], replacement] as [number, number]
  })
}

function initChart() {
  if (!chartRef.value) return
  chart = echarts.init(chartRef.value)
  updateChart()
}

function updateChart() {
  if (!chart) return

  const available = tcpNodes()
  const filteredNodes = available.filter(n => selectedNodes.value.includes(n.id))

  if (filteredNodes.length === 0) {
    chart.setOption({
      title: {
        text: available.length === 0 ? 'No TCP nodes (add port to enable)' : 'Select nodes to display',
        left: 'center',
        top: 'center',
        textStyle: {
          color: props.dark ? '#9ca3af' : '#6b7280',
          fontSize: 14
        }
      },
      xAxis: { show: false },
      yAxis: { show: false },
      series: []
    }, true)
    return
  }

  const timeMap = new Map<string, Map<number, number>>()

  props.stats.forEach(s => {
    if (!selectedNodes.value.includes(s.node_id)) return
    if (!s.status) return
    if (s.check_type !== 'tcp') return

    const time = new Date(s.created_at).getTime()
    const timeKey = time.toString()

    if (!timeMap.has(timeKey)) {
      timeMap.set(timeKey, new Map())
    }
    timeMap.get(timeKey)!.set(s.node_id, s.latency)
  })

  const times = Array.from(timeMap.keys()).sort()

  const series = filteredNodes.map(node => {
    let data = times.map(t => {
      const latency = timeMap.get(t)?.get(node.id)
      return latency !== undefined ? [parseInt(t), latency] as [number, number] : null
    }).filter((d): d is [number, number] => d !== null)

    if (smoothOutliers.value) {
      data = removeOutliers(data)
    }

    return {
      name: node.name + ':' + node.port,
      type: 'line',
      smooth: true,
      symbol: 'circle',
      symbolSize: 4,
      data: data,
      lineStyle: { width: 2 }
    }
  })

  chart.setOption({
    title: { show: false },
    tooltip: {
      trigger: 'axis',
      backgroundColor: props.dark ? '#1f2937' : '#ffffff',
      borderColor: props.dark ? '#374151' : '#e5e7eb',
      textStyle: {
        color: props.dark ? '#f3f4f6' : '#111827'
      },
      formatter: (params: any) => {
        if (!params || params.length === 0) return ''
        const time = new Date(params[0].value[0]).toLocaleTimeString()
        let html = `<div style="font-weight: 600; margin-bottom: 4px;">${time}</div>`
        params.forEach((p: any) => {
          html += `<div style="display: flex; align-items: center; gap: 8px;">
            <span style="display: inline-block; width: 10px; height: 10px; border-radius: 50%; background: ${p.color};"></span>
            <span>${p.seriesName}: ${p.value[1].toFixed(1)} ms</span>
          </div>`
        })
        return html
      }
    },
    legend: {
      data: filteredNodes.map(n => n.name + ':' + n.port),
      top: 0,
      textStyle: {
        color: props.dark ? '#d1d5db' : '#374151'
      }
    },
    grid: {
      left: 60,
      right: 40,
      top: 50,
      bottom: 60
    },
    xAxis: {
      type: 'time',
      axisLine: { lineStyle: { color: props.dark ? '#374151' : '#e5e7eb' } },
      axisLabel: {
        color: props.dark ? '#9ca3af' : '#6b7280',
        formatter: (value: number) => {
          const date = new Date(value)
          return date.toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit' })
        }
      },
      splitLine: { lineStyle: { color: props.dark ? '#1f2937' : '#f3f4f6' } }
    },
    yAxis: {
      type: 'value',
      name: 'Latency (ms)',
      nameTextStyle: { color: props.dark ? '#9ca3af' : '#6b7280' },
      axisLine: { lineStyle: { color: props.dark ? '#374151' : '#e5e7eb' } },
      axisLabel: { color: props.dark ? '#9ca3af' : '#6b7280' },
      splitLine: { lineStyle: { color: props.dark ? '#1f2937' : '#f3f4f6' } }
    },
    series: series
  }, true)
}

watch(() => props.nodes, (newNodes) => {
  const available = newNodes.filter(n => n.port > 0)
  if (selectedNodes.value.length === 0 && available.length > 0) {
    selectedNodes.value = available.map(n => n.id)
  } else {
    selectedNodes.value = selectedNodes.value.filter(id => available.some(n => n.id === id))
  }
  updateChart()
}, { immediate: true })

watch(() => props.stats, () => { updateChart() })
watch(() => props.dark, () => { if (chart) { chart.dispose(); initChart() } })
watch(selectedNodes, () => { updateChart() }, { deep: true })
watch(smoothOutliers, () => { updateChart() })

onMounted(() => {
  initChart()
  window.addEventListener('resize', () => chart?.resize())
})

onUnmounted(() => {
  chart?.dispose()
  window.removeEventListener('resize', () => chart?.resize())
})
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-4">
      <h3 class="text-sm font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400">TCP Latency Trend</h3>
      <div class="flex items-center gap-4">
        <label class="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg border cursor-pointer transition-all duration-300"
          :class="smoothOutliers
            ? 'bg-blue-50 dark:bg-blue-900/20 border-blue-500 text-blue-700 dark:text-blue-400'
            : 'bg-white dark:bg-gray-800 border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 hover:border-gray-400 dark:hover:border-gray-500'">
          <input type="checkbox" v-model="smoothOutliers" class="w-4 h-4 rounded border-gray-300 text-blue-500 focus:ring-blue-500" />
          <span class="text-sm font-medium">Smooth</span>
        </label>
        <div class="flex flex-wrap gap-2">
          <label
            v-for="node in tcpNodes()"
            :key="node.id"
            class="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg border cursor-pointer transition-all duration-300"
            :class="selectedNodes.includes(node.id)
              ? 'bg-purple-50 dark:bg-purple-900/20 border-purple-500 text-purple-700 dark:text-purple-400'
              : 'bg-white dark:bg-gray-800 border-gray-300 dark:border-gray-600 text-gray-700 dark:text-gray-300 hover:border-gray-400 dark:hover:border-gray-500'"
          >
            <input
              type="checkbox"
              :value="node.id"
              v-model="selectedNodes"
              class="w-4 h-4 rounded border-gray-300 text-purple-500 focus:ring-purple-500"
            />
            <span class="text-sm font-medium">{{ node.name }}:{{ node.port }}</span>
          </label>
        </div>
      </div>
    </div>
    <div ref="chartRef" class="w-full h-96"></div>
  </div>
</template>
