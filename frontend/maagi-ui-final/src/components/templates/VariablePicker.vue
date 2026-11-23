<script setup lang="ts">
import { ref, computed } from 'vue'
import { Search, X, Copy, Check } from 'lucide-vue-next'

interface Variable {
  name: string
  description: string
  example: string
  category: string
}

const props = defineProps<{
  modelValue: boolean
  documentType?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'insert': [variable: string]
}>()

const searchQuery = ref('')
const selectedCategory = ref<string | null>(null)
const copiedVariable = ref<string | null>(null)

// Available Handlebars variables by category
const variables: Variable[] = [
  // Company variables
  { name: '{{data.company.name}}', description: 'Company name', example: 'AGIRE Group', category: 'Company' },
  { name: '{{data.company.address}}', description: 'Company address', example: '123 Main St', category: 'Company' },
  { name: '{{data.company.phone}}', description: 'Company phone number', example: '+221 33 XXX XX XX', category: 'Company' },
  { name: '{{data.company.email}}', description: 'Company email', example: 'contact@company.com', category: 'Company' },
  { name: '{{data.company.logo_url}}', description: 'Company logo URL', example: 'https://...', category: 'Company' },
  
  // Invoice variables
  { name: '{{data.invoice.number}}', description: 'Invoice number', example: 'INV-2024-001', category: 'Invoice' },
  { name: '{{data.invoice.date}}', description: 'Invoice date', example: '2024-01-15', category: 'Invoice' },
  { name: '{{formatDate data.invoice.date \'DD MMMM YYYY\'}}', description: 'Formatted invoice date', example: '15 January 2024', category: 'Invoice' },
  { name: '{{data.invoice.due_date}}', description: 'Due date', example: '2024-02-15', category: 'Invoice' },
  { name: '{{data.invoice.total}}', description: 'Total amount', example: '50000', category: 'Invoice' },
  { name: '{{formatCurrency data.invoice.total data.currency}}', description: 'Formatted currency', example: '50 000 XOF', category: 'Invoice' },
  { name: '{{data.invoice.status}}', description: 'Invoice status', example: 'paid', category: 'Invoice' },
  
  // Tenant/Renter variables
  { name: '{{data.tenant.name}}', description: 'Tenant name', example: 'John Doe', category: 'Tenant' },
  { name: '{{data.tenant.email}}', description: 'Tenant email', example: 'john@example.com', category: 'Tenant' },
  { name: '{{data.tenant.phone}}', description: 'Tenant phone', example: '+221 77 XXX XX XX', category: 'Tenant' },
  { name: '{{data.tenant.address}}', description: 'Tenant address', example: '456 Oak Ave', category: 'Tenant' },
  
  // Property variables
  { name: '{{data.property.code}}', description: 'Property code', example: 'PROP-001', category: 'Property' },
  { name: '{{data.property.address}}', description: 'Property address', example: '789 Pine St', category: 'Property' },
  { name: '{{data.property.type}}', description: 'Property type', example: 'Apartment', category: 'Property' },
  
  // Items/Line items
  { name: '{{#each data.items}}', description: 'Loop through items', example: '{{#each data.items}}...{{/each}}', category: 'Items' },
  { name: '{{this.description}}', description: 'Item description', example: 'Rent for January', category: 'Items' },
  { name: '{{this.quantity}}', description: 'Item quantity', example: '1', category: 'Items' },
  { name: '{{this.amount}}', description: 'Item amount', example: '50000', category: 'Items' },
  { name: '{{formatCurrency this.amount ../data.currency}}', description: 'Formatted item amount', example: '50 000 XOF', category: 'Items' },
  
  // Conditional helpers
  { name: '{{#if condition}}', description: 'Conditional block', example: '{{#if data.notes}}...{{/if}}', category: 'Helpers' },
  { name: '{{#unless condition}}', description: 'Unless block', example: '{{#unless data.paid}}...{{/unless}}', category: 'Helpers' },
  { name: '{{eq a b}}', description: 'Equality check', example: '{{#if (eq data.status "paid")}}', category: 'Helpers' },
]

const categories = computed(() => {
  const cats = new Set(variables.map(v => v.category))
  return Array.from(cats).sort()
})

const filteredVariables = computed(() => {
  let filtered = variables

  if (selectedCategory.value) {
    filtered = filtered.filter(v => v.category === selectedCategory.value)
  }

  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(
      v =>
        v.name.toLowerCase().includes(query) ||
        v.description.toLowerCase().includes(query) ||
        v.example.toLowerCase().includes(query)
    )
  }

  return filtered
})

const insertVariable = (variable: string) => {
  emit('insert', variable)
  copiedVariable.value = variable
  setTimeout(() => {
    copiedVariable.value = null
  }, 2000)
}

const copyToClipboard = async (variable: string) => {
  try {
    await navigator.clipboard.writeText(variable)
    copiedVariable.value = variable
    setTimeout(() => {
      copiedVariable.value = null
    }, 2000)
  } catch (error) {
    console.error('Failed to copy:', error)
  }
}

const close = () => {
  emit('update:modelValue', false)
}
</script>

