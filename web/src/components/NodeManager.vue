<script setup lang="ts">
import { ref } from 'vue'
import axios from 'axios'

interface Node {
  id: number
  name: string
  host: string
  port: number
  sort_order: number
}

const props = defineProps<{
  nodes: Node[]
}>()

const emit = defineEmits<{
  close: []
  updated: []
}>()

const editing = ref<Node | null>(null)
const showForm = ref(false)
const form = ref({
  name: '',
  host: '',
  port: 0,
})
const saving = ref(false)
const deleting = ref<number | null>(null)
const dragIndex = ref<number | null>(null)
const dragOverIndex = ref<number | null>(null)

function startCreate() {
  editing.value = null
  form.value = { name: '', host: '', port: 0 }
  showForm.value = true
}

function startEdit(node: Node) {
  editing.value = node
  form.value = {
    name: node.name,
    host: node.host,
    port: node.port,
  }
  showForm.value = true
}

function cancelEdit() {
  editing.value = null
  form.value = { name: '', host: '', port: 0 }
  showForm.value = false
}

async function save() {
  if (!form.value.name || !form.value.host) {
    alert('Name and Host are required')
    return
  }

  saving.value = true
  try {
    if (editing.value) {
      await axios.put(`/api/nodes/${editing.value.id}`, form.value)
    } else {
      await axios.post('/api/nodes', form.value)
    }
    emit('updated')
    cancelEdit()
  } catch (e: any) {
    alert(e.response?.data?.error || 'Failed to save node')
  } finally {
    saving.value = false
  }
}

async function deleteNode(id: number) {
  if (!confirm('Are you sure you want to delete this node?')) return

  deleting.value = id
  try {
    await axios.delete(`/api/nodes/${id}`)
    emit('updated')
  } catch (e: any) {
    alert(e.response?.data?.error || 'Failed to delete node')
  } finally {
    deleting.value = null
  }
}

function onDragStart(index: number) {
  dragIndex.value = index
}

function onDragOver(e: DragEvent, index: number) {
  e.preventDefault()
  dragOverIndex.value = index
}

function onDragLeave() {
  dragOverIndex.value = null
}

async function onDrop(index: number) {
  if (dragIndex.value === null || dragIndex.value === index) {
    dragIndex.value = null
    dragOverIndex.value = null
    return
  }

  const list = [...props.nodes]
  const [moved] = list.splice(dragIndex.value, 1)
  list.splice(index, 0, moved)

  dragIndex.value = null
  dragOverIndex.value = null

  try {
    await axios.post('/api/nodes/reorder', {
      node_ids: list.map(n => n.id)
    })
    emit('updated')
  } catch (e: any) {
    alert('Failed to reorder')
  }
}

async function moveNode(index: number, direction: number) {
  const newIndex = index + direction
  if (newIndex < 0 || newIndex >= props.nodes.length) return

  const list = [...props.nodes]
  const [moved] = list.splice(index, 1)
  list.splice(newIndex, 0, moved)

  try {
    await axios.post('/api/nodes/reorder', {
      node_ids: list.map(n => n.id)
    })
    emit('updated')
  } catch (e: any) {
    alert('Failed to reorder')
  }
}
</script>

