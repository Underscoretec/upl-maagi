<!--
  Icon Component

  Simple wrapper for Heroicons to provide consistent icon rendering
  across the application. Maps icon names to Heroicon components.
-->
<template>
  <component :is="iconComponent" :class="iconClasses" v-bind="$attrs" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  HomeIcon,
  UsersIcon,
  BuildingOfficeIcon,
  Cog6ToothIcon,
  PlusIcon,
  UserPlusIcon,
  ClipboardDocumentCheckIcon,
  ArrowDownTrayIcon,
  ChevronDownIcon,
  ChevronRightIcon,
  ChartBarIcon,
  DocumentTextIcon,
  CurrencyDollarIcon,
  BarsArrowUpIcon,
  ClipboardDocumentListIcon,
  UserMinusIcon,
  Bars3Icon,
  XMarkIcon,
  MagnifyingGlassIcon,
  BellIcon,
  CheckCircleIcon,
  XCircleIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  EyeIcon,
  PencilIcon,
  TrashIcon,
  KeyIcon,
  CubeIcon,
  ArrowTrendingUpIcon,
  ArrowTrendingDownIcon,
  ArrowPathIcon,
  ClockIcon,
  ArrowUpTrayIcon,
  CalendarIcon,
  UserIcon,
  ShieldCheckIcon,
  WrenchScrewdriverIcon,
  ChatBubbleLeftIcon,
  ReceiptPercentIcon,
  QuestionMarkCircleIcon,
  ArrowRightOnRectangleIcon,
  HeartIcon,
  PuzzlePieceIcon,
  FunnelIcon,
  AdjustmentsHorizontalIcon,
  StarIcon,
  TagIcon,
  MapPinIcon,
  PhoneIcon,
  EnvelopeIcon,
  CalendarDaysIcon,
  BanknotesIcon,
  DocumentDuplicateIcon,
  ArchiveBoxIcon,
  DocumentArrowUpIcon,
  FlagIcon,
  ExclamationCircleIcon,
  CheckIcon,
  MinusIcon,
  FireIcon,
  LightBulbIcon,
  ClipboardIcon,
  CreditCardIcon,
  ChartPieIcon,
  PresentationChartLineIcon,
  BuildingStorefrontIcon,
  TruckIcon,
  CommandLineIcon,
  ServerIcon,
  CloudIcon,
  ComputerDesktopIcon,
  DevicePhoneMobileIcon,
  GlobeAltIcon,
  BookOpenIcon,
  AcademicCapIcon,
  BeakerIcon,
  CameraIcon,
  FilmIcon,
  MusicalNoteIcon,
  PhotoIcon,
  PlayIcon,
  VideoCameraIcon,
  MicrophoneIcon,
  SpeakerWaveIcon,
  HandRaisedIcon,
  FaceSmileIcon,
  GiftIcon,
  RocketLaunchIcon,
  SparklesIcon,
  SunIcon,
  MoonIcon,
  BoltIcon,
  SwatchIcon,
  PaintBrushIcon,
  EllipsisHorizontalIcon,
  ChevronUpIcon,
  ChevronLeftIcon,
  ArrowLeftIcon,
  ArrowRightIcon,
  ArrowUpIcon,
  ArrowDownIcon
} from '@heroicons/vue/24/outline'

// Props
interface IconProps {
  name: string
  size?: 'sm' | 'md' | 'lg'
}

const props = withDefaults(defineProps<IconProps>(), {
  size: 'md'
})

