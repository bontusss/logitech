<script setup lang="ts">
import { Download, Loader2 } from 'lucide-vue-next'
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'

type ChartType = 'bar' | 'line' | 'pie' | 'barh'
type ChartTone = 'brand' | 'accent' | 'success' | 'slate' | 'light'
type ValueKind = 'number' | 'naira' | 'percent'

interface ChartSeries {
  name: string
  values: number[]
  tone?: ChartTone
}

interface ChartItem {
  label: string
  value: number
  tone?: ChartTone
}

const props = withDefaults(defineProps<{
  type: ChartType
  title: string
  subtitle?: string
  labels?: string[]
  series?: ChartSeries[]
  items?: ChartItem[]
  valueKind?: ValueKind
  filename?: string
}>(), {
  labels: () => [],
  series: () => [],
  items: () => [],
  valueKind: 'number',
  filename: 'bol-chart',
})

const palette = reactive({
  surface: '',
  ink: '',
  muted: '',
  grid: '',
  brand: '',
  accent: '',
  success: '',
  slate: '',
  light: '',
})

function syncPalette() {
  if (typeof window === 'undefined') return
  const styles = getComputedStyle(document.documentElement)
  const read = (name: string) => styles.getPropertyValue(name).trim()
  palette.surface = read('--chart-surface')
  palette.ink = read('--chart-ink')
  palette.muted = read('--chart-muted')
  palette.grid = read('--chart-grid')
  palette.brand = read('--chart-brand')
  palette.accent = read('--chart-accent')
  palette.success = read('--chart-success')
  palette.slate = read('--chart-slate')
  palette.light = read('--chart-light')
}

if (import.meta.client) syncPalette()

let observer: MutationObserver | null = null
onMounted(() => {
  syncPalette()
  observer = new MutationObserver(syncPalette)
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })
})
onBeforeUnmount(() => observer?.disconnect())

function toneColor(tone: ChartTone = 'brand') {
  return palette[tone]
}

const viewWidth = 640
const viewHeight = 360
const plotLeft = 56
const plotRight = 604
const plotTop = 96
const plotBottom = 292
const plotWidth = plotRight - plotLeft
const plotHeight = plotBottom - plotTop

function trimLabel(value: string, max = 12) {
  return value.length > max ? `${value.slice(0, max - 1)}…` : value
}

function niceMax(value: number) {
  if (value <= 0) return 1
  const exponent = Math.floor(Math.log10(value))
  const fraction = value / 10 ** exponent
  const nice = fraction <= 1 ? 1 : fraction <= 2 ? 2 : fraction <= 5 ? 5 : 10
  return nice * 10 ** exponent
}

function compact(value: number) {
  if (Math.abs(value) >= 1_000_000) return `${(value / 1_000_000).toFixed(1).replace(/\.0$/, '')}M`
  if (Math.abs(value) >= 1_000) return `${(value / 1_000).toFixed(1).replace(/\.0$/, '')}K`
  return String(Math.round(value))
}

function formatValue(value: number) {
  if (props.valueKind === 'percent') return `${value.toFixed(1)}%`
  if (props.valueKind === 'naira') {
    return new Intl.NumberFormat('en-NG', {
      style: 'currency',
      currency: 'NGN',
      maximumFractionDigits: 0,
      notation: Math.abs(value) >= 1_000_000 ? 'compact' : 'standard',
    }).format(value)
  }
  return new Intl.NumberFormat('en-NG', { maximumFractionDigits: 1 }).format(value)
}

function axisLabel(value: number) {
  if (props.valueKind === 'percent') return `${Math.round(value)}%`
  if (props.valueKind === 'naira') {
    return new Intl.NumberFormat('en-NG', {
      style: 'currency',
      currency: 'NGN',
      maximumFractionDigits: 0,
      notation: 'compact',
    }).format(value)
  }
  return compact(value)
}

