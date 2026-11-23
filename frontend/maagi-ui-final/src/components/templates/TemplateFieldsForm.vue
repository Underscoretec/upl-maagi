<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { Plus, Trash2, ChevronDown, ChevronRight, FileText, Hash, Calendar, Mail, Phone, Link as LinkIcon, AlignLeft } from 'lucide-vue-next'
import type { TemplateField } from '@/types/template'
import { getFieldInputType, formatPropertyLabel } from '@/utils/templateFields'
import Input from '@/components/ui/input/Input.vue'
import Label from '@/components/ui/label/Label.vue'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import CardHeader from '@/components/ui/card/CardHeader.vue'
import CardTitle from '@/components/ui/card/CardTitle.vue'
import CardContent from '@/components/ui/card/CardContent.vue'

interface Props {
  fields: TemplateField[]
  modelValue: Record<string, any>
  group?: string
}

const props = defineProps<Props>()

const emits = defineEmits<{
  (e: 'update:modelValue', value: Record<string, any>): void
}>()

// Collapsed state for object fields
const collapsedFields = ref<Set<string>>(new Set())

// Filter fields by group if specified
const filteredFields = computed(() => {
  if (!props.group) return props.fields
  return props.fields.filter((field) => field.group === props.group)
})

// Get icon for field type
const getFieldIcon = (field: TemplateField) => {
  const name = field.name.toLowerCase()
  if (name.includes('date')) return Calendar
  if (name.includes('email')) return Mail
  if (name.includes('phone') || name.includes('tel')) return Phone
  if (name.includes('url') || name.includes('website')) return LinkIcon
  if (name.includes('amount') || name.includes('price') || name.includes('total')) return Hash
  if (name.includes('notes') || name.includes('description')) return AlignLeft
  return FileText
}

// Toggle collapse for object field
const toggleCollapse = (fieldName: string) => {
  if (collapsedFields.value.has(fieldName)) {
    collapsedFields.value.delete(fieldName)
  } else {
    collapsedFields.value.add(fieldName)
  }
}

// Add array item
const addArrayItem = (fieldName: string) => {
  const field = props.fields.find((f) => f.name === fieldName)
  if (!field || !field.itemProps) return

  const newItem: Record<string, any> = {}
  field.itemProps.forEach((prop) => {
    newItem[prop] = ''
  })

  const currentArray = props.modelValue[fieldName] || []
  const updated = {
    ...props.modelValue,
    [fieldName]: [...currentArray, newItem],
  }
  emits('update:modelValue', updated)
}

// Remove array item
const removeArrayItem = (fieldName: string, index: number) => {
  const currentArray = props.modelValue[fieldName] || []
  const updated = {
    ...props.modelValue,
    [fieldName]: currentArray.filter((_: any, i: number) => i !== index),
  }
  emits('update:modelValue', updated)
}

// Update simple field value
const updateSimpleField = (fieldName: string, value: any) => {
  const updated = {
    ...props.modelValue,
    [fieldName]: value,
  }
  emits('update:modelValue', updated)
}

// Update object property value
const updateObjectProperty = (fieldName: string, propName: string, value: any) => {
  const currentObject = props.modelValue[fieldName] || {}
  const updated = {
    ...props.modelValue,
    [fieldName]: {
      ...currentObject,
      [propName]: value,
    },
  }
  emits('update:modelValue', updated)
}

// Update array item property
const updateArrayItemProperty = (fieldName: string, itemIndex: number, propName: string, value: any) => {
  const currentArray = [...(props.modelValue[fieldName] || [])]
  currentArray[itemIndex] = {
    ...currentArray[itemIndex],
    [propName]: value,
  }
  const updated = {
    ...props.modelValue,
    [fieldName]: currentArray,
  }
  emits('update:modelValue', updated)
}

// Check if field is collapsed
const isCollapsed = (fieldName: string) => collapsedFields.value.has(fieldName)
</script>