// Icon mapping
const iconMap = {
  // Navigation icons
  'home': HomeIcon,
  'users': UsersIcon,
  'building': BuildingOfficeIcon,
  'settings': Cog6ToothIcon,
  'user-check': CheckCircleIcon,
  'trending-up': ArrowTrendingUpIcon,
  'trending-down': ArrowTrendingDownIcon,
  'refresh-cw': ArrowPathIcon,

  // Action icons
  'plus': PlusIcon,
  'user-plus': UserPlusIcon,
  'clipboard-check': ClipboardDocumentCheckIcon,
  'clipboard-list': ClipboardDocumentListIcon,
  'download': ArrowDownTrayIcon,
  'upload': ArrowUpTrayIcon,
  'user-minus': UserMinusIcon,
  'minus': MinusIcon,
  'check': CheckIcon,

  // UI icons
  'chevron-down': ChevronDownIcon,
  'chevron-right': ChevronRightIcon,
  'chevron-up': ChevronUpIcon,
  'chevron-left': ChevronLeftIcon,
  'arrow-left': ArrowLeftIcon,
  'arrow-right': ArrowRightIcon,
  'arrow-up': ArrowUpIcon,
  'arrow-down': ArrowDownIcon,
  'menu': Bars3Icon,
  'x': XMarkIcon,
  'search': MagnifyingGlassIcon,
  'bell': BellIcon,
  'key': KeyIcon,
  'cube': CubeIcon,
  'ellipsis-horizontal': EllipsisHorizontalIcon,

  // Status icons
  'check-circle': CheckCircleIcon,
  'x-circle': XCircleIcon,
  'alert-triangle': ExclamationTriangleIcon,
  'exclamation-circle': ExclamationCircleIcon,
  'info': InformationCircleIcon,
  'flag': FlagIcon,

  // Time and Date icons
  'clock': ClockIcon,
  'calendar': CalendarIcon,
  'calendar-days': CalendarDaysIcon,

  // User and Auth icons
  'user': UserIcon,
  'shield': ShieldCheckIcon,
  'log-out': ArrowRightOnRectangleIcon,
  'help-circle': QuestionMarkCircleIcon,

  // Content icons
  'bar-chart': ChartBarIcon,
  'chart-pie': ChartPieIcon,
  'presentation-chart-line': PresentationChartLineIcon,
  'target': BarsArrowUpIcon,
  'file-text': DocumentTextIcon,
  'document-text': DocumentTextIcon,
  'document-duplicate': DocumentDuplicateIcon,
  'document-arrow-up': DocumentArrowUpIcon,
  'clipboard': ClipboardIcon,
  'dollar-sign': CurrencyDollarIcon,
  'banknotes': BanknotesIcon,
  'credit-card': CreditCardIcon,
  'receipt': ReceiptPercentIcon,
  'activity': BarsArrowUpIcon,
  'eye': EyeIcon,
  'edit': PencilIcon,
  'trash': TrashIcon,

  // Maintenance and Tools
  'wrench': WrenchScrewdriverIcon,
  'cog': Cog6ToothIcon,
  'adjustments': AdjustmentsHorizontalIcon,
  'filter': FunnelIcon,
  'puzzle': PuzzlePieceIcon,

  // Communication
  'chat-bubble-left': ChatBubbleLeftIcon,
  'envelope': EnvelopeIcon,
  'phone': PhoneIcon,

  // Location and Navigation
  'map-pin': MapPinIcon,
  'building-storefront': BuildingStorefrontIcon,
  'truck': TruckIcon,

  // Technology
  'command-line': CommandLineIcon,
  'server': ServerIcon,
  'cloud': CloudIcon,
  'computer-desktop': ComputerDesktopIcon,
  'device-phone-mobile': DevicePhoneMobileIcon,
  'globe-alt': GlobeAltIcon,

  // Media and Entertainment
  'camera': CameraIcon,
  'film': FilmIcon,
  'musical-note': MusicalNoteIcon,
  'photo': PhotoIcon,
  'play': PlayIcon,
  'video-camera': VideoCameraIcon,
  'microphone': MicrophoneIcon,
  'speaker-wave': SpeakerWaveIcon,

  // Education and Learning
  'book-open': BookOpenIcon,
  'academic-cap': AcademicCapIcon,
  'beaker': BeakerIcon,

  // Emotions and Interactions
  'face-smile': FaceSmileIcon,
  'hand-raised': HandRaisedIcon,
  'heart': HeartIcon,
  'gift': GiftIcon,

  // Effects and Design
  'star': StarIcon,
  'tag': TagIcon,
  'fire': FireIcon,
  'light-bulb': LightBulbIcon,
  'rocket-launch': RocketLaunchIcon,
  'sparkles': SparklesIcon,
  'sun': SunIcon,
  'moon': MoonIcon,
  'bolt': BoltIcon,
  'swatch': SwatchIcon,
  'paint-brush': PaintBrushIcon,

  // Storage and Organization
  'archive-box': ArchiveBoxIcon,

  // Default fallback
  'circle': CubeIcon
}

// Computed properties
const iconComponent = computed(() => {
  return iconMap[props.name] || iconMap['circle']
})

const iconClasses = computed(() => {
  const baseClasses = []

  switch (props.size) {
    case 'sm':
      baseClasses.push('w-4 h-4')
      break
    case 'lg':
      baseClasses.push('w-6 h-6')
      break
    default:
      baseClasses.push('w-5 h-5')
  }

  return baseClasses
})
</script>