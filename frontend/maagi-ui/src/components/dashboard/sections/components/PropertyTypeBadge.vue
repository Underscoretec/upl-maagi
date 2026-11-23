<template>
  <span
    :class="badgeClasses"
    :title="typeDescription"
    :aria-label="typeDescription"
  >
    <component
      :is="typeIcon"
      v-if="showIcon"
      class="type-icon"
      :class="iconClasses"
      :aria-hidden="true"
    />
    <span class="badge-text">{{ typeLabel }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import type { PropertyType } from '@/types/property'
import {
  BuildingOfficeIcon,
  HomeIcon,
  BuildingStorefrontIcon,
  BuildingOffice2Icon,
  MapIcon,
  HomeModernIcon,
  SquaresPlusIcon,
  BuildingLibraryIcon,
  CubeIcon,
  MusicalNoteIcon,
  QuestionMarkCircleIcon
} from '@heroicons/vue/24/outline'

interface Props {
  type: PropertyType
  size?: 'xs' | 'sm' | 'md' | 'lg'
  showIcon?: boolean
  showText?: boolean
  variant?: 'default' | 'compact' | 'minimal'
}

const props = withDefaults(defineProps<Props>(), {
  size: 'sm',
  showIcon: true,
  showText: true,
  variant: 'default'
})

const { t } = useRoleAwareI18n()

const typeConfig = computed(() => {
  const configs: Record<PropertyType, {
    icon: typeof BuildingOfficeIcon
    labelKey: string
    descriptionKey: string
    color: string
    bgColor: string
    textColor: string
    borderColor: string
  }> = {
    residential: {
      icon: HomeIcon,
      labelKey: 'properties.types.residential',
      descriptionKey: 'properties.types.residentialDescription',
      color: 'emerald',
      bgColor: 'bg-emerald-50',
      textColor: 'text-emerald-700',
      borderColor: 'border-emerald-200'
    },
    apartment: {
      icon: BuildingOfficeIcon,
      labelKey: 'properties.types.apartment',
      descriptionKey: 'properties.types.apartmentDescription',
      color: 'blue',
      bgColor: 'bg-blue-50',
      textColor: 'text-blue-700',
      borderColor: 'border-blue-200'
    },
    house: {
      icon: HomeIcon,
      labelKey: 'properties.types.house',
      descriptionKey: 'properties.types.houseDescription',
      color: 'green',
      bgColor: 'bg-green-50',
      textColor: 'text-green-700',
      borderColor: 'border-green-200'
    },
    villa: {
      icon: HomeModernIcon,
      labelKey: 'properties.types.villa',
      descriptionKey: 'properties.types.villaDescription',
      color: 'amber',
      bgColor: 'bg-amber-50',
      textColor: 'text-amber-700',
      borderColor: 'border-amber-200'
    },
    studio: {
      icon: SquaresPlusIcon,
      labelKey: 'properties.types.studio',
      descriptionKey: 'properties.types.studioDescription',
      color: 'cyan',
      bgColor: 'bg-cyan-50',
      textColor: 'text-cyan-700',
      borderColor: 'border-cyan-200'
    },
    building: {
      icon: BuildingLibraryIcon,
      labelKey: 'properties.types.building',
      descriptionKey: 'properties.types.buildingDescription',
      color: 'slate',
      bgColor: 'bg-slate-50',
      textColor: 'text-slate-700',
      borderColor: 'border-slate-200'
    },
    concession: {
      icon: MapIcon,
      labelKey: 'properties.types.concession',
      descriptionKey: 'properties.types.concessionDescription',
      color: 'lime',
      bgColor: 'bg-lime-50',
      textColor: 'text-lime-700',
      borderColor: 'border-lime-200'
    },
    commercial: {
      icon: BuildingStorefrontIcon,
      labelKey: 'properties.types.commercial',
      descriptionKey: 'properties.types.commercialDescription',
      color: 'purple',
      bgColor: 'bg-purple-50',
      textColor: 'text-purple-700',
      borderColor: 'border-purple-200'
    },
    land: {
      icon: MapIcon,
      labelKey: 'properties.types.land',
      descriptionKey: 'properties.types.landDescription',
      color: 'yellow',
      bgColor: 'bg-yellow-50',
      textColor: 'text-yellow-700',
      borderColor: 'border-yellow-200'
    },
    office: {
      icon: BuildingOffice2Icon,
      labelKey: 'properties.types.office',
      descriptionKey: 'properties.types.officeDescription',
      color: 'indigo',
      bgColor: 'bg-indigo-50',
      textColor: 'text-indigo-700',
      borderColor: 'border-indigo-200'
    },
    warehouse: {
      icon: CubeIcon,
      labelKey: 'properties.types.warehouse',
      descriptionKey: 'properties.types.warehouseDescription',
      color: 'stone',
      bgColor: 'bg-stone-50',
      textColor: 'text-stone-700',
      borderColor: 'border-stone-200'
    },
    retail: {
      icon: BuildingStorefrontIcon,
      labelKey: 'properties.types.retail',
      descriptionKey: 'properties.types.retailDescription',
      color: 'pink',
      bgColor: 'bg-pink-50',
      textColor: 'text-pink-700',
      borderColor: 'border-pink-200'
    },
    venue: {
      icon: MusicalNoteIcon,
      labelKey: 'properties.types.venue',
      descriptionKey: 'properties.types.venueDescription',
      color: 'rose',
      bgColor: 'bg-rose-50',
      textColor: 'text-rose-700',
      borderColor: 'border-rose-200'
    },
    unknown: {
      icon: QuestionMarkCircleIcon,
      labelKey: 'properties.types.unknown',
      descriptionKey: 'properties.types.unknownDescription',
      color: 'gray',
      bgColor: 'bg-gray-50',
      textColor: 'text-gray-700',
      borderColor: 'border-gray-200'
    }
  }
  return configs[props.type] || configs.unknown
})

const typeIcon = computed(() => typeConfig.value.icon)
const typeLabel = computed(() => t(typeConfig.value.labelKey))
const typeDescription = computed(() => t(typeConfig.value.descriptionKey))

const badgeClasses = computed(() => {
  const config = typeConfig.value
  const baseClasses = [
    'inline-flex items-center font-medium rounded-full transition-colors'
  ]

  // Size classes
  const sizeClasses = {
    xs: 'px-2 py-0.5 text-xs',
    sm: 'px-2.5 py-0.5 text-xs',
    md: 'px-3 py-1 text-sm',
    lg: 'px-4 py-1 text-base'
  }

  // Variant classes
  const variantClasses = {
    default: [config.bgColor, config.textColor, 'border', config.borderColor],
    compact: [config.bgColor, config.textColor],
    minimal: [config.textColor, 'bg-transparent']
  }

  return [
    ...baseClasses,
    sizeClasses[props.size],
    ...variantClasses[props.variant]
  ]
})

const iconClasses = computed(() => {
  const sizeClasses = {
    xs: 'h-3 w-3',
    sm: 'h-3.5 w-3.5',
    md: 'h-4 w-4',
    lg: 'h-5 w-5'
  }

  const spacing = props.showText && props.showIcon ? {
    xs: 'mr-1',
    sm: 'mr-1',
    md: 'mr-1.5',
    lg: 'mr-2'
  } : {}

  return [
    sizeClasses[props.size],
    spacing[props.size] || ''
  ]
})
</script>

<style scoped>
.type-icon {
  flex-shrink: 0;
}

.badge-text {
  white-space: nowrap;
}

/* High contrast mode support */
@media (prefers-contrast: high) {
  .inline-flex {
    border-width: 2px;
  }
}

/* Reduced motion support */
@media (prefers-reduced-motion: reduce) {
  .transition-colors {
    transition: none;
  }
}
</style>