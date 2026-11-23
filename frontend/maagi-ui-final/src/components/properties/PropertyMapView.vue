<template>
  <div class="flex w-full h-full min-h-0">
    <!-- Sidebar: list of properties (click to pan + open popup) -->
    <aside
      v-if="propertiesWithLocation.length > 0"
      class="w-72 shrink-0 border-r border-[#E2E8F0] bg-[#FAFBFC] flex flex-col overflow-hidden"
    >
      <div class="p-3 border-b border-[#E2E8F0]">
        <h3 class="text-sm font-semibold text-[#0F172A]">
          {{ sidebarTitle }}
        </h3>
      </div>
      <div class="flex-1 overflow-y-auto p-2 space-y-1">
        <button
          v-for="property in propertiesWithLocation"
          :key="property.id"
          type="button"
          :class="[
            'w-full text-left p-3 rounded-lg transition-colors',
            selectedPropertyId === property.id
              ? 'bg-primary text-white shadow-sm'
              : 'hover:bg-[#F1F5F9] text-[#0F172A]',
          ]"
          @click="focusProperty(property)"
        >
          <p class="font-medium text-sm truncate">{{ property.title }}</p>
          <p class="text-xs truncate mt-0.5" :class="selectedPropertyId === property.id ? 'text-white/90' : 'text-[#64748B]'">
            {{ formatAddress(property) }}
          </p>
          <span
            class="inline-flex items-center mt-1.5 px-2 py-0.5 rounded text-xs font-medium"
            :class="selectedPropertyId === property.id ? 'bg-white/20 text-white' : getStatusBadgeClass(property.property_status)"
          >
            {{ translateStatus(property.property_status) }}
          </span>
        </button>
      </div>
    </aside>

    <!-- Map or empty state -->
    <div class="flex-1 relative min-w-0 min-h-0">
      <!-- Empty state: no properties with GPS -->
      <div
        v-if="propertiesWithLocation.length === 0"
        class="absolute inset-0 flex flex-col items-center justify-center bg-[#F8FAFC] border border-[#E2E8F0] rounded-r-lg p-8 text-center"
      >
        <div class="w-16 h-16 rounded-full bg-[#E2E8F0] flex items-center justify-center mb-4">
          <MapPin class="w-8 h-8 text-[#64748B]" />
        </div>
        <h3 class="text-lg font-semibold text-[#0F172A] mb-1">
          {{ t('features.properties.map.noMapData') || t('common.viewMode.noMapData', 'No map data') }}
        </h3>
        <p class="text-sm text-[#64748B] max-w-sm">
          {{ t('features.properties.map.noMapDataDescription') || t('common.viewMode.noMapDataDescription', 'Properties need GPS coordinates to show on the map. Add latitude/longitude in property details.') }}
        </p>
        <p v-if="properties.length > 0" class="text-xs text-[#94A3B8] mt-2">
          {{ t('features.properties.map.someWithoutCoordinates', { total: properties.length }) || `${properties.length} property(ies) without coordinates` }}
        </p>
      </div>

      <!-- Map -->
      <l-map
        v-else
        ref="mapRef"
        :zoom="zoom"
        :center="center"
        :options="{ zoomControl: true }"
        class="w-full h-full"
        style="z-index: 0"
        @ready="onMapReady"
      >
        <!-- Three selectable basemaps. l-control-layers below renders the picker. -->
        <l-tile-layer
          v-for="layer in baseLayers"
          :key="layer.name"
          :url="layer.url"
          :attribution="layer.attribution"
          :name="layer.name"
          :visible="layer.visible"
          layer-type="base"
        />

        <!-- Top-right control: switch basemaps without leaving the map. -->
        <l-control-layers position="topright" />
        <!-- Bottom-left distance scale: a tiny detail that signals "premium". -->
        <l-control-scale position="bottomleft" :imperial="false" />

        <l-marker
          v-for="property in propertiesWithLocation"
          :key="property.id"
          :ref="(el) => setMarkerRef(property.id, el)"
          :lat-lng="[property.gps.latitude, property.gps.longitude]"
          :icon="(selectedPropertyId === property.id ? selectedMarkerIcon : defaultMarkerIcon) as unknown as L.Icon"
          @click="onMarkerClick(property)"
        >
          <!--
            Hover tooltip — shows property title + status without requiring
            a click. Hidden when popup is open (otherwise both stack).
          -->
          <l-tooltip :options="{ direction: 'top', offset: [0, -8], opacity: 0.95 }">
            <div class="map-tooltip">
              <div class="map-tooltip__title">{{ property.title }}</div>
              <div class="map-tooltip__meta">
                <span
                  class="map-tooltip__dot"
                  :style="{ backgroundColor: getStatusDotColor(property.property_status) }"
                />
                <span>{{ translateStatus(property.property_status) }}</span>
                <template v-if="property.property_type">
                  <span class="map-tooltip__sep">·</span>
                  <span class="capitalize">{{ property.property_type }}</span>
                </template>
              </div>
            </div>
          </l-tooltip>
          <l-popup :options="popupOptions">
            <div
              class="w-72 bg-white rounded-xl shadow-xl overflow-hidden border border-slate-100 font-sans cursor-pointer"
              @click="viewProperty(property.id)"
            >
              <!-- 16:9 Image or placeholder -->
              <div class="relative h-32 bg-slate-100 group">
                <img
                  v-if="getPrimaryImageUrl(property)"
                  :src="getPrimaryImageUrl(property) ?? ''"
                  class="w-full h-full object-cover"
                  alt=""
                />
                <div
                  v-else
                  class="w-full h-full flex items-center justify-center bg-slate-50"
                >
                  <Icon icon="mdi:home-outline" :size="40" class="text-slate-300" />
                </div>
                <!-- Status badge on image -->
                <div class="absolute top-2 left-2">
                  <span
                    class="inline-flex items-center px-2 py-1 rounded text-[10px] font-bold bg-white/95 shadow-sm backdrop-blur-sm"
                    :class="getStatusBadgeOverlayClass(property.property_status)"
                  >
                    {{ translateStatus(property.property_status).toUpperCase() }}
                  </span>
                </div>
              </div>

              <div class="p-3">
                <h3 class="text-sm font-semibold text-slate-900 truncate">
                  {{ property.title }}
                </h3>
                <p class="text-xs text-slate-500 mt-1 line-clamp-1">
                  {{ formatAddress(property) }}
                </p>
                <!-- Property type: capitalized + icon -->
                <div class="flex items-center gap-1.5 mt-1.5 text-xs text-slate-500">
                  <Icon icon="mdi:domain" :size="14" class="shrink-0 text-slate-400" />
                  <span class="capitalize">{{ property.property_type || '—' }}</span>
                </div>

                <!-- Stats row: Bed • Bath • Area (teal-600 icons) -->
                <div class="flex items-center flex-wrap gap-x-3 gap-y-1 mt-3 text-xs text-slate-600">
                  <div v-if="property.characteristics?.bedrooms != null" class="flex items-center gap-1">
                    <Icon icon="lucide:bed" :size="14" class="text-primary shrink-0" />
                    <span class="font-medium">{{ property.characteristics.bedrooms }}</span>
                  </div>
                  <span v-if="property.characteristics?.bedrooms != null && (property.characteristics?.bathrooms != null || property.characteristics?.total_area != null)" class="w-px h-3 bg-slate-200 shrink-0" />
                  <div v-if="property.characteristics?.bathrooms != null" class="flex items-center gap-1">
                    <Icon icon="lucide:bath" :size="14" class="text-primary shrink-0" />
                    <span class="font-medium">{{ property.characteristics.bathrooms }}</span>
                  </div>
                  <span v-if="(property.characteristics?.bedrooms != null || property.characteristics?.bathrooms != null) && property.characteristics?.total_area != null" class="w-px h-3 bg-slate-200 shrink-0" />
                  <div v-if="property.characteristics?.total_area != null" class="flex items-center gap-1">
                    <Icon icon="lucide:square" :size="14" class="text-primary shrink-0" />
                    <span class="font-medium">{{ property.characteristics.total_area }}m²</span>
                  </div>
                  <span v-if="!hasStats(property)" class="text-slate-400 text-[10px] uppercase tracking-wider font-semibold">—</span>
                </div>

                <!-- Compact action -->
                <button
                  type="button"
                  class="mt-3 w-full py-2 bg-primary-700 hover:bg-primary-700 text-white text-xs font-medium rounded-lg transition-colors flex items-center justify-center gap-1.5"
                  @click.stop="viewProperty(property.id)"
                >
                  <span>{{ t('features.properties.map.viewProperty', 'View Property') }}</span>
                  <Icon icon="lucide:arrow-right" :size="12" />
                </button>
              </div>
            </div>
          </l-popup>
        </l-marker>
      </l-map>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { MapPin } from 'lucide-vue-next'
import {
  LMap,
  LTileLayer,
  LMarker,
  LPopup,
  LTooltip,
  LControlLayers,
  LControlScale,
} from '@vue-leaflet/vue-leaflet'
import 'leaflet/dist/leaflet.css'
import type { Property } from '@/types/property'
import L from 'leaflet'
import Icon from '@/components/ui/Icon.vue'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'
import { propertyApi } from '@/services/propertyApi'

/**
 * Brand pin — uses CSS custom properties so it tracks the active theme
 * (Stripe purple in current design system). Two variants:
 *   - default: 28×36 pin
 *   - selected: 36×46 pin with a soft pulsing halo to draw attention
 *
 * We deliberately avoid inline `margin-left/-top` on the html wrapper —
 * Leaflet positions the icon via `iconAnchor`, so a redundant CSS offset
 * shifts the pin away from the actual click point (and at certain zooms
 * pushes it off-canvas, making it look "not showing").
 */
const buildMarkerIcon = (selected: boolean): L.DivIcon => {
  const w = selected ? 36 : 28
  const h = selected ? 46 : 36
  const halo = selected
    ? `<span class="map-pin__halo"></span>`
    : ''
  return L.divIcon({
    className: `maagi-pin${selected ? ' maagi-pin--selected' : ''}`,
    html: `
      <span class="map-pin">
        ${halo}
        <svg width="${w}" height="${h}" viewBox="0 0 24 36" xmlns="http://www.w3.org/2000/svg" class="map-pin__svg">
          <path fill="currentColor" d="M12 0C5.4 0 0 5.4 0 12c0 10.5 12 24 12 24s12-13.5 12-24C24 5.4 18.6 0 12 0z"/>
          <circle fill="white" cx="12" cy="12" r="5.5"/>
        </svg>
      </span>
    `,
    iconSize: [w, h],
    iconAnchor: [w / 2, h],
    popupAnchor: [0, -h + 4],
  })
}