<template>
  <div class="fixed inset-0 z-50 overflow-hidden">
    <div class="absolute inset-0 bg-black/50 backdrop-blur-sm transition-opacity" @click="emit('close')"></div>

    <div class="absolute inset-y-0 right-0 max-w-2xl w-full bg-white dark:bg-gray-900 shadow-2xl flex flex-col transition-transform">
      <!-- Header -->
      <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-800 flex items-center justify-between">
        <h2 class="text-lg font-semibold">Node Management</h2>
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
      <div class="flex-1 overflow-y-auto p-6">
        <!-- Form -->
        <div v-if="showForm" class="mb-6 p-4 bg-gray-50 dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700">
          <h3 class="text-sm font-semibold mb-4 uppercase tracking-wide text-gray-500 dark:text-gray-400">
            {{ editing ? 'Edit Node' : 'Add New Node' }}
          </h3>
          <div class="space-y-4">
            <div>
              <label class="block text-sm font-medium mb-1.5">Name</label>
              <input
                v-model="form.name"
                type="text"
                placeholder="e.g., LA001"
                class="w-full px-3 py-2 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 focus:ring-2 focus:ring-emerald-500 focus:border-transparent transition-all duration-300"
              />
            </div>
            <div>
              <label class="block text-sm font-medium mb-1.5">Host</label>
              <input
                v-model="form.host"
                type="text"
                placeholder="e.g., 8.8.8.8 or example.com"
                class="w-full px-3 py-2 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 focus:ring-2 focus:ring-emerald-500 focus:border-transparent transition-all duration-300"
              />
            </div>
            <div>
              <label class="block text-sm font-medium mb-1.5">TCP Port (optional, 0 = ICMP only)</label>
              <input
                v-model.number="form.port"
                type="number"
                min="0"
                max="65535"
                placeholder="0"
                class="w-full px-3 py-2 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-900 focus:ring-2 focus:ring-emerald-500 focus:border-transparent transition-all duration-300"
              />
            </div>
            <div class="flex gap-2 pt-2">
              <button
                @click="save"
                :disabled="saving"
                class="flex-1 px-4 py-2 rounded-lg bg-emerald-500 hover:bg-emerald-600 text-white font-medium transition-all duration-300 disabled:opacity-50"
              >
                {{ saving ? 'Saving...' : 'Save' }}
              </button>
              <button
                @click="cancelEdit"
                class="px-4 py-2 rounded-lg border border-gray-300 dark:border-gray-600 hover:bg-gray-100 dark:hover:bg-gray-800 font-medium transition-all duration-300"
              >
                Cancel
              </button>
            </div>
          </div>
        </div>

        <!-- Add Button -->
        <button
          v-if="!showForm"
          @click="startCreate"
          class="w-full mb-6 px-4 py-3 rounded-xl border-2 border-dashed border-gray-300 dark:border-gray-600 hover:border-emerald-500 dark:hover:border-emerald-500 hover:bg-emerald-50 dark:hover:bg-emerald-900/10 text-gray-600 dark:text-gray-400 hover:text-emerald-600 dark:hover:text-emerald-400 font-medium transition-all duration-300 flex items-center justify-center gap-2"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"/>
          </svg>
          Add Node
        </button>

        <!-- Hint -->
        <p v-if="props.nodes.length > 1 && !showForm" class="text-xs text-gray-400 mb-3">Drag to reorder or use arrows</p>

        <!-- Node List -->
        <div class="space-y-3">
          <div
            v-for="(node, index) in props.nodes"
            :key="node.id"
            draggable="true"
            @dragstart="onDragStart(index)"
            @dragover="onDragOver($event, index)"
            @dragleave="onDragLeave"
            @drop="onDrop(index)"
            class="p-4 bg-white dark:bg-gray-800 rounded-xl border transition-all duration-300 cursor-grab active:cursor-grabbing"
            :class="dragOverIndex === index
              ? 'border-emerald-500 bg-emerald-50 dark:bg-emerald-900/10'
              : 'border-gray-200 dark:border-gray-700 hover:border-gray-300 dark:hover:border-gray-600'"
          >
            <div class="flex items-start justify-between">
              <div class="flex items-center gap-3 flex-1">
                <!-- Drag handle -->
                <div class="flex flex-col gap-0.5 text-gray-400 dark:text-gray-500">
                  <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                    <path d="M7 2a2 2 0 1 0 0 4 2 2 0 0 0 0-4zM13 2a2 2 0 1 0 0 4 2 2 0 0 0 0-4zM7 8a2 2 0 1 0 0 4 2 2 0 0 0 0-4zM13 8a2 2 0 1 0 0 4 2 2 0 0 0 0-4zM7 14a2 2 0 1 0 0 4 2 2 0 0 0 0-4zM13 14a2 2 0 1 0 0 4 2 2 0 0 0 0-4z"/>
                  </svg>
                </div>
                <div class="flex-1">
                  <div class="flex items-center gap-2 mb-1">
                    <h4 class="font-semibold">{{ node.name }}</h4>
                    <span class="px-2 py-0.5 text-xs rounded-full font-medium bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400">ICMP</span>
                    <span v-if="node.port > 0" class="px-2 py-0.5 text-xs rounded-full font-medium bg-purple-100 text-purple-700 dark:bg-purple-900/30 dark:text-purple-400">TCP:{{ node.port }}</span>
                  </div>
                  <p class="text-sm text-gray-500 dark:text-gray-400">{{ node.host }}</p>
                </div>
              </div>
              <div class="flex items-center gap-1">
                <!-- Move up/down -->
                <button
                  @click.stop="moveNode(index, -1)"
                  :disabled="index === 0"
                  class="p-1.5 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-all duration-300 disabled:opacity-30"
                  title="Move up"
                >
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7"/>
                  </svg>
                </button>
                <button
                  @click.stop="moveNode(index, 1)"
                  :disabled="index === props.nodes.length - 1"
                  class="p-1.5 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-all duration-300 disabled:opacity-30"
                  title="Move down"
                >
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/>
                  </svg>
                </button>
                <button
                  @click.stop="startEdit(node)"
                  class="p-1.5 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-all duration-300"
                  title="Edit"
                >
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"/>
                  </svg>
                </button>
                <button
                  @click.stop="deleteNode(node.id)"
                  :disabled="deleting === node.id"
                  class="p-1.5 rounded-lg hover:bg-red-50 dark:hover:bg-red-900/20 text-red-600 dark:text-red-400 transition-all duration-300 disabled:opacity-50"
                  title="Delete"
                >
                  <svg v-if="deleting === node.id" class="w-4 h-4 animate-spin" fill="none" viewBox="0 0 24 24">
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/>
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/>
                  </svg>
                  <svg v-else class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"/>
                  </svg>
                </button>
              </div>
            </div>
          </div>
          <div v-if="props.nodes.length === 0" class="text-center py-12 text-gray-400">
            No nodes yet. Click "Add Node" to create one.
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
