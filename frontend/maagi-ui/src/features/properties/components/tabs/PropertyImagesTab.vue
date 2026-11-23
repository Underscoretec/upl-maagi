<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { propertyApi } from '@/services/propertyApi'
import FilePreviewModal from '@/features/documents/components/FilePreviewModal.vue'
import type { Property, PropertyImage } from '@/types/property'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'
import {
  PhotoIcon,
  StarIcon,
  TrashIcon,
  ArrowUpTrayIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'
import { StarIcon as StarIconSolid } from '@heroicons/vue/24/solid'

const props = defineProps<{
  property: Property
}>()

const emit = defineEmits<{
  refresh: []
}>()

const { t } = useI18n()

const isUploading = ref(false)
const uploadError = ref<string | null>(null)
const actionError = ref<string | null>(null)
const confirmDeleteId = ref<string | null>(null)
const settingPrimaryId = ref<string | null>(null)
const previewImage = ref<PropertyImage | null>(null)
const showPreview = ref(false)

const images = computed(() => {
  const imgs = [...(props.property.images || [])]
  // Primary first, then by order
  imgs.sort((a, b) => {
    if (a.isPrimary && !b.isPrimary) return -1
    if (!a.isPrimary && b.isPrimary) return 1
    return (a.order || 0) - (b.order || 0)
  })
  return imgs
})

const fileInputRef = ref<HTMLInputElement | null>(null)

function triggerUpload() {
  fileInputRef.value?.click()
}

async function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement
  const files = input.files
  if (!files || files.length === 0) return

  isUploading.value = true
  uploadError.value = null

  try {
    for (let i = 0; i < files.length; i++) {
      await propertyApi.uploadPropertyImage(props.property.id, files[i], {
        image_type: 'other',
        is_primary: images.value.length === 0 && i === 0,
      })
    }
    emit('refresh')
  } catch (err: any) {
    uploadError.value = err?.message || t('properties.images.uploadError')
  } finally {
    isUploading.value = false
    // Reset input so same file can be selected again
    input.value = ''
  }
}

async function handleSetPrimary(imageId: string) {
  settingPrimaryId.value = imageId
  actionError.value = null
  try {
    await propertyApi.setPrimaryImage(props.property.id, imageId)
    emit('refresh')
  } catch (err: any) {
    actionError.value = err?.message || t('properties.images.setPrimaryError')
  } finally {
    settingPrimaryId.value = null
  }
}

async function handleDelete(imageId: string) {
  actionError.value = null
  try {
    await propertyApi.deletePropertyFile(props.property.id, imageId)
    confirmDeleteId.value = null
    emit('refresh')
  } catch (err: any) {
    actionError.value = err?.message || t('properties.images.deleteError')
  }
}

function openPreview(image: PropertyImage) {
  previewImage.value = image
  showPreview.value = true
}

function closePreview() {
  showPreview.value = false
  previewImage.value = null
}
</script>