const defaultMarkerIcon = buildMarkerIcon(false)
const selectedMarkerIcon = buildMarkerIcon(true)

const popupOptions = { minWidth: 288, maxWidth: 288 }

interface Props {
  properties: Property[]
}

const props = defineProps<Props>()
const router = useRouter()
const { t } = useTranslation()

/**
 * vue-leaflet ref shape changed across versions:
 *   - v0.7.x and earlier: ref exposed `mapObject` / `mapObject`
 *   - v0.10.x (current): ref exposes `leafletObject`
 * Accept either so this component is resilient to upgrades.
 */
type LeafletRef<T> = { leafletObject?: T; mapObject?: T } | null
const mapRef = ref<LeafletRef<L.Map>>(null)
const markerRefs = ref<Record<string, LeafletRef<L.Marker>>>({})
const selectedPropertyId = ref<string | null>(null)

const getLeafletInstance = <T,>(ref: LeafletRef<T>): T | null => {
  if (!ref) return null
  return (ref.leafletObject ?? ref.mapObject) ?? null
}

/**
 * Three basemap presets selectable from the in-map layer switcher
 * (top-right control). The user picks the look that fits their context:
 *   - Voyager: clean, modern, our default — premium SaaS feel
 *   - Satellite: Esri imagery — useful when scouting a real address
 *   - Dark:     low-contrast night theme — good for dark-mode dashboards
 *
 * All three use community/free providers that don't require API keys.
 */
const osmAttribution =
  '&copy; <a target="_blank" href="http://osm.org/copyright">OpenStreetMap</a> contributors'
const cartoAttribution = '&copy; <a target="_blank" href="https://carto.com/attributions">CARTO</a>'
const esriAttribution =
  'Tiles &copy; Esri &mdash; Source: Esri, Maxar, Earthstar Geographics, and the GIS User Community'

const baseLayers = [
  {
    name: 'Voyager',
    url: 'https://{s}.basemaps.cartocdn.com/rastertiles/voyager/{z}/{x}/{y}.png',
    attribution: `${osmAttribution} &copy; ${cartoAttribution}`,
    visible: true,
  },
  {
    name: 'Satellite',
    url: 'https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}',
    attribution: esriAttribution,
    visible: false,
  },
  {
    name: 'Dark',
    url: 'https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}.png',
    attribution: `${osmAttribution} &copy; ${cartoAttribution}`,
    visible: false,
  },
] as const