<template>
  <div v-if="modelValue" class="variable-picker-overlay" @click.self="close">
    <div class="variable-picker-modal" @click.stop>
      <div class="modal-header">
        <h3 class="modal-title">Handlebars Variables</h3>
        <button @click="close" class="close-btn">
          <X class="h-4 w-4" />
        </button>
      </div>

      <div class="modal-content">
        <!-- Search -->
        <div class="search-container">
          <Search class="search-icon" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Search variables..."
            class="search-input"
          />
        </div>

        <!-- Category Filter -->
        <div class="category-filter">
          <button
            @click="selectedCategory = null"
            :class="['category-btn', { active: selectedCategory === null }]"
          >
            All
          </button>
          <button
            v-for="category in categories"
            :key="category"
            @click="selectedCategory = category"
            :class="['category-btn', { active: selectedCategory === category }]"
          >
            {{ category }}
          </button>
        </div>

        <!-- Variables List -->
        <div class="variables-list">
          <div
            v-for="variable in filteredVariables"
            :key="variable.name"
            class="variable-item"
          >
            <div class="variable-header">
              <code class="variable-name">{{ variable.name }}</code>
              <div class="variable-actions">
                <button
                  @click="copyToClipboard(variable.name)"
                  class="action-btn"
                  :title="copiedVariable === variable.name ? 'Copied!' : 'Copy'"
                >
                  <Check v-if="copiedVariable === variable.name" class="h-4 w-4 text-green-600" />
                  <Copy v-else class="h-4 w-4" />
                </button>
                <button
                  @click="insertVariable(variable.name)"
                  class="action-btn insert-btn"
                  title="Insert"
                >
                  Insert
                </button>
              </div>
            </div>
            <p class="variable-description">{{ variable.description }}</p>
            <p class="variable-example">
              <span class="example-label">Example:</span>
              <code>{{ variable.example }}</code>
            </p>
          </div>

          <div v-if="filteredVariables.length === 0" class="empty-state">
            <p>No variables found matching your search.</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.variable-picker-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.variable-picker-modal {
  background: white;
  border-radius: 0.5rem;
  box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1);
  width: 90%;
  max-width: 600px;
  max-height: 80vh;
  display: flex;
  flex-direction: column;
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 1rem 1.5rem;
  border-bottom: 1px solid hsl(var(--border));
}

.modal-title {
  font-size: 1.125rem;
  font-weight: 600;
  color: hsl(var(--foreground));
}

.close-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0.25rem;
  border: none;
  background: transparent;
  cursor: pointer;
  color: hsl(var(--muted-foreground));
  border-radius: 0.25rem;
}

.close-btn:hover {
  background: hsl(var(--accent));
  color: hsl(var(--foreground));
}

.modal-content {
  flex: 1;
  overflow-y: auto;
  padding: 1rem 1.5rem;
}

.search-container {
  position: relative;
  margin-bottom: 1rem;
}

.search-icon {
  position: absolute;
  left: 0.75rem;
  top: 50%;
  transform: translateY(-50%);
  height: 1rem;
  width: 1rem;
  color: hsl(var(--muted-foreground));
}

.search-input {
  width: 100%;
  padding: 0.5rem 0.75rem 0.5rem 2.5rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  font-size: 0.875rem;
}

.search-input:focus {
  outline: none;
  border-color: hsl(var(--primary));
  ring: 2px;
  ring-color: hsl(var(--primary) / 0.2);
}

.category-filter {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1rem;
  flex-wrap: wrap;
}

.category-btn {
  padding: 0.375rem 0.75rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: hsl(var(--background));
  color: hsl(var(--foreground));
  font-size: 0.875rem;
  cursor: pointer;
  transition: all 0.2s;
}

.category-btn:hover {
  background: hsl(var(--accent));
}

.category-btn.active {
  background: hsl(var(--primary));
  color: hsl(var(--primary-foreground));
  border-color: hsl(var(--primary));
}

.variables-list {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.variable-item {
  padding: 1rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: hsl(var(--card));
}

.variable-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 0.5rem;
  gap: 1rem;
}

.variable-name {
  font-family: monospace;
  font-size: 0.875rem;
  background: hsl(var(--muted));
  padding: 0.25rem 0.5rem;
  border-radius: 0.25rem;
  flex: 1;
  word-break: break-all;
}

.variable-actions {
  display: flex;
  gap: 0.5rem;
}

.action-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0.375rem 0.5rem;
  border: 1px solid hsl(var(--border));
  border-radius: 0.375rem;
  background: hsl(var(--background));
  color: hsl(var(--foreground));
  cursor: pointer;
  font-size: 0.875rem;
  transition: all 0.2s;
}

.action-btn:hover {
  background: hsl(var(--accent));
}

.insert-btn {
  background: hsl(var(--primary));
  color: hsl(var(--primary-foreground));
  border-color: hsl(var(--primary));
}

.insert-btn:hover {
  background: hsl(var(--primary) / 0.9);
}

.variable-description {
  font-size: 0.875rem;
  color: hsl(var(--muted-foreground));
  margin-bottom: 0.25rem;
}

.variable-example {
  font-size: 0.75rem;
  color: hsl(var(--muted-foreground));
}

.example-label {
  font-weight: 500;
  margin-right: 0.5rem;
}

.variable-example code {
  font-family: monospace;
  background: hsl(var(--muted));
  padding: 0.125rem 0.25rem;
  border-radius: 0.25rem;
  font-size: 0.75rem;
}

.empty-state {
  text-align: center;
  padding: 2rem;
  color: hsl(var(--muted-foreground));
}
</style>