<template>
  <div>
    <!-- Header -->
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <div>
        <h3 class="text-lg font-semibold text-gray-900">
          {{ t('properties.images.title') }}
          <span v-if="images.length > 0" class="ml-1 text-sm font-normal text-gray-500">
            ({{ images.length }})
          </span>
        </h3>
        <p class="mt-1 text-sm text-gray-500">{{ t('properties.images.description') }}</p>
      </div>
      <div>
        <input
          ref="fileInputRef"
          type="file"
          accept="image/jpeg,image/png,image/webp,image/gif"
          multiple
          class="hidden"
          @change="handleFileSelect"
        />
        <button
          type="button"
          class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
          :disabled="isUploading"
          @click="triggerUpload"
        >
          <ArrowUpTrayIcon class="h-4 w-4" />
          {{ isUploading ? t('properties.images.uploading') : t('properties.images.upload') }}
        </button>
      </div>
    </div>

    <!-- Error Messages -->
    <div v-if="uploadError" class="mb-4 rounded-md bg-red-50 p-3">
      <div class="flex items-center justify-between">
        <p class="text-sm text-red-700">{{ uploadError }}</p>
        <button type="button" class="text-red-400 hover:text-red-600" @click="uploadError = null">
          <XMarkIcon class="h-4 w-4" />
        </button>
      </div>
    </div>
    <div v-if="actionError" class="mb-4 rounded-md bg-red-50 p-3">
      <div class="flex items-center justify-between">
        <p class="text-sm text-red-700">{{ actionError }}</p>
        <button type="button" class="text-red-400 hover:text-red-600" @click="actionError = null">
          <XMarkIcon class="h-4 w-4" />
        </button>
      </div>
    </div>

    <!-- Empty State -->
    <div v-if="images.length === 0 && !isUploading" class="rounded-lg border-2 border-dashed border-gray-300 p-12 text-center">
      <PhotoIcon class="mx-auto h-12 w-12 text-gray-400" />
      <p class="mt-3 text-sm font-medium text-gray-900">{{ t('properties.images.empty') }}</p>
      <p class="mt-1 text-sm text-gray-500">{{ t('properties.images.emptyHint') }}</p>
      <button
        type="button"
        class="mt-4 inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-medium text-white hover:bg-primary-700"
        @click="triggerUpload"
      >
        <ArrowUpTrayIcon class="h-4 w-4" />
        {{ t('properties.images.upload') }}
      </button>
    </div>

    <!-- Uploading Spinner -->
    <div v-else-if="isUploading && images.length === 0" class="p-8 text-center">
      <div class="mx-auto mb-3 h-8 w-8 animate-spin rounded-full border-2 border-gray-300 border-t-primary-600" />
      <p class="text-sm text-gray-500">{{ t('properties.images.uploading') }}</p>
    </div>

    <!-- Image Grid -->
    <div v-else class="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
      <div
        v-for="image in images"
        :key="image.id"
        class="group relative overflow-hidden rounded-lg border border-gray-200 bg-gray-50"
      >
        <!-- Image -->
        <div class="aspect-square cursor-pointer" @click="openPreview(image)">
          <img
            :src="buildAuthenticatedFileUrl(image.url)"
            :alt="image.title || image.filename"
            class="h-full w-full object-cover transition-transform duration-200 group-hover:scale-105"
          />
        </div>

        <!-- Primary Badge -->
        <div
          v-if="image.isPrimary"
          class="absolute left-2 top-2 inline-flex items-center gap-1 rounded-full bg-yellow-100 px-2 py-0.5 text-xs font-medium text-yellow-800"
        >
          <StarIconSolid class="h-3 w-3" />
          {{ t('properties.images.featured') }}
        </div>

        <!-- Hover Overlay Actions -->
        <div class="absolute inset-x-0 bottom-0 translate-y-full bg-gradient-to-t from-black/70 to-transparent p-3 transition-transform duration-200 group-hover:translate-y-0">
          <div class="flex items-center justify-between">
            <p class="truncate text-xs text-white">{{ image.title || image.filename }}</p>
            <div class="flex items-center gap-1">
              <!-- Set as Featured -->
              <button
                v-if="!image.isPrimary"
                type="button"
                class="rounded p-1 text-white/80 hover:bg-white/20 hover:text-white"
                :title="t('properties.images.setFeatured')"
                :disabled="settingPrimaryId === image.id"
                @click.stop="handleSetPrimary(image.id)"
              >
                <StarIcon v-if="settingPrimaryId !== image.id" class="h-4 w-4" />
                <div v-else class="h-4 w-4 animate-spin rounded-full border border-white/50 border-t-white" />
              </button>
              <!-- Delete -->
              <button
                type="button"
                class="rounded p-1 text-white/80 hover:bg-red-500/50 hover:text-white"
                :title="t('properties.images.delete')"
                @click.stop="confirmDeleteId = image.id"
              >
                <TrashIcon class="h-4 w-4" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Upload More Card -->
      <div
        class="flex aspect-square cursor-pointer items-center justify-center rounded-lg border-2 border-dashed border-gray-300 bg-gray-50 transition-colors hover:border-primary-400 hover:bg-primary-50"
        @click="triggerUpload"
      >
        <div class="text-center">
          <ArrowUpTrayIcon class="mx-auto h-8 w-8 text-gray-400" />
          <p class="mt-2 text-xs font-medium text-gray-500">{{ t('properties.images.addMore') }}</p>
        </div>
      </div>
    </div>

    <!-- Delete Confirmation Dialog -->
    <Teleport to="body">
      <div
        v-if="confirmDeleteId"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50"
        role="alertdialog"
        @click.self="confirmDeleteId = null"
      >
        <div class="mx-4 w-full max-w-sm rounded-lg bg-white p-6 shadow-xl">
          <p class="mb-4 text-sm text-gray-700">{{ t('properties.images.confirmDelete') }}</p>
          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="rounded-md border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
              @click="confirmDeleteId = null"
            >
              {{ t('common.cancel') }}
            </button>
            <button
              type="button"
              class="rounded-md bg-red-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-red-700"
              @click="handleDelete(confirmDeleteId!)"
            >
              {{ t('common.delete') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Image Preview Modal -->
    <FilePreviewModal
      v-if="previewImage"
      :file-id="previewImage.id"
      :file-name="previewImage.filename"
      :original-name="previewImage.title || previewImage.filename"
      mime-type="image/jpeg"
      :visible="showPreview"
      @close="closePreview"
    />
  </div>
</template>