const cartesian = computed(() => {
  const labels = props.labels
  const series = props.series
  const values = series.flatMap((item) => item.values)
  const maxValue = Math.max(0, ...values)
  const yMax = niceMax(maxValue)
  const ticks = [0, 0.25, 0.5, 0.75, 1].map((ratio) => ({
    value: yMax * ratio,
    y: plotBottom - plotHeight * ratio,
  }))
  const count = Math.max(1, labels.length)
  const group = plotWidth / count
  const labelEvery = Math.ceil(count / 8)
  const bars = props.type === 'bar'
    ? series.flatMap((item, seriesIndex) => {
        const barCount = Math.max(1, series.length)
        const barWidth = Math.min(26, (group * 0.68) / barCount)
        return item.values.map((value, index) => {
          const height = maxValue > 0 ? (value / yMax) * plotHeight : 0
          return {
            x: plotLeft + index * group + (group - barWidth * barCount) / 2 + seriesIndex * barWidth,
            y: plotBottom - height,
            width: barWidth,
            height,
            color: toneColor(item.tone),
          }
        })
      })
    : []
  const lines = props.type === 'line'
    ? series.map((item) => ({
        name: item.name,
        color: toneColor(item.tone),
        points: item.values.map((value, index) => ({
          x: plotLeft + (index + 0.5) * group,
          y: plotBottom - (maxValue > 0 ? (value / yMax) * plotHeight : 0),
          value,
        })),
      }))
    : []
  const xLabels = labels
    .map((label, index) => ({
      text: trimLabel(label),
      x: plotLeft + (index + 0.5) * group,
      show: index % labelEvery === 0 || index === labels.length - 1,
    }))
    .filter((label) => label.show)
  const legend = series.map((item, index) => ({
    name: item.name,
    color: toneColor(item.tone),
    x: 340 + index * 132,
  }))

  return {
    ticks,
    bars,
    lines,
    xLabels,
    legend,
    hasData: maxValue > 0 || values.some((value) => value > 0),
  }
})

function polar(cx: number, cy: number, radius: number, angle: number) {
  return { x: cx + radius * Math.cos(angle), y: cy + radius * Math.sin(angle) }
}

function donutArc(cx: number, cy: number, outer: number, inner: number, start: number, end: number) {
  const large = end - start > Math.PI ? 1 : 0
  const p1 = polar(cx, cy, outer, start)
  const p2 = polar(cx, cy, outer, end)
  const p3 = polar(cx, cy, inner, end)
  const p4 = polar(cx, cy, inner, start)
  return `M ${p1.x} ${p1.y} A ${outer} ${outer} 0 ${large} 1 ${p2.x} ${p2.y} L ${p3.x} ${p3.y} A ${inner} ${inner} 0 ${large} 0 ${p4.x} ${p4.y} Z`
}

const pie = computed(() => {
  const items = props.items.filter((item) => item.value > 0)
  const total = items.reduce((sum, item) => sum + item.value, 0)
  const cx = 196
  const cy = 198
  const outer = 96
  const inner = 54
  let angle = -Math.PI / 2
  const slices = items.map((item) => {
    const fraction = total > 0 ? item.value / total : 0
    const start = angle
    const end = angle + fraction * Math.PI * 2
    angle = end
    return {
      label: item.label,
      value: item.value,
      fraction,
      color: toneColor(item.tone),
      path: donutArc(cx, cy, outer, inner, start, end),
    }
  })
  const legend = slices.map((slice, index) => ({
    ...slice,
    y: 118 + index * 36,
  }))
  return { items: slices, total, cx, cy, outer, inner, legend, hasData: total > 0 }
})

const horizontal = computed(() => {
  const items = props.items
  const max = Math.max(0, ...items.map((item) => item.value))
  const yMax = props.valueKind === 'percent'
    ? Math.max(100, max)
    : niceMax(max)
  const barLeft = 196
  const barRight = 556
  const barWidth = barRight - barLeft
  const rowHeight = items.length > 0 ? Math.min(40, (plotBottom - plotTop) / items.length) : 40
  return {
    rows: items.map((item, index) => {
      const y = plotTop + 12 + index * rowHeight
      const width = yMax > 0 ? (item.value / yMax) * barWidth : 0
      return {
        label: trimLabel(item.label, 22),
        valueLabel: formatValue(item.value),
        y,
        width: Math.max(0, width),
        color: toneColor(item.tone),
        trackWidth: barWidth,
      }
    }),
    hasData: items.some((item) => item.value > 0),
  }
})

const svgRef = ref<SVGSVGElement | null>(null)
const exporting = ref(false)
const exportError = ref('')

async function downloadPNG() {
  if (!svgRef.value || exporting.value) return
  exporting.value = true
  exportError.value = ''
  try {
    const clone = svgRef.value.cloneNode(true) as SVGSVGElement
    clone.setAttribute('xmlns', 'http://www.w3.org/2000/svg')
    clone.setAttribute('width', String(viewWidth * 2))
    clone.setAttribute('height', String(viewHeight * 2))
    const markup = new XMLSerializer().serializeToString(clone)
    const svgBlob = new Blob([markup], { type: 'image/svg+xml;charset=utf-8' })
    const svgUrl = URL.createObjectURL(svgBlob)
    const image = new Image()
    await new Promise<void>((resolve, reject) => {
      image.onload = () => resolve()
      image.onerror = () => reject(new Error('Could not render the chart image.'))
      image.src = svgUrl
    })
    const canvas = document.createElement('canvas')
    canvas.width = viewWidth * 2
    canvas.height = viewHeight * 2
    const context = canvas.getContext('2d')
    if (!context) throw new Error('Could not prepare the chart image.')
    context.drawImage(image, 0, 0, canvas.width, canvas.height)
    URL.revokeObjectURL(svgUrl)
    const pngBlob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/png'))
    if (!pngBlob) throw new Error('Could not export the chart image.')
    const link = document.createElement('a')
    const pngUrl = URL.createObjectURL(pngBlob)
    link.href = pngUrl
    link.download = `${props.filename}.png`
    link.click()
    URL.revokeObjectURL(pngUrl)
  } catch (err) {
    exportError.value = err instanceof Error ? err.message : 'Could not export this chart.'
  } finally {
    exporting.value = false
  }
}
</script>

