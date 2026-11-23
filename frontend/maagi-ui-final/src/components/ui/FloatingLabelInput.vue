<script setup lang="ts">
import { ref, computed, watch } from 'vue'

interface Props {
  id?: string
  modelValue: string
  type?: 'text' | 'email' | 'password' | 'tel' | 'url'
  label: string
  placeholder?: string
  autocomplete?: string
  required?: boolean
  disabled?: boolean
  error?: string | boolean
}

const props = withDefaults(defineProps<Props>(), {
  type: 'text',
  required: false,
  disabled: false,
  error: false,
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  focus: []
  blur: []
}>()

const inputRef = ref<HTMLInputElement | null>(null)
const isFocused = ref(false)
const hasValue = computed(() => !!props.modelValue)

const isLabelFloating = computed(() => isFocused.value || hasValue.value)

const handleInput = (event: Event) => {
  const target = event.target as HTMLInputElement
  emit('update:modelValue', target.value)
}

const handleFocus = () => {
  isFocused.value = true
  emit('focus')
}

const handleBlur = () => {
  isFocused.value = false
  emit('blur')
}

watch(() => props.modelValue, () => {
  // Update hasValue when modelValue changes
})
</script>

<template>
  <div class="floating-label-input-wrapper">
    <div
      class="floating-label-input-container"
      :class="{
        'is-focused': isFocused,
        'has-value': hasValue,
        'has-error': error,
        'is-disabled': disabled,
      }"
    >
      <input
        :id="id"
        ref="inputRef"
        :type="type"
        :value="modelValue"
        :placeholder="isLabelFloating ? placeholder : ''"
        :autocomplete="autocomplete"
        :required="required"
        :disabled="disabled"
        class="floating-label-input"
        @input="handleInput"
        @focus="handleFocus"
        @blur="handleBlur"
      />
      <label
        :for="id"
        class="floating-label"
        :class="{ 'is-floating': isLabelFloating }"
      >
        {{ label }}
        <span v-if="required" class="required-indicator">*</span>
      </label>
    </div>
    <div v-if="error && typeof error === 'string'" class="error-message">
      {{ error }}
    </div>
  </div>
</template>

<style scoped>
.floating-label-input-wrapper {
  width: 100%;
}

.floating-label-input-container {
  position: relative;
  width: 100%;
}

.floating-label-input {
  width: 100%;
  height: 48px;
  padding: 16px 16px 8px 16px;
  border: 1px solid #E2E8F0; /* Slate-200 */
  border-radius: 8px;
  background-color: #FFFFFF;
  font-size: 16px;
  font-weight: 400;
  line-height: 1.5;
  color: #0F172A; /* Slate-900 */
  font-family: var(--font-sans);
  transition: all 200ms ease-in-out;
  outline: none;
}

.floating-label-input::placeholder {
  color: transparent;
}

.floating-label-input:focus {
  border-color: #2563EB; /* blue-600 */
  box-shadow: 0 0 0 4px rgba(37, 99, 235, 0.08); /* blue-50 glow */
}

.floating-label-input-container.has-error .floating-label-input {
  border-color: #EF4444; /* Error red */
}

.floating-label-input-container.has-error .floating-label-input:focus {
  border-color: #EF4444;
  box-shadow: 0 0 0 4px rgba(239, 68, 68, 0.08);
}

.floating-label-input:disabled {
  background-color: #F1F5F9; /* Slate-100 */
  color: #94A3B8; /* Slate-400 */
  cursor: not-allowed;
}

.floating-label {
  position: absolute;
  left: 16px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 16px;
  font-weight: 400;
  color: #475569; /* Slate-600 */
  pointer-events: none;
  transition: all 200ms ease-in-out;
  background-color: #FFFFFF;
  padding: 0 4px;
  font-family: var(--font-sans);
}

.floating-label.is-floating {
  top: 12px;
  transform: translateY(0);
  font-size: 12px;
  font-weight: 500;
  color: #2563EB; /* blue-600 */
}

.floating-label-input-container.has-error .floating-label.is-floating {
  color: #EF4444;
}

.floating-label-input:disabled + .floating-label {
  color: #94A3B8; /* Slate-400 */
}

.required-indicator {
  color: #EF4444;
  margin-left: 2px;
}

.error-message {
  margin-top: 8px;
  font-size: 14px;
  font-weight: 400;
  color: #EF4444;
  font-family: var(--font-sans);
}
</style>
