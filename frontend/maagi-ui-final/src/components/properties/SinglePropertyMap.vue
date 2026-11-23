<template>
  <div class="relative w-full h-full">
    <l-map
      ref="map"
      :zoom="zoom"
      :center="center"
      :options="{ zoomControl: true }"
      style="height: 100%; width: 100%; z-index: 0"
      @ready="onMapReady"
    >
      <l-tile-layer
        :url="tileLayerUrl"
        :attribution="attribution"
        layer-type="base"
        name="OpenStreetMap"
      ></l-tile-layer>

      <l-marker
        v-if="property && property.gps"
        :lat-lng="[property.gps.latitude, property.gps.longitude]"
      >
        <l-popup>
          <div class="p-2 min-w-[200px]">
            <h3 class="font-semibold text-sm mb-1">{{ property.title }}</h3>
            <p class="text-xs text-muted-foreground mb-2">
              {{ formatAddress(property) }}
            </p>
            <div class="flex items-center gap-2 mb-2">
              <span
                class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                :class="getStatusBadgeClass(property.property_status)"
              >
                {{ translateStatus(property.property_status) }}
              </span>
              <span class="text-xs text-muted-foreground">
                {{ property.property_type }}
              </span>
            </div>
            <div class="flex items-center gap-4 text-xs text-muted-foreground">
              <span v-if="property.characteristics?.bedrooms">
                🛏️ {{ property.characteristics.bedrooms }} bed
              </span>
              <span v-if="property.characteristics?.bathrooms">
                🛁 {{ property.characteristics.bathrooms }} bath
              </span>
            </div>
          </div>
        </l-popup>
      </l-marker>
    </l-map>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import { LMap, LTileLayer, LMarker, LPopup } from '@vue-leaflet/vue-leaflet'
import 'leaflet/dist/leaflet.css'
import type { Property } from '@/types/property'
import L from 'leaflet'

// Fix for marker icons in webpack
import iconRetinaUrl from 'leaflet/dist/images/marker-icon-2x.png'
import iconUrl from 'leaflet/dist/images/marker-icon.png'
import shadowUrl from 'leaflet/dist/images/marker-shadow.png'

delete (L.Icon.Default.prototype as unknown as { _getIconUrl: unknown })._getIconUrl
L.Icon.Default.mergeOptions({
  iconRetinaUrl,
  iconUrl,
  shadowUrl,
})

interface Props {
  property: Property | null
}

const props = defineProps<Props>()
const map = ref()

const tileLayerUrl = 'https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png'
const attribution =
  '&copy; <a target="_blank" href="http://osm.org/copyright">OpenStreetMap</a> contributors'

// Use a more reasonable zoom level for single property (not too zoomed in)
const zoom = ref(14)
const center = computed<[number, number]>(() => {
  if (props.property?.gps) {
    return [props.property.gps.latitude, props.property.gps.longitude]
  }
  return [14.7167, -17.4677] // Default to Dakar, Senegal
})

const onMapReady = () => {
  if (props.property?.gps && map.value?.mapObject) {
    nextTick(() => {
      map.value.mapObject.setView(
        [props.property?.gps.latitude, props.property?.gps.longitude],
        14 // Zoom level 14 shows more context around the property
      )
    })
  }
}

watch(
  () => props.property,
  (newProperty) => {
    if (newProperty?.gps && map.value?.mapObject) {
      nextTick(() => {
        map.value.mapObject.setView(
          [newProperty.gps.latitude, newProperty.gps.longitude],
          14 // Zoom level 14 shows more context around the property
        )
      })
    }
  },
  { deep: true }
)

const formatAddress = (property: Property) => {
  const parts = []
  if (property.address?.street) parts.push(property.address.street)
  if (property.neighborhood) parts.push(property.neighborhood)
  if (property.city) parts.push(property.city)
  return parts.join(', ') || 'Address not available'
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
</script>