<template>
  <section class="dash-panel flex flex-col rounded-xl border p-4">
    <div class="flex items-start justify-between gap-3">
      <div class="min-w-0">
        <h3 class="text-[13px] font-semibold tracking-[-0.01em]">{{ title }}</h3>
        <p v-if="subtitle" class="mt-0.5 text-[11px] leading-snug text-ink-900/50">{{ subtitle }}</p>
      </div>
      <button
        type="button"
        class="inline-flex min-h-11 shrink-0 cursor-pointer items-center gap-1.5 rounded-lg border border-ink-900/10 px-2.5 py-1.5 text-[11px] font-semibold transition hover:border-brand-300 hover:text-brand-700 disabled:cursor-not-allowed disabled:opacity-50 sm:min-h-9"
        :disabled="exporting"
        :aria-label="`Export ${title} as PNG`"
        @click="downloadPNG"
      >
        <Loader2 v-if="exporting" :size="12" class="animate-spin" />
        <Download v-else :size="12" />
        PNG
      </button>
    </div>
    <p v-if="exportError" role="alert" class="mt-2 text-[11px] text-red-600">{{ exportError }}</p>

    <svg
      ref="svgRef"
      :viewBox="`0 0 ${viewWidth} ${viewHeight}`"
      class="mt-2 h-auto w-full"
      role="img"
      :aria-label="`${title} chart`"
      style="font-family: ui-sans-serif, system-ui, -apple-system, 'Segoe UI', sans-serif"
    >
      <rect :width="viewWidth" :height="viewHeight" :fill="palette.surface" />
      <text :x="28" :y="34" :fill="palette.ink" font-size="17" font-weight="600">{{ title }}</text>
      <text v-if="subtitle" :x="28" :y="54" :fill="palette.muted" font-size="11">{{ subtitle }}</text>

      <template v-if="type === 'bar' || type === 'line'">
        <g v-for="legend in cartesian.legend" :key="legend.name">
          <rect :x="legend.x" y="22" width="10" height="10" rx="2" :fill="legend.color" />
          <text :x="legend.x + 15" y="31" :fill="palette.muted" font-size="10.5">{{ legend.name }}</text>
        </g>
        <g v-for="tick in cartesian.ticks" :key="tick.y">
          <line :x1="plotLeft" :x2="plotRight" :y1="tick.y" :y2="tick.y" :stroke="palette.grid" stroke-width="1" />
          <text :x="plotLeft - 8" :y="tick.y + 3" text-anchor="end" :fill="palette.muted" font-size="10">
            {{ axisLabel(tick.value) }}
          </text>
        </g>
        <line :x1="plotLeft" :x2="plotRight" :y1="plotBottom" :y2="plotBottom" :stroke="palette.grid" stroke-width="1" />

        <template v-if="cartesian.hasData">
          <g v-if="type === 'bar'">
            <rect
              v-for="(bar, index) in cartesian.bars"
              :key="index"
              :x="bar.x"
              :y="bar.y"
              :width="bar.width"
              :height="bar.height"
              :fill="bar.color"
              rx="2"
            />
          </g>
          <g v-else>
            <g v-for="line in cartesian.lines" :key="line.name">
              <polyline
                :points="line.points.map((point) => `${point.x},${point.y}`).join(' ')"
                fill="none"
                :stroke="line.color"
                stroke-width="2.5"
                stroke-linejoin="round"
                stroke-linecap="round"
              />
              <circle
                v-for="(point, index) in line.points"
                :key="index"
                :cx="point.x"
                :cy="point.y"
                r="3"
                :fill="line.color"
              />
            </g>
          </g>
        </template>
        <text v-else :x="viewWidth / 2" :y="plotTop + plotHeight / 2" text-anchor="middle" :fill="palette.muted" font-size="12">
          No data in this period
        </text>

        <text
          v-for="label in cartesian.xLabels"
          :key="label.x"
          :x="label.x"
          :y="plotBottom + 18"
          text-anchor="middle"
          :fill="palette.muted"
          font-size="10"
        >
          {{ label.text }}
        </text>
      </template>

      <template v-else-if="type === 'pie'">
        <template v-if="pie.hasData">
          <circle
            v-if="pie.items.length === 1"
            :cx="pie.cx"
            :cy="pie.cy"
            :r="(pie.outer + pie.inner) / 2"
            fill="none"
            :stroke="pie.items[0]?.color ?? palette.brand"
            :stroke-width="pie.outer - pie.inner"
          />
          <template v-else>
            <path v-for="slice in pie.items" :key="slice.label" :d="slice.path" :fill="slice.color" />
          </template>
          <text :x="pie.cx" :y="pie.cy - 2" text-anchor="middle" :fill="palette.ink" font-size="20" font-weight="600">
            {{ compact(pie.total) }}
          </text>
          <text :x="pie.cx" :y="pie.cy + 16" text-anchor="middle" :fill="palette.muted" font-size="10">total</text>
          <g v-for="slice in pie.legend" :key="slice.label">
            <rect x="336" :y="slice.y - 10" width="11" height="11" rx="2" :fill="slice.color" />
            <text x="354" :y="slice.y" :fill="palette.ink" font-size="11.5">{{ slice.label }}</text>
            <text x="354" :y="slice.y + 14" :fill="palette.muted" font-size="10">
              {{ formatValue(slice.value) }} · {{ (slice.fraction * 100).toFixed(1) }}%
            </text>
          </g>
        </template>
        <text v-else :x="viewWidth / 2" :y="plotTop + plotHeight / 2" text-anchor="middle" :fill="palette.muted" font-size="12">
          No data in this period
        </text>
      </template>

      <template v-else>
        <template v-if="horizontal.hasData">
          <g v-for="row in horizontal.rows" :key="row.label">
            <text x="184" :y="row.y + 13" text-anchor="end" :fill="palette.ink" font-size="11">{{ row.label }}</text>
            <rect x="196" :y="row.y" :width="row.trackWidth" height="18" rx="3" :fill="palette.grid" opacity="0.45" />
            <rect x="196" :y="row.y" :width="row.width" height="18" rx="3" :fill="row.color" />
            <text :x="196 + row.width + 8" :y="row.y + 13" :fill="palette.muted" font-size="10.5">
              {{ row.valueLabel }}
            </text>
          </g>
        </template>
        <text v-else :x="viewWidth / 2" :y="plotTop + plotHeight / 2" text-anchor="middle" :fill="palette.muted" font-size="12">
          No data in this period
        </text>
      </template>
    </svg>
  </section>
</template>
