<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import {
  ALIGNS,
  BOX_STYLES,
  HEADER_LAYOUTS,
  SIGNATURE_LAYOUTS,
  TABLE_STYLES,
  TEXT_STYLES,
  TITLE_STYLES,
  type Section,
} from '../../design/model'
import { WORDING } from '../../design/generate'
import type { DocSpec } from '../../design/spec'
import ChoiceField from './fields/ChoiceField.vue'
import LocalTextField from './fields/LocalTextField.vue'
import RefList from './fields/RefList.vue'
import SelectField from './fields/SelectField.vue'
import SwitchField from './fields/SwitchField.vue'

/** The options of the chosen section. */
const props = defineProps<{ spec: DocSpec; section: Section; index: number }>()

const { t } = useI18n()
const at = (field: string) => `sections[${props.index}].${field}`
const choices = (group: string, values: readonly (string | number)[]) =>
  values.map((value) => ({ value, label: t(`templates.options.${group}.${value}`) }))

const documentFields = computed(() => props.spec.fields)
const table = computed(() => {
  const section = props.section
  return section.kind === 'table'
    ? props.spec.tables.find((tb) => tb.key === section.table)
    : undefined
})
const totalsOptions = computed(() =>
  props.spec.totals
    .map((key) => props.spec.fields.find((f) => f.key === key))
    .filter((f): f is NonNullable<typeof f> => !!f),
)
const metaOptions = computed(() => props.spec.fields.filter((f) => f.group === 'document'))
const LOGO_SIZES = [32, 40, 56, 72, 96]
const SPACES = [0, 4, 8, 16, 24, 32]
</script>

<template>
  <div class="grid gap-4" :data-testid="`template-panel-${section.kind}`">
    <p class="text-xs text-muted-foreground">{{ t(`templates.sectionHints.${section.kind}`) }}</p>

    <template v-if="section.kind === 'header'">
      <ChoiceField
        :name="at('layout')"
        :label="t('templates.panel.layout')"
        :options="choices('headerLayout', HEADER_LAYOUTS)"
      />
      <SelectField
        :name="at('logoHeight')"
        :label="t('templates.panel.logoSize')"
        :options="
          LOGO_SIZES.map((v) => ({ value: v, label: t('templates.panel.pixels', { n: v }) }))
        "
      />
      <div class="grid gap-1">
        <SwitchField :name="at('showName')" :label="t('templates.panel.showName')" />
        <SwitchField :name="at('showTagline')" :label="t('templates.panel.showTagline')" />
        <SwitchField :name="at('showAddress')" :label="t('templates.panel.showAddress')" />
        <SwitchField :name="at('showContacts')" :label="t('templates.panel.showContacts')" />
        <SwitchField :name="at('showTaxId')" :label="t('templates.panel.showTaxId')" />
      </div>
      <p class="text-xs text-muted-foreground">{{ t('templates.panel.brandHint') }}</p>
    </template>

    <template v-else-if="section.kind === 'title'">
      <LocalTextField
        :name="at('text')"
        :label="t('templates.panel.titleText')"
        :placeholder="spec.title"
        :spec="spec"
      />
      <ChoiceField
        :name="at('style')"
        :label="t('templates.panel.style')"
        :options="choices('titleStyle', TITLE_STYLES)"
      />
      <ChoiceField
        :name="at('align')"
        :label="t('templates.panel.align')"
        :options="choices('align', ALIGNS)"
      />
      <RefList
        :name="at('meta')"
        :label="t('templates.panel.titleMeta')"
        :options="metaOptions"
        :addable="metaOptions"
      />
    </template>

    <template v-else-if="section.kind === 'details'">
      <LocalTextField :name="at('heading')" :label="t('templates.panel.heading')" :spec="spec" />
      <ChoiceField
        :name="at('style')"
        :label="t('templates.panel.boxStyle')"
        :options="choices('boxStyle', BOX_STYLES)"
      />
      <ChoiceField
        :name="at('columns')"
        :label="t('templates.panel.columns')"
        :options="choices('columns', [1, 2])"
      />
      <RefList
        :name="at('fields')"
        :label="t('templates.panel.fields')"
        :options="documentFields"
        :addable="documentFields"
      />
      <p class="text-xs text-muted-foreground">{{ t('templates.panel.emptyHidden') }}</p>
    </template>

    <template v-else-if="section.kind === 'table' && table">
      <LocalTextField :name="at('heading')" :label="t('templates.panel.heading')" :spec="spec" />
      <ChoiceField
        :name="at('style')"
        :label="t('templates.panel.style')"
        :options="choices('tableStyle', TABLE_STYLES)"
      />
      <RefList
        :name="at('columns')"
        :label="t('templates.panel.tableColumns')"
        :options="table.columns"
      />
    </template>

    <template v-else-if="section.kind === 'totals'">
      <RefList
        :name="at('rows')"
        :label="t('templates.panel.totalRows')"
        :options="totalsOptions"
      />
      <SwitchField :name="at('emphasiseLast')" :label="t('templates.panel.emphasiseLast')" />
      <SwitchField
        v-if="spec.inWords"
        :name="at('showInWords')"
        :label="t('templates.panel.showInWords')"
      />
    </template>

    <template v-else-if="section.kind === 'payment'">
      <LocalTextField
        :name="at('heading')"
        :label="t('templates.panel.heading')"
        :placeholder="WORDING.payment"
        :spec="spec"
      />
      <SwitchField
        :name="at('showAccounts')"
        :label="t('templates.panel.showAccounts')"
        :description="t('templates.panel.showAccountsHint')"
      />
      <LocalTextField
        :name="at('text')"
        :label="t('templates.panel.paymentText')"
        multiline
        :spec="spec"
      />
    </template>

    <template v-else-if="section.kind === 'text'">
      <LocalTextField
        :name="at('heading')"
        :label="t('templates.panel.headingOptional')"
        :spec="spec"
      />
      <LocalTextField
        :name="at('text')"
        :label="t('templates.panel.text')"
        multiline
        :spec="spec"
      />
      <ChoiceField
        :name="at('style')"
        :label="t('templates.panel.style')"
        :options="choices('textStyle', TEXT_STYLES)"
      />
    </template>

    <template v-else-if="section.kind === 'list'">
      <LocalTextField :name="at('heading')" :label="t('templates.panel.heading')" :spec="spec" />
      <SwitchField :name="at('numbered')" :label="t('templates.panel.numbered')" />
    </template>

    <template v-else-if="section.kind === 'signature'">
      <ChoiceField
        :name="at('layout')"
        :label="t('templates.panel.layout')"
        :options="choices('signatureLayout', SIGNATURE_LAYOUTS)"
      />
      <LocalTextField
        v-if="section.layout === 'two'"
        :name="at('left')"
        :label="t('templates.panel.signatureLeft')"
        :placeholder="WORDING.signature"
        :spec="spec"
      />
      <LocalTextField
        :name="at('right')"
        :label="t('templates.panel.signatureRight')"
        :placeholder="spec.signer ? undefined : WORDING.agency"
        :spec="spec"
      />
      <SwitchField
        v-if="spec.place || spec.date"
        :name="at('showPlaceDate')"
        :label="t('templates.panel.showPlaceDate')"
      />
      <SwitchField
        :name="at('showStamp')"
        :label="t('templates.panel.showStamp')"
        :description="t('templates.panel.showStampHint')"
      />
    </template>

    <template v-else-if="section.kind === 'footer'">
      <LocalTextField
        :name="at('text')"
        :label="t('templates.panel.footerText')"
        multiline
        :spec="spec"
      />
      <div class="grid gap-1">
        <SwitchField :name="at('showBrandFooter')" :label="t('templates.panel.showBrandFooter')" />
        <SwitchField :name="at('showLegalLine')" :label="t('templates.panel.showLegalLine')" />
        <SwitchField :name="at('showContacts')" :label="t('templates.panel.showContacts')" />
        <SwitchField
          :name="at('repeat')"
          :label="t('templates.panel.repeat')"
          :description="t('templates.panel.repeatHint')"
        />
      </div>
      <ChoiceField
        :name="at('align')"
        :label="t('templates.panel.align')"
        :options="choices('align', ALIGNS)"
      />
    </template>

    <template v-else-if="section.kind === 'divider'">
      <SelectField
        :name="at('space')"
        :label="t('templates.panel.space')"
        :options="SPACES.map((v) => ({ value: v, label: t('templates.panel.pixels', { n: v }) }))"
      />
    </template>
  </div>
</template>
