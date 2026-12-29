import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { ownerDirectoryApi } from '@/services/ownerDirectoryApi'
import {
  EMPTY_SUMMARY,
  buildListParams,
  clearGroup,
  countFilterGroups,
  emptyFilters,
  FILTER_GROUP_KEYS,
  isGroupActive,
  stateFromQuery,
  stateToQuery,
  type DirectoryOwner,
  type DirectoryState,
  type FilterGroupKey,
  type OwnerFilters,
  type OwnerSummary,
  type SortField,
  type StatusScope,
} from '../utils/ownerDirectory'

export type DirectoryError = 'load' | 'filter' | null

const SEARCH_DEBOUNCE_MS = 300

/**
 * State of the owners directory: the filtered page, the portfolio summary (never filtered), the
 * selection of the current page and the URL query that keeps all of it across navigation.
 */
export function useOwnerDirectory() {
  const route = useRoute()
  const router = useRouter()
  const { t } = useI18n()
  const auth = useAuthStore()

  const state = reactive<DirectoryState>(stateFromQuery(route.query))
  const searchText = ref(state.search)

  const items = ref<DirectoryOwner[]>([])
  const total = ref(0)
  const totalPages = ref(0)
  const loading = ref(true)
  const error = ref<DirectoryError>(null)
  const summary = ref<OwnerSummary>(EMPTY_SUMMARY)
  const summaryLoaded = ref(false)
  const selected = ref<Set<string>>(new Set())
  const announcement = ref('')

  let seq = 0
  let initialised = false
  let summarySeq = 0
  let searchTimer: ReturnType<typeof setTimeout> | null = null

  const params = computed(() => buildListParams(state))
  const queryKey = computed(() => JSON.stringify(params.value))
  const filterCount = computed(() => countFilterGroups(state.filters))
  const activeGroups = computed<FilterGroupKey[]>(() => FILTER_GROUP_KEYS.filter((k) => isGroupActive(state.filters, k)))
  const hasRefinement = computed(() => state.search.trim() !== '' || filterCount.value > 0)

  function announce(message: string) {
    // Toggled so a repeated message is read again.
    announcement.value = announcement.value === message ? `${message} ` : message
  }

  // ---- loading --------------------------------------------------------------

  async function waitForAuth(): Promise<void> {
    const start = Date.now()
    while (!auth.isInitialized && Date.now() - start < 3000) await new Promise((r) => setTimeout(r, 50))
    if (!auth.isInitialized) {
      try {
        await auth.initialize()
      } catch {
        /* the request below reports the failure */
      }
    }
  }

  async function load(): Promise<void> {
    const mine = ++seq
    loading.value = true
    error.value = null
    try {
      const page = await ownerDirectoryApi.list(params.value)
      if (mine !== seq) return // a newer request superseded this one
      if (page.total_pages > 0 && state.page > page.total_pages) {
        // The page no longer exists (e.g. after deactivations): fall back to the last one.
        state.page = page.total_pages
        if (initialised) return
      }
      items.value = page.items ?? []
      total.value = page.total
      totalPages.value = page.total_pages
      loading.value = false
      announce(t('ownerDirectory.announce.results', { count: page.total }, page.total))
    } catch (e) {
      if (mine !== seq) return
      const code = (e as { response?: { data?: { code?: string } }; code?: string })?.response?.data?.code
      error.value = code === 'owner.filter_invalid' ? 'filter' : 'load'
      items.value = []
      total.value = 0
      totalPages.value = 0
      loading.value = false
    }
  }

  async function loadSummary(): Promise<void> {
    const mine = ++summarySeq
    try {
      const s = await ownerDirectoryApi.summary()
      if (mine !== summarySeq) return
      summary.value = s
      summaryLoaded.value = true
    } catch {
      /* the strip keeps its last numbers; the list reports its own failure */
    }
  }

  async function init(): Promise<void> {
    initialised = true
    await waitForAuth()
    await Promise.all([load(), loadSummary()])
  }

  async function reload(): Promise<void> {
    await Promise.all([load(), loadSummary()])
  }

  // ---- URL + state changes --------------------------------------------------

  function syncUrl() {
    const next = stateToQuery(state)
    const current = stateToQuery(stateFromQuery(route.query))
    if (JSON.stringify(next) === JSON.stringify(current)) return
    router.replace({ query: next })
  }

  watch(queryKey, () => {
    if (!initialised) return
    clearSelection()
    syncUrl()
    load()
  })

  // Back/forward (or a link with a query) changes the state from outside.
  watch(
    () => route.query,
    (q) => {
      const fromUrl = stateFromQuery(q)
      if (JSON.stringify(stateToQuery(fromUrl)) === JSON.stringify(stateToQuery(state))) return
      Object.assign(state, fromUrl)
      searchText.value = fromUrl.search
    },
  )

  function resetPage() {
    state.page = 1
  }

  function setSearch(text: string) {
    searchText.value = text
    if (searchTimer) clearTimeout(searchTimer)
    searchTimer = setTimeout(() => commitSearch(), SEARCH_DEBOUNCE_MS)
  }

  function commitSearch() {
    if (searchTimer) clearTimeout(searchTimer)
    searchTimer = null
    if (state.search === searchText.value) return
    state.search = searchText.value
    resetPage()
  }

  onBeforeUnmount(() => {
    if (searchTimer) clearTimeout(searchTimer)
  })

  function setStatus(scope: StatusScope) {
    state.status = scope
    resetPage()
  }

  function applyFilters(f: OwnerFilters) {
    state.filters = { ...f, categories: [...f.categories] }
    resetPage()
  }

  function removeGroup(key: FilterGroupKey) {
    state.filters = clearGroup(state.filters, key)
    resetPage()
  }

  /** Clear filters: keeps the search and the status scope. */
  function clearFilters() {
    state.filters = emptyFilters()
    resetPage()
  }

  /** A breakdown row: replaces the category selection, keeps status, search and other filters. */
  function filterByCategory(code: string) {
    state.filters = { ...state.filters, categories: [code] }
    resetPage()
  }

  /** Show all owners: clears search and filters and selects All. */
  function showAll() {
    if (searchTimer) clearTimeout(searchTimer)
    searchText.value = ''
    state.search = ''
    state.filters = emptyFilters()
    state.status = 'all'
    resetPage()
  }

  /** A header click: a new field sorts ascending, the same field again flips the direction; back to page 1. */
  function setSort(field: SortField) {
    if (state.sortBy === field) state.sortOrder = state.sortOrder === 'asc' ? 'desc' : 'asc'
    else {
      state.sortBy = field
      state.sortOrder = 'asc'
    }
    resetPage()
  }

  function setPage(page: number) {
    if (page < 1 || (totalPages.value && page > totalPages.value)) return
    state.page = page
  }

  function setPageSize(size: number) {
    state.pageSize = size
    resetPage()
  }

  // ---- selection ------------------------------------------------------------

  const selectedOwners = computed(() => items.value.filter((o) => selected.value.has(o.id)))
  const isPageSelected = computed(() => items.value.length > 0 && items.value.every((o) => selected.value.has(o.id)))
  const isPagePartial = computed(() => selected.value.size > 0 && !isPageSelected.value)

  function toggle(id: string) {
    const next = new Set(selected.value)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    selected.value = next
  }

  /** The header checkbox: selects the current page, or clears it when it is all selected. */
  function togglePage() {
    selected.value = isPageSelected.value ? new Set() : new Set(items.value.map((o) => o.id))
  }

  function clearSelection() {
    if (selected.value.size) selected.value = new Set()
  }

  /** Applies a change the server already confirmed to the rows on screen, before the list reloads. */
  function patchOwners(ids: string[], patch: Partial<DirectoryOwner>) {
    if (!ids.length) return
    const changed = new Set(ids)
    items.value = items.value.map((o) => (changed.has(o.id) ? { ...o, ...patch } : o))
  }

  /**
   * After a bulk action: keep only the owners that failed selected, then refresh the list and counts. The
   * selection is set first so owners picked while the list reloads stay selected; the reload only drops the
   * ones no longer on the page.
   */
  async function refreshKeeping(ids: string[]) {
    selected.value = new Set(ids)
    await reload()
    const present = new Set(items.value.map((o) => o.id))
    if ([...selected.value].some((id) => !present.has(id))) {
      selected.value = new Set([...selected.value].filter((id) => present.has(id)))
    }
  }

  return {
    state, searchText, items, total, totalPages, loading, error, summary, summaryLoaded, selected, announcement,
    params, queryKey, filterCount, activeGroups, hasRefinement,
    selectedOwners, isPageSelected, isPagePartial,
    init, load, reload, loadSummary, announce,
    setSearch, commitSearch, setStatus, applyFilters, removeGroup, clearFilters, filterByCategory, showAll,
    setPage, setPageSize, setSort, toggle, togglePage, clearSelection, refreshKeeping, patchOwners,
  }
}
