<template>
  <!-- Read-only view of an expense, open to every household member whoever
       created it and whatever its state. Editing stays with its author. -->
  <BaseModal :title="t('expenses.detail.title')" @close="$emit('close')">
    <div class="space-y-5">
      <div>
        <div class="text-3xl font-bold text-ink">{{ formatAmount(expense.amount) }}</div>
        <div v-if="expense.original_currency" class="text-sm text-ink-muted">
          {{ t('expenses.modal.originalAmountInfo', { amount: formatAmount(expense.original_amount, expense.original_currency) }) }}
        </div>
        <p class="mt-2 text-ink break-words whitespace-pre-line">
          {{ expense.description || t('expenses.noDescription') }}
        </p>
        <div v-if="expense.is_split || expense.is_long_term_debt || expense.bill_id" class="mt-2 flex flex-wrap gap-2">
          <Badge v-if="expense.is_split" :variant="settled ? 'positive' : 'warning'">
            {{ settled ? t('expenses.settled') : t('expenses.unsettled') }}
          </Badge>
          <Badge v-if="expense.is_long_term_debt" variant="info">{{ t('expenses.detail.longTermDebt') }}</Badge>
          <Badge v-if="expense.bill_id" variant="neutral">{{ t('expenses.fromBill') }}</Badge>
        </div>
      </div>

      <dl class="divide-y divide-line border-y border-line text-sm">
        <div v-for="row in rows" :key="row.label" class="flex justify-between gap-4 py-2.5">
          <dt class="text-ink-muted shrink-0">{{ row.label }}</dt>
          <dd class="text-ink text-right min-w-0 break-words">{{ row.value }}</dd>
        </div>
      </dl>

      <div v-if="expense.is_split && expense.splits?.length">
        <h4 class="text-sm font-semibold text-ink mb-2">{{ t('expenses.detail.shares') }}</h4>
        <ul class="divide-y divide-line border-y border-line text-sm">
          <li v-for="split in expense.splits" :key="split.id" class="flex items-center justify-between gap-3 py-2.5">
            <span class="text-ink min-w-0 truncate">{{ split.member?.name }}</span>
            <span class="flex items-center gap-2 shrink-0">
              <span class="text-ink font-medium">{{ formatAmount(split.amount) }}</span>
              <Badge v-if="split.member_id === expense.paid_by_member_id" variant="neutral">{{ t('expenses.detail.payer') }}</Badge>
              <Badge v-else-if="split.is_settled" variant="positive">{{ t('expenses.settled') }}</Badge>
              <Badge v-else-if="split.settled_amount > 0" variant="warning">
                {{ t('expenses.detail.partlySettled', { amount: formatAmount(split.settled_amount) }) }}
              </Badge>
              <Badge v-else variant="warning">{{ t('expenses.unsettled') }}</Badge>
            </span>
          </li>
        </ul>
      </div>

      <div v-if="canEdit" class="flex gap-3">
        <Button v-if="canDelete" variant="secondary" class="flex-1" @click="$emit('delete', expense)">
          {{ t('common.actions.delete') }}
        </Button>
        <Button class="flex-1" @click="$emit('edit', expense)">
          {{ t('common.actions.edit') }}
        </Button>
      </div>
    </div>
  </BaseModal>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSettingsStore } from '@/stores/settings'
import { formatDate, formatCurrency } from '@/utils/dateFormatter'
import { categoryLabel } from '@/utils/categoryLabel'
import BaseModal from '@/components/common/BaseModal.vue'
import Badge from '@/components/common/Badge.vue'
import Button from '@/components/common/Button.vue'

const { t } = useI18n()

const props = defineProps({
  expense: {
    type: Object,
    required: true
  },
  /** The author may edit it; bill expenses follow their bill instead. */
  canEdit: {
    type: Boolean,
    default: false
  }
})

defineEmits(['close', 'edit', 'delete'])

const settingsStore = useSettingsStore()

function formatAmount(value, currency) {
  const settings = currency ? { ...settingsStore.formatSettings, currency } : settingsStore.formatSettings
  return formatCurrency(value, settings)
}

const settled = computed(() => (props.expense.splits || []).every(s => s.is_settled))

// A settled split expense is part of a closed balance: it can be edited in
// part, never deleted.
const canDelete = computed(() => !(props.expense.is_split && settled.value))

const rows = computed(() => {
  const e = props.expense
  const category = e.category ? `${e.category.icon || ''} ${categoryLabel(e.category)}`.trim() : ''
  return [
    { label: t('expenses.detail.date'), value: formatDate(e.date, settingsStore.dateSettings) },
    { label: t('expenses.detail.category'), value: e.subcategory ? `${category} › ${categoryLabel(e.subcategory)}` : category },
    e.property && { label: t('expenses.modal.homeLabel'), value: e.property.name },
    e.project && { label: t('expenses.detail.project'), value: `${e.project.icon || ''} ${e.project.name}`.trim() },
    e.paid_by && { label: t('expenses.paidBy'), value: e.paid_by.name }
  ].filter(Boolean)
})
</script>