<template>
  <div class="space-y-6">
    <div v-for="field in filteredFields" :key="field.name" class="space-y-4">
      <!-- Simple Field -->
      <div v-if="field.type === 'array' && !field.itemProps" class="space-y-2">
        <Label :for="field.name" class="flex items-center gap-2">
          <component :is="getFieldIcon(field)" class="h-4 w-4 text-zinc-500" />
          <span>{{ field.label }}</span>
          <span v-if="field.required" class="text-red-500">*</span>
        </Label>
        <Input
          :id="field.name"
          :type="getFieldInputType(field)"
          :model-value="modelValue[field.name] || ''"
          @update:model-value="(val) => updateSimpleField(field.name, val)"
          :placeholder="`Enter ${field.label.toLowerCase()}`"
          class="w-full"
        />
      </div>

      <!-- Object Field -->
      <Card v-else-if="field.type === 'object' && field.props" class="overflow-hidden">
        <CardHeader
          class="cursor-pointer hover:bg-zinc-50 transition-colors"
          @click="toggleCollapse(field.name)"
        >
          <CardTitle class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <component :is="getFieldIcon(field)" class="h-4 w-4 text-zinc-500" />
              <span>{{ field.label }}</span>
              <span v-if="field.required" class="text-red-500">*</span>
            </div>
            <component
              :is="isCollapsed(field.name) ? ChevronRight : ChevronDown"
              class="h-4 w-4 text-zinc-400"
            />
          </CardTitle>
        </CardHeader>
        <CardContent v-if="!isCollapsed(field.name)" class="space-y-4 pt-0">
          <div v-for="prop in field.props" :key="prop" class="space-y-2">
            <Label :for="`${field.name}.${prop}`">
              {{ formatPropertyLabel(prop) }}
            </Label>
            <Input
              :id="`${field.name}.${prop}`"
              type="text"
              :model-value="(modelValue[field.name] && modelValue[field.name][prop]) || ''"
              @update:model-value="(val) => updateObjectProperty(field.name, prop, val)"
              :placeholder="`Enter ${formatPropertyLabel(prop).toLowerCase()}`"
              class="w-full"
            />
          </div>
        </CardContent>
      </Card>

      <!-- Array Field -->
      <div v-else-if="field.type === 'array' && field.itemProps" class="space-y-4">
        <div class="flex items-center justify-between">
          <Label class="flex items-center gap-2">
            <component :is="getFieldIcon(field)" class="h-4 w-4 text-zinc-500" />
            <span>{{ field.label }}</span>
            <span v-if="field.required" class="text-red-500">*</span>
          </Label>
          <Button
            type="button"
            variant="outline"
            size="sm"
            @click="addArrayItem(field.name)"
            class="flex items-center gap-1"
          >
            <Plus class="h-3 w-3" />
            Add Item
          </Button>
        </div>

        <div v-if="!modelValue[field.name] || modelValue[field.name].length === 0" class="text-sm text-zinc-500 italic">
          No items added yet. Click "Add Item" to get started.
        </div>

        <Card
          v-for="(item, itemIndex) in (modelValue[field.name] || [])"
          :key="itemIndex"
          class="relative"
        >
          <CardHeader class="pb-3">
            <div class="flex items-center justify-between">
              <CardTitle class="text-sm font-medium text-zinc-700">
                Item {{ itemIndex + 1 }}
              </CardTitle>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                @click="removeArrayItem(field.name, itemIndex)"
                class="text-red-500 hover:text-red-700 hover:bg-red-50"
              >
                <Trash2 class="h-4 w-4" />
              </Button>
            </div>
          </CardHeader>
          <CardContent class="space-y-4 pt-0">
            <div v-for="prop in field.itemProps" :key="prop" class="space-y-2">
              <Label :for="`${field.name}.${itemIndex}.${prop}`">
                {{ formatPropertyLabel(prop) }}
              </Label>
              <Input
                :id="`${field.name}.${itemIndex}.${prop}`"
                :type="getFieldInputType({ name: prop, type: 'array' } as TemplateField)"
                :model-value="item[prop] || ''"
                @update:model-value="(val) => updateArrayItemProperty(field.name, itemIndex, prop, val)"
                :placeholder="`Enter ${formatPropertyLabel(prop).toLowerCase()}`"
                class="w-full"
              />
            </div>
          </CardContent>
        </Card>
      </div>
    </div>

    <div v-if="filteredFields.length === 0" class="text-center py-8 text-zinc-500">
      <FileText class="h-12 w-12 mx-auto mb-2 text-zinc-300" />
      <p>No fields available for this template.</p>
    </div>
  </div>
</template>
