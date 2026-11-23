<template>
  <div class="h-64 w-full">
    <canvas ref="chartCanvas" class="w-full h-full"></canvas>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import type { OccupancyTrend } from '@/services/analyticsService'

interface Props {
  data: OccupancyTrend[]
}

const props = defineProps<Props>()
const chartCanvas = ref<HTMLCanvasElement>()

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
  
  ctx.clearRect(0, 0, width, height)
  
  const padding = 40
  const chartWidth = width - padding * 2
  const chartHeight = height - padding * 2
  const pointSpacing = chartWidth / (props.data.length - 1)
  
  // Draw axes
  ctx.strokeStyle = '#e5e7eb'
  ctx.lineWidth = 1
  ctx.beginPath()
  ctx.moveTo(padding, padding)
  ctx.lineTo(padding, height - padding)
  ctx.lineTo(width - padding, height - padding)
  ctx.stroke()
  
  // Draw grid lines
  ctx.strokeStyle = '#f3f4f6'
  for (let i = 0; i <= 4; i++) {
    const y = padding + (chartHeight / 4) * i
    ctx.beginPath()
    ctx.moveTo(padding, y)
    ctx.lineTo(width - padding, y)
    ctx.stroke()
    
    // Y-axis labels (percentage)
    ctx.fillStyle = '#6b7280'
    ctx.font = '12px sans-serif'
    ctx.textAlign = 'right'
    ctx.fillText(`${100 - (i * 25)}%`, padding - 10, y + 4)
  }
  
  // Draw line chart
  ctx.strokeStyle = '#3b82f6'
  ctx.lineWidth = 2
  ctx.beginPath()
  
  props.data.forEach((item, index) => {
    const x = padding + (index * pointSpacing)
    const y = padding + ((100 - item.rate) / 100) * chartHeight
    
    if (index === 0) {
      ctx.moveTo(x, y)
    } else {
      ctx.lineTo(x, y)
    }
  })
  
  ctx.stroke()
  
  // Draw points and labels
  props.data.forEach((item, index) => {
    const x = padding + (index * pointSpacing)
    const y = padding + ((100 - item.rate) / 100) * chartHeight
    
    // Point
    ctx.fillStyle = '#3b82f6'
    ctx.beginPath()
    ctx.arc(x, y, 4, 0, 2 * Math.PI)
    ctx.fill()
    
    // Month label
    ctx.fillStyle = '#6b7280'
    ctx.font = '12px sans-serif'
    ctx.textAlign = 'center'
    ctx.fillText(item.month, x, height - padding + 20)
  })
  
  // Title
  ctx.fillStyle = '#374151'
  ctx.font = '14px sans-serif'
  ctx.textAlign = 'center'
  ctx.fillText('Occupancy Rate (%)', width / 2, 20)
}

watch(() => props.data, renderChart)

onMounted(() => {
  // Delay initial render to ensure container has dimensions
  setTimeout(renderChart, 100)
  window.addEventListener('resize', renderChart)
})
</script>