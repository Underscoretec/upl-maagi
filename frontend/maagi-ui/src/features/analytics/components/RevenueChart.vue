<template>
  <div class="h-64 w-full">
    <canvas ref="chartCanvas" class="w-full h-full"></canvas>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import type { RevenueData } from '@/services/analyticsService'

interface Props {
  data: RevenueData[]
  period: 'monthly' | 'quarterly' | 'yearly'
}

const props = defineProps<Props>()
const chartCanvas = ref<HTMLCanvasElement>()

// Simple chart rendering without external dependencies
function renderChart() {
  if (!chartCanvas.value || !props.data.length) return
  
  const ctx = chartCanvas.value.getContext('2d')
  if (!ctx) return

  const canvas = chartCanvas.value
  const container = canvas.parentElement
  if (!container) return
  
  // Get container dimensions
  const width = container.clientWidth
  const height = container.clientHeight
  
  // Set canvas size to match container
  canvas.width = width
  canvas.height = height
  canvas.style.width = width + 'px'
  canvas.style.height = height + 'px'
  
  // Clear canvas
  ctx.clearRect(0, 0, width, height)
  
  // Chart settings
  const padding = 40
  const chartWidth = width - padding * 2
  const chartHeight = height - padding * 2
  const barWidth = chartWidth / (props.data.length * 3)
  const maxValue = Math.max(...props.data.flatMap(d => [d.revenue, d.expenses]))
  
  // Draw axes
  ctx.strokeStyle = '#e5e7eb'
  ctx.lineWidth = 1
  ctx.beginPath()
  ctx.moveTo(padding, padding)
  ctx.lineTo(padding, height - padding)
  ctx.lineTo(width - padding, height - padding)
  ctx.stroke()
  
  // Draw bars
  props.data.forEach((item, index) => {
    const x = padding + (index * 3 * barWidth) + barWidth / 2
    
    // Revenue bar
    const revenueHeight = (item.revenue / maxValue) * chartHeight
    ctx.fillStyle = '#10b981'
    ctx.fillRect(
      x,
      height - padding - revenueHeight,
      barWidth,
      revenueHeight
    )
    
    // Expenses bar
    const expensesHeight = (item.expenses / maxValue) * chartHeight
    ctx.fillStyle = '#ef4444'
    ctx.fillRect(
      x + barWidth,
      height - padding - expensesHeight,
      barWidth,
      expensesHeight
    )
    
    // Month label
    ctx.fillStyle = '#6b7280'
    ctx.font = '12px sans-serif'
    ctx.textAlign = 'center'
    ctx.fillText(item.month, x + barWidth, height - padding + 20)
  })
  
  // Legend with better spacing
  ctx.font = '12px sans-serif'
  ctx.fillStyle = '#10b981'
  ctx.fillRect(width - 160, 10, 12, 12)
  ctx.fillStyle = '#374151'
  ctx.fillText('Revenue', width - 140, 20)
  
  ctx.fillStyle = '#ef4444'
  ctx.fillRect(width - 160, 30, 12, 12)
  ctx.fillStyle = '#374151'
  ctx.fillText('Expenses', width - 140, 40)
}

// Re-render on data changes
watch(() => props.data, renderChart)
watch(() => props.period, renderChart)

onMounted(() => {
  // Delay initial render to ensure container has dimensions
  setTimeout(renderChart, 100)
  
  // Re-render on resize
  window.addEventListener('resize', renderChart)
})
</script>