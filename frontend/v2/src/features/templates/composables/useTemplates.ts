import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useQuery } from '@tanstack/vue-query'

import { listAllTemplates, listVersions, templateKeys, type ApiTemplate } from '../api'
import { activeVersion } from '../catalog'

/** Every template the agency can see, the platform's and its own. */
export function useTemplateList() {
  return useQuery({
    queryKey: templateKeys.list(),
    queryFn: ({ signal }) => listAllTemplates(signal),
  })
}

/**
 * The HTML documents are made from for a template: its active version. The
 * template row keeps the HTML it was created with, so it is only the
 * fallback when the versions cannot be read.
 */
export function useActiveContent(template: MaybeRefOrGetter<ApiTemplate | undefined>) {
  const id = computed(() => toValue(template)?.id ?? '')
  const versions = useQuery({
    queryKey: computed(() => templateKeys.versions(id.value)),
    queryFn: ({ signal }) => listVersions(id.value, signal),
    enabled: computed(() => !!id.value),
    retry: false,
  })
  return computed(() => {
    const current = toValue(template)
    if (!current) return null
    const version = versions.data.value ? activeVersion(current, versions.data.value) : undefined
    return {
      html: version?.html_template ?? current.html_template,
      css: version?.css_content ?? current.css_content ?? '',
      loading: versions.isPending.value && !!id.value,
    }
  })
}