const zoom = ref(10)
const center = ref<[number, number]>([14.7167, -17.4677])

function setMarkerRef(id: string, el: unknown) {
  if (el && typeof el === 'object' && el !== null && ('leafletObject' in el || 'mapObject' in el)) {
    markerRefs.value[id] = el as LeafletRef<L.Marker>
  } else if (el == null) {
    markerRefs.value[id] = null
  }
}

const propertiesWithLocation = computed(() => {
  return props.properties.filter(
    (p) =>
      p.gps &&
      typeof p.gps.latitude === 'number' &&
      typeof p.gps.longitude === 'number' &&
      !isNaN(p.gps.latitude) &&
      !isNaN(p.gps.longitude) &&
      p.gps.latitude !== 0 &&
      p.gps.longitude !== 0
  )
})

const sidebarTitle = computed(() => {
  const count = propertiesWithLocation.value.length
  const out = t('features.properties.map.propertiesOnMap', { count })
  return typeof out === 'string' ? out : `${count} on map`
})

const calculateCenter = () => {
  if (propertiesWithLocation.value.length === 0) {
    return [14.7167, -17.4677] as [number, number]
  }
  if (propertiesWithLocation.value.length === 1) {
    const prop = propertiesWithLocation.value[0]
    if (prop?.gps) return [prop.gps.latitude, prop.gps.longitude] as [number, number]
  }
  const lats = propertiesWithLocation.value.map((p) => p.gps!.latitude)
  const lngs = propertiesWithLocation.value.map((p) => p.gps!.longitude)
  return [(Math.min(...lats) + Math.max(...lats)) / 2, (Math.min(...lngs) + Math.max(...lngs)) / 2] as [number, number]
}

function focusProperty(property: Property) {
  const map = getLeafletInstance(mapRef.value)
  if (!property?.gps || !map) return
  selectedPropertyId.value = property.id
  void ensurePropertyImages(property)
  const latLng: [number, number] = [property.gps.latitude, property.gps.longitude]
  // flyTo for a smooth, animated transition (vs setView's instant jump).
  // Duration kept short so it feels responsive, not theatrical.
  map.flyTo(latLng, 15, { duration: 0.7, easeLinearity: 0.25 })
  nextTick(() => {
    const marker = getLeafletInstance(markerRefs.value[property.id] ?? null)
    if (marker) marker.openPopup()
  })
}

const onMapReady = () => {
  if (propertiesWithLocation.value.length === 0) return
  if (propertiesWithLocation.value.length === 1) {
    const prop = propertiesWithLocation.value[0]
    if (prop?.gps) {
      center.value = [prop.gps.latitude, prop.gps.longitude]
      zoom.value = 14
      nextTick(() => {
        getLeafletInstance(mapRef.value)?.setView([prop.gps!.latitude, prop.gps!.longitude], 14)
      })
    }
    return
  }
  center.value = calculateCenter()
  nextTick(() => {
    const map = getLeafletInstance(mapRef.value)
    if (!map) return
    const bounds = L.latLngBounds(
      propertiesWithLocation.value.map((p) => [p.gps!.latitude, p.gps!.longitude] as [number, number])
    )
    map.fitBounds(bounds, { padding: [80, 80], maxZoom: 15 })
  })
}

watch(
  () => props.properties,
  () => {
    if (propertiesWithLocation.value.length === 0) return
    selectedPropertyId.value = null
    if (propertiesWithLocation.value.length === 1) {
      const prop = propertiesWithLocation.value[0]
      if (prop?.gps) {
        center.value = [prop.gps.latitude, prop.gps.longitude]
        zoom.value = 14
        nextTick(() => {
          getLeafletInstance(mapRef.value)?.setView([prop.gps!.latitude, prop.gps!.longitude], 14)
        })
      }
      return
    }
    center.value = calculateCenter()
    nextTick(() => {
      const map = getLeafletInstance(mapRef.value)
      if (!map) return
      const bounds = L.latLngBounds(
        propertiesWithLocation.value.map((p) => [p.gps!.latitude, p.gps!.longitude] as [number, number])
      )
      map.fitBounds(bounds, { padding: [80, 80], maxZoom: 15 })
    })
  },
  { deep: true }
)

/**
 * Cache of property-id → primary image URL fetched lazily when popups open.
 * The list response from /api/v1/properties typically omits the heavier
 * `images[]` array to keep list payloads small, so we top-up on demand.
 */
const lazyImages = ref<Record<string, string | null>>({})
const imageFetchInFlight = new Set<string>()

function getPrimaryImageUrl(property: Property): string | null {
  // 1. If the list response did include images, use them
  const images = property?.images
  if (images?.length) {
    const primary = images.find((img) => img.is_primary) ?? images[0]
    return buildAuthenticatedFileUrl(primary?.thumbnail_url || primary?.image_url) || null
  }
  // 2. Otherwise fall through to the lazy cache populated by ensurePropertyImages()
  return lazyImages.value[property.id] ?? null
}

async function ensurePropertyImages(property: Property): Promise<void> {
  if (property?.images?.length) return
  if (lazyImages.value[property.id]) return
  if (imageFetchInFlight.has(property.id)) return
  imageFetchInFlight.add(property.id)
  try {
    const full = await propertyApi.getPropertyById(property.id)
    const images = full?.images
    if (images?.length) {
      const primary = images.find((img) => img.is_primary) ?? images[0]
      lazyImages.value[property.id] =
        buildAuthenticatedFileUrl(primary?.thumbnail_url || primary?.image_url) || null
    } else {
      lazyImages.value[property.id] = null
    }
  } catch {
    lazyImages.value[property.id] = null
  } finally {
    imageFetchInFlight.delete(property.id)
  }
}

function hasStats(property: Property): boolean {
  const c = property?.characteristics
  return c?.bedrooms != null || c?.bathrooms != null || c?.total_area != null
}

const formatAddress = (property: Property) => {
  const parts = []
  if (property.address?.street) parts.push(property.address.street)
  if (property.neighborhood) parts.push(property.neighborhood)
  if (property.city) parts.push(property.city)
  return parts.join(', ') || (t('features.properties.map.addressNotAvailable') || 'Address not available')
}

const translateStatus = (status: string) => {
  const statusMap: Record<string, string> = {
    available: 'Available',
    rented: 'Rented',
    sold: 'Sold',
    under_construction: 'Under Construction',
    maintenance: 'Maintenance',
  }
  return statusMap[status] || status
}

const getStatusBadgeClass = (status: string) => {
  const classMap: Record<string, string> = {
    available: 'bg-green-100 text-green-800 border-green-200',
    rented: 'bg-primary-100 text-primary-700 border-primary-200',
    sold: 'bg-zinc-100 text-zinc-800 border-zinc-200',
    under_construction: 'bg-yellow-100 text-yellow-800 border-yellow-200',
    maintenance: 'bg-red-100 text-red-800 border-red-200',
  }
  return classMap[status] || 'bg-zinc-100 text-zinc-800 border-zinc-200'
}

/** Compact dot color used in the hover tooltip — picks the most "alive" hue per status. */
const getStatusDotColor = (status: string) => {
  const map: Record<string, string> = {
    available: '#22c55e',         // green-500
    rented: '#533afd',            // primary purple
    sold: '#71717a',              // zinc-500
    under_construction: '#f59e0b',// amber-500
    maintenance: '#ef4444',       // red-500
    inactive: '#a1a1aa',          // zinc-400
    draft: '#94a3b8',             // slate-400
    partially_rented: '#06b6d4',  // cyan-500
  }
  return map[status] || '#94a3b8'
}

/** For floating badge on image (semi-transparent pill) */
const getStatusBadgeOverlayClass = (status: string) => {
  const classMap: Record<string, string> = {
    available: 'text-green-700',
    rented: 'text-primary-700',
    sold: 'text-zinc-700',
    under_construction: 'text-amber-700',
    maintenance: 'text-red-700',
  }
  return classMap[status] || 'text-slate-700'
}

const onMarkerClick = (property: Property) => {
  selectedPropertyId.value = property.id
  // Lazy-fetch the image so the popup shows a real thumbnail rather than
  // falling back to the placeholder icon when the list response stripped images.
  void ensurePropertyImages(property)
}

const viewProperty = (propertyId: string) => {
  router.push(`/properties/${propertyId}`)
}
</script>

<style>
/*
 * Map pin styling. Lives in a global (non-scoped) block because Leaflet
 * inserts marker DOM outside the component tree, so scoped styles wouldn't
 * apply. We rely on the .maagi-pin class set on each L.divIcon.
 */
.maagi-pin {
  /* Inherit theme primary so theme swaps propagate without code changes. */
  color: var(--primary, #533afd);
}

.maagi-pin .map-pin {
  position: relative;
  display: inline-block;
  transition: transform 180ms ease-out, filter 180ms ease-out;
  filter: drop-shadow(0 2px 4px rgba(50, 50, 93, 0.18));
}

.maagi-pin .map-pin__svg {
  position: relative;
  z-index: 1;
  transition: transform 180ms ease-out;
}

/* Subtle lift on hover */
.maagi-pin:hover .map-pin {
  transform: translateY(-2px);
  filter: drop-shadow(0 6px 12px rgba(50, 50, 93, 0.28));
}

/* Selected pin: bigger, with a pulsing halo around its base */
.maagi-pin--selected .map-pin__svg {
  transform: translateY(-2px);
}

.maagi-pin--selected .map-pin__halo {
  position: absolute;
  left: 50%;
  bottom: 0;
  transform: translate(-50%, 50%);
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: var(--primary, #533afd);
  opacity: 0.25;
  animation: maagi-pin-pulse 1.6s cubic-bezier(0.4, 0, 0.2, 1) infinite;
  pointer-events: none;
}

@keyframes maagi-pin-pulse {
  0% {
    transform: translate(-50%, 50%) scale(0.6);
    opacity: 0.45;
  }
  70% {
    transform: translate(-50%, 50%) scale(1.6);
    opacity: 0;
  }
  100% {
    transform: translate(-50%, 50%) scale(1.6);
    opacity: 0;
  }
}

/* Soften Leaflet's popup chrome to match the design system */
.leaflet-popup-content-wrapper {
  border-radius: 12px !important;
  box-shadow: 0 10px 30px -10px rgba(50, 50, 93, 0.25), 0 4px 12px -4px rgba(0, 0, 0, 0.05) !important;
  padding: 0 !important;
  overflow: hidden;
}

.leaflet-popup-content {
  margin: 0 !important;
  padding: 0 !important;
}

.leaflet-popup-tip {
  box-shadow: 0 2px 4px rgba(50, 50, 93, 0.12) !important;
}

/* ─── Hover tooltip ─────────────────────────────────────────────────── */
.leaflet-tooltip.leaflet-tooltip-top,
.leaflet-tooltip {
  background: #0f172a !important;
  color: #ffffff !important;
  border: none !important;
  border-radius: 8px !important;
  padding: 0 !important;
  box-shadow: 0 8px 20px -8px rgba(15, 23, 42, 0.45) !important;
  font-family: inherit !important;
}

.leaflet-tooltip:before {
  border-top-color: #0f172a !important;
}

.map-tooltip {
  padding: 8px 10px;
  min-width: 140px;
}

.map-tooltip__title {
  font-size: 12px;
  font-weight: 600;
  color: #ffffff;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 240px;
}

.map-tooltip__meta {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 4px;
  font-size: 11px;
  color: rgba(255, 255, 255, 0.75);
}

.map-tooltip__dot {
  display: inline-block;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}

.map-tooltip__sep {
  opacity: 0.4;
}

/* ─── Layer switcher / scale control polish ────────────────────────── */
.leaflet-control-layers {
  border: 1px solid #e5e7eb !important;
  border-radius: 10px !important;
  box-shadow: 0 4px 12px -2px rgba(50, 50, 93, 0.12), 0 2px 4px rgba(0, 0, 0, 0.04) !important;
  padding: 4px !important;
  background: #ffffff !important;
}

.leaflet-control-layers-toggle {
  width: 36px !important;
  height: 36px !important;
  border-radius: 8px !important;
  background-size: 20px 20px !important;
}

.leaflet-control-layers-expanded {
  padding: 10px 14px !important;
  font-size: 13px;
}

.leaflet-control-layers label {
  display: flex !important;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
  cursor: pointer;
  color: #0f172a;
}

.leaflet-control-layers label:last-child { margin-bottom: 0; }

.leaflet-control-scale-line {
  background: rgba(255, 255, 255, 0.92) !important;
  border: 1px solid #e5e7eb !important;
  border-top: none !important;
  color: #0f172a !important;
  font-size: 11px !important;
  padding: 1px 6px !important;
  border-radius: 0 0 6px 6px;
  box-shadow: 0 2px 4px rgba(50, 50, 93, 0.08);
}
</style>
