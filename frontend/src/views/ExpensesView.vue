<template>
  <div class="space-y-4">
    <!-- Header -->
    <div class="flex items-center justify-between">
      <h1 class="text-2xl sm:text-3xl font-bold text-ink">{{ t('expenses.title') }}</h1>
      <Button v-if="activeTab === 'lista'" @click="showAddExpense = true">
        <svg class="w-5 h-5 sm:mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
        <span class="hidden sm:inline">{{ t('expenses.addButton') }}</span>
      </Button>
    </div>

    <!-- Tab bar: list / balance -->
    <div class="flex gap-1">
      <button
        v-for="tab in expenseTabs"
        :key="tab.id"
        @click="activeTab = tab.id"
        :class="[
          'flex items-center gap-1.5 px-3 py-2 rounded-lg text-sm font-medium whitespace-nowrap transition-colors',
          activeTab === tab.id
            ? 'bg-blue-100 dark:bg-blue-900/50 text-blue-700 dark:text-blue-300'
            : 'text-ink-soft hover:bg-surface-2'
        ]"
      >
        <span>{{ tab.icon }}</span>
        <span>{{ tab.label }}</span>
      </button>
    </div>

    <!-- Balance tab -->
    <BalanceSection v-if="activeTab === 'bilancio'" />

    <!-- Long-term debts tab -->
    <DebtsSection v-if="activeTab === 'debiti'" />

    <!-- Tab: Lista -->
    <template v-if="activeTab === 'lista'">

    <!-- Filtri -->
    <Card class="p-4">
      <!-- Mobile: filtri collassabili -->
      <div class="sm:hidden">
        <div class="flex items-center justify-between">
          <button
            @click="filtersOpen = !filtersOpen"
            class="flex items-center gap-2 text-sm font-medium text-ink-soft"
            :aria-expanded="filtersOpen"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2a1 1 0 01-.293.707L13 13.414V19a1 1 0 01-.553.894l-4 2A1 1 0 017 21v-7.586L3.293 6.707A1 1 0 013 6V4z" />
            </svg>
            {{ t('expenses.filters.filtersLabel') }}
            <span
              v-if="activeFiltersCount > 0"
              class="inline-flex items-center justify-center w-5 h-5 text-xs font-bold text-white bg-blue-600 rounded-full"
            >
              {{ activeFiltersCount }}
            </span>
          </button>
          <div class="flex items-center gap-2">
            <span class="text-xs text-ink-muted">
              {{ expensesStore.total > 0 ? `${expensesStore.expenses.length} / ${expensesStore.total}` : '' }}
            </span>
            <Button v-if="hasActiveFilters" @click="resetFilters" variant="secondary" size="sm">
              {{ t('expenses.filters.reset') }}
            </Button>
          </div>
        </div>

        <!-- Collapsible filter panel (mobile) -->
        <Transition name="filter-expand">
          <div v-if="filtersOpen" class="mt-3 space-y-3 border-t border-line pt-3">
            <!-- Search -->
            <div class="relative">
              <svg class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-ink-faint" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0" />
              </svg>
              <input
                v-model="filters.search"
                @input="onFiltersChanged"
                type="search"
                :placeholder="t('expenses.filters.searchPlaceholderShort')"
                class="w-full h-11 pl-9 pr-4 border border-line rounded-[10px]
                       bg-surface text-ink text-base
                       focus:outline-none focus:ring-2 focus:ring-accent"
              />
            </div>
            <div class="grid grid-cols-2 gap-2">
              <SelectField :label="t('expenses.filters.categoryLabel')">
                <select v-model="filters.categoryId" @change="onCategoryChanged">
                  <option value="">{{ t('expenses.filters.allCategoriesShort') }}</option>
                  <option v-for="cat in categories" :key="cat.id" :value="cat.id">{{ cat.icon }} {{ categoryLabel(cat) }}</option>
                </select>
              </SelectField>
              <SelectField :label="t('expenses.filters.projectLabel')">
                <select v-model="filters.projectId" @change="onFiltersChanged">
                  <option value="">{{ t('expenses.filters.allProjectsShort') }}</option>
                  <option v-for="proj in projects" :key="proj.id" :value="proj.id">{{ proj.icon }} {{ proj.name }}</option>
                </select>
              </SelectField>
              <SelectField class="col-span-2" :label="t('expenses.filters.subcategoryLabel')" :disabled="!filters.categoryId">
                <select v-model="filters.subcategoryId" @change="onFiltersChanged" :disabled="!filters.categoryId">
                  <option value="">{{ t('expenses.filters.allSubcategoriesShort') }}</option>
                  <option :value="NO_SUBCATEGORY">{{ t('expenses.modal.subcategoryNone') }}</option>
                  <option v-for="sub in subcategoryOptions" :key="sub.id" :value="sub.id">{{ categoryLabel(sub) }}</option>
                </select>
              </SelectField>
              <DateRangeField
                class="col-span-2"
                :from="filters.from"
                :to="filters.to"
                :from-label="t('expenses.filters.fromLabel')"
                :to-label="t('expenses.filters.toLabel')"
                clearable
                @update:range="onRangeChanged"
              />
            </div>
            <SelectField :label="t('expenses.filters.sortLabel')">
              <select v-model="sortOption">
                <option value="date_desc">{{ t('expenses.sort.dateDesc') }}</option>
                <option value="date_asc">{{ t('expenses.sort.dateAsc') }}</option>
                <option value="amount_desc">{{ t('expenses.sort.amountDesc') }}</option>
                <option value="amount_asc">{{ t('expenses.sort.amountAsc') }}</option>
                <option value="description_asc">{{ t('expenses.sort.descriptionAsc') }}</option>
              </select>
            </SelectField>
            <button
              type="button"
              @click="toggleUnsettledOnly"
              :aria-pressed="filters.unsettledOnly"
              :class="[
                'flex items-center gap-1.5 h-11 px-3 rounded-[10px] border text-sm font-medium whitespace-nowrap transition-colors',
                filters.unsettledOnly
                  ? 'border-warning/40 bg-warning/10 text-warning-soft'
                  : 'border-line bg-surface text-ink-soft hover:bg-surface-2'
              ]"
            >
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              {{ t('expenses.filters.unsettledOnly') }}
            </button>
          </div>
        </Transition>
      </div>

      <!-- Desktop: filters always visible, in a row -->
      <div class="hidden sm:block space-y-3">
        <div class="relative">
          <svg class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-ink-faint" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0" />
          </svg>
          <input
            v-model="filters.search"
            @input="onFiltersChanged"
            type="text"
            :placeholder="t('expenses.filters.searchPlaceholderLong')"
            class="w-full h-[38px] pl-9 pr-4 border border-line rounded-[10px]
                   bg-surface text-ink text-sm
                   focus:outline-none focus:ring-2 focus:ring-accent"
          />
        </div>

        <!-- One control language across the row: every filter is the same
             bordered field with its label inside, so the row reads as a row
             and not as loose labels around native boxes. -->
        <div class="flex flex-wrap items-center gap-2">
          <SelectField class="sm:w-56" :label="t('expenses.filters.categoryLabel')">
            <select v-model="filters.categoryId" @change="onCategoryChanged">
              <option value="">{{ t('expenses.filters.allCategoriesShort') }}</option>
              <option v-for="cat in categories" :key="cat.id" :value="cat.id">{{ cat.icon }} {{ categoryLabel(cat) }}</option>
            </select>
          </SelectField>

          <SelectField class="sm:w-56" :label="t('expenses.filters.subcategoryLabel')" :disabled="!filters.categoryId">
            <select v-model="filters.subcategoryId" @change="onFiltersChanged" :disabled="!filters.categoryId">
              <option value="">{{ t('expenses.filters.allSubcategoriesShort') }}</option>
              <option :value="NO_SUBCATEGORY">{{ t('expenses.modal.subcategoryNone') }}</option>
              <option v-for="sub in subcategoryOptions" :key="sub.id" :value="sub.id">{{ categoryLabel(sub) }}</option>
            </select>
          </SelectField>

          <SelectField class="sm:w-56" :label="t('expenses.filters.projectLabel')">
            <select v-model="filters.projectId" @change="onFiltersChanged">
              <option value="">{{ t('expenses.filters.allProjectsShort') }}</option>
              <option v-for="proj in projects" :key="proj.id" :value="proj.id">{{ proj.icon }} {{ proj.name }}</option>
            </select>
          </SelectField>

          <DateRangeField
            :from="filters.from"
            :to="filters.to"
            :from-label="t('expenses.filters.fromLabel')"
            :to-label="t('expenses.filters.toLabel')"
            clearable
            @update:range="onRangeChanged"
          />

          <div class="flex flex-wrap items-center gap-2">
            <SelectField class="sm:w-48" :label="t('expenses.filters.sortLabel')">
              <select v-model="sortOption">
                <option value="date_desc">{{ t('expenses.sort.dateDesc') }}</option>
                <option value="date_asc">{{ t('expenses.sort.dateAsc') }}</option>
                <option value="amount_desc">{{ t('expenses.sort.amountDesc') }}</option>
                <option value="amount_asc">{{ t('expenses.sort.amountAsc') }}</option>
                <option value="description_asc">{{ t('expenses.sort.descriptionAsc') }}</option>
              </select>
            </SelectField>

            <button
              type="button"
              @click="toggleUnsettledOnly"
              :aria-pressed="filters.unsettledOnly"
              :class="[
                'flex items-center gap-1.5 h-[38px] px-3 rounded-[10px] border text-sm font-medium whitespace-nowrap transition-colors',
                filters.unsettledOnly
                  ? 'border-warning/40 bg-warning/10 text-warning-soft'
                  : 'border-line bg-surface text-ink-soft hover:bg-surface-2'
              ]"
            >
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              {{ t('expenses.filters.unsettledOnly') }}
            </button>

            <button
              v-if="hasActiveFilters"
              type="button"
              @click="resetFilters"
              class="h-[38px] px-3 rounded-[10px] text-sm font-medium text-ink-soft hover:bg-surface-2 transition-colors"
            >
              {{ t('expenses.filters.reset') }}
            </button>
          </div>
        </div>

        <div v-if="hasActiveFilters || expensesStore.total > 0" class="text-xs text-ink-muted">
          {{ t('expenses.list.shownCount', { n: expensesStore.expenses.length }) }}
          <span v-if="expensesStore.total > 0"> {{ t('expenses.list.ofTotal', { n: expensesStore.total }) }}</span>
          <span v-if="filters.projectId"> {{ t('expenses.list.filterProjectInfo', { name: selectedProjectName }) }}</span>
          <span v-if="filters.categoryId"> {{ t('expenses.list.filterCategoryInfo', { name: selectedCategoryName }) }}</span>
          <span v-if="filters.subcategoryId"> {{ t('expenses.list.filterSubcategoryInfo', { name: selectedSubcategoryName }) }}</span>
        </div>
      </div>
    </Card>

    <!-- Expense list -->
    <Card class="p-4 sm:p-6">
      <div v-if="expensesStore.loading && expensesStore.expenses.length === 0" class="text-center py-8 text-ink-soft">
        {{ t('expenses.list.loading') }}
      </div>

      <div v-else-if="expensesStore.expenses.length === 0" class="text-center py-8 text-ink-soft">
        <span v-if="hasActiveFilters">{{ t('expenses.list.emptyFiltered') }}</span>
        <span v-else>{{ t('expenses.list.empty') }}</span>
      </div>

      <div v-else class="space-y-3">
        <div
          v-for="expense in expensesStore.expenses"
          :key="expense.id"
          :ref="(el) => registerRow(expense.id, el)"
          class="p-3 sm:p-4 border border-line rounded-lg cursor-pointer
                 hover:bg-surface-2 transition-colors group
                 focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500"
          :class="{ 'search-flash': isHighlighted(expense.id) }"
          role="button"
          tabindex="0"
          @click="viewingExpense = expense"
          @keydown.enter.self="viewingExpense = expense"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="flex-1 min-w-0">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="font-medium text-ink line-clamp-2">
                  {{ expense.description || t('expenses.noDescription') }}
                </span>
                <Badge v-if="expense.is_split" variant="info">
                  {{ t('expenses.splitBadge') }}
                </Badge>
                <Badge
                  v-if="expense.is_split"
                  :variant="isExpenseSettled(expense) ? 'positive' : 'warning'"
                >
                  {{ isExpenseSettled(expense) ? t('expenses.settled') : t('expenses.unsettled') }}
                </Badge>
              </div>
              <div class="text-sm text-ink-soft mt-1 flex flex-wrap items-center gap-2">
                <span>{{ formatDate(expense.date) }}</span>
                <span
                  v-if="expense.category"
                  class="px-2 py-0.5 bg-surface-2 rounded text-xs"
                >
                  {{ categoryLabel(expense.category) }}
                </span>
                <Badge v-if="expense.project" variant="neutral">
                  {{ expense.project.icon }} {{ expense.project.name }}
                </Badge>
                <span v-if="expense.is_split && expense.paid_by" class="text-xs flex items-center gap-1 max-w-full overflow-hidden">
                  <span class="hidden sm:inline">{{ t('expenses.paidBy') }}</span>
                  <span class="truncate">{{ expense.paid_by.name }}</span>
                  <svg class="w-3 h-3 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14 5l7 7m0 0l-7 7m7-7H3" />
                  </svg>
                  <span class="truncate">{{ getSplitPartners(expense) }}</span>
                </span>
              </div>
            </div>
            <div class="text-right shrink-0">
              <div class="text-xl font-bold text-ink">
                {{ formatCurrency(expense.amount) }}
              </div>
              <div v-if="expense.original_currency" class="text-xs text-ink-faint">
                ({{ formatOriginalCurrency(expense.original_amount, expense.original_currency) }})
              </div>
              <div v-if="expense.is_split && expense.splits?.length" class="text-xs text-ink-muted">
                {{ t('expenses.shareEach', { amount: formatCurrency(expense.splits[0]?.amount || 0) }) }}
              </div>
              <div v-if="expense.bill_id" class="text-xs text-ink-muted mt-1">
                {{ t('expenses.fromBill') }}
              </div>
              <!-- Actions: on mobile always visible, on desktop hover -->
              <div
                v-if="isOwner(expense) && !expense.bill_id"
                class="flex gap-1 justify-end mt-1 [@media(hover:hover)]:opacity-0 [@media(hover:hover)]:group-hover:opacity-100 transition-opacity"
              >
                <button
                  @click.stop="editExpense(expense)"
                  class="p-1.5 text-blue-600 hover:text-blue-700 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded"
                  :aria-label="t('expenses.editAria')"
                >
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                  </svg>
                </button>
                <button
                  v-if="!(expense.is_split && isExpenseSettled(expense))"
                  @click.stop="deleteExpenseConfirm(expense.id)"
                  class="p-1.5 text-danger-soft hover:bg-danger/10 rounded"
                  :aria-label="t('expenses.deleteAria')"
                >
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                  </svg>
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Infinite scroll sentinel + loading indicator -->
        <div ref="sentinel" class="py-2 flex justify-center">
          <svg
            v-if="expensesStore.loading && expensesStore.expenses.length > 0"
            class="w-5 h-5 animate-spin text-blue-500"
            fill="none" viewBox="0 0 24 24"
          >
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8H4z" />
          </svg>
          <span
            v-else-if="!expensesStore.hasMore && expensesStore.expenses.length > 0 && expensesStore.total > 0"
            class="text-xs text-ink-faint"
          >
            {{ t('expenses.list.allShown', { n: expensesStore.total }) }}
          </span>
        </div>
      </div>
    </Card>

    </template>

    <AddExpenseModal
      v-if="showAddExpense"
      @close="showAddExpense = false"
      @created="onExpenseCreated"
    />

    <ExpenseDetailModal
      v-if="viewingExpense"
      :expense="viewingExpense"
      :can-edit="isOwner(viewingExpense) && !viewingExpense.bill_id"
      @close="viewingExpense = null"
      @edit="(expense) => { viewingExpense = null; editExpense(expense) }"
      @delete="(expense) => { viewingExpense = null; deleteExpenseConfirm(expense.id) }"
    />

    <EditExpenseModal
      v-if="showEditExpense && editingExpense"
      :expense="editingExpense"
      @close="showEditExpense = false; editingExpense = null"
      @updated="onExpenseUpdated"
    />
  </div>
</template>

<script setup>
defineOptions({ name: 'ExpensesView' })

import { ref, computed, onMounted, onActivated, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Badge from '@/components/common/Badge.vue'
import { useExpensesStore } from '@/stores/expenses'
import { useAuthStore } from '@/stores/auth'
import { useSettingsStore } from '@/stores/settings'
import { useHighlight } from '@/composables/useHighlight'
import { useConfirm } from '@/composables/useConfirm'
import { categoryLabel } from '@/utils/categoryLabel'
import { formatDate as _formatDate, formatCurrency as _formatCurrency } from '@/utils/dateFormatter'
import { categoriesAPI, projectsAPI } from '@/api/client'
import Card from '@/components/common/Card.vue'
import Button from '@/components/common/Button.vue'
import DateRangeField from '@/components/common/DateRangeField.vue'
import SelectField from '@/components/common/SelectField.vue'
import AddExpenseModal from '@/components/expenses/AddExpenseModal.vue'
import EditExpenseModal from '@/components/expenses/EditExpenseModal.vue'
import ExpenseDetailModal from '@/components/expenses/ExpenseDetailModal.vue'
import BalanceSection from '@/components/balance/BalanceSection.vue'
import DebtsSection from '@/components/balance/DebtsSection.vue'
import { apiErrorMessage } from '@/utils/apiError'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const expensesStore = useExpensesStore()
const authStore = useAuthStore()
const settingsStore = useSettingsStore()
const { confirm } = useConfirm()
const { isHighlighted, registerRow } = useHighlight({
  source: () => expensesStore.expenses,
})

const expenseTabs = computed(() => [
  { id: 'lista',    label: t('expenses.tabs.list'),    icon: '📋' },
  { id: 'bilancio', label: t('expenses.tabs.balance'), icon: '⚖️' },
  { id: 'debiti',   label: t('expenses.tabs.debts'),   icon: '🏦' },
])

const validTabs = ['lista', 'bilancio', 'debiti']
const activeTab = ref(validTabs.includes(route.query.tab) ? route.query.tab : 'lista')
const showAddExpense = ref(false)
const showEditExpense = ref(false)
const editingExpense = ref(null)
const viewingExpense = ref(null)
const categories = ref([])
const projects = ref([])
const filtersOpen = ref(false)

const filters = ref({
  search: '',
  categoryId: '',
  subcategoryId: '',
  projectId: '',
  from: '',
  to: '',
  unsettledOnly: false
})

const sortOption = ref('date_desc')

// Current filters snapshot for infinite scroll
const currentFilters = ref({})

// Watch sort changes → reset and refetch server-side
watch(sortOption, () => onFiltersChanged())

const hasActiveFilters = computed(() =>
  filters.value.search || filters.value.categoryId || filters.value.subcategoryId || filters.value.projectId ||
  filters.value.from || filters.value.to || filters.value.unsettledOnly
)

const activeFiltersCount = computed(() => {
  let count = 0
  if (filters.value.search) count++
  if (filters.value.categoryId) count++
  if (filters.value.subcategoryId) count++
  if (filters.value.projectId) count++
  if (filters.value.from) count++
  if (filters.value.to) count++
  if (filters.value.unsettledOnly) count++
  return count
})

const selectedCategoryName = computed(() => {
  const cat = categories.value.find(c => c.id === filters.value.categoryId)
  return cat ? `${cat.icon} ${categoryLabel(cat)}` : ''
})

// Subcategories of the selected category; the second select only exists once a
// category is picked, because a subcategory id alone means nothing to the user.
const subcategoryOptions = computed(() => {
  const cat = categories.value.find(c => c.id === filters.value.categoryId)
  return cat?.subcategories ?? []
})

// Sent as subcategory_id to select expenses filed under no subcategory.
const NO_SUBCATEGORY = 'none'

const selectedSubcategoryName = computed(() => {
  if (filters.value.subcategoryId === NO_SUBCATEGORY) return t('expenses.modal.subcategoryNone')
  const sub = subcategoryOptions.value.find(s => s.id === filters.value.subcategoryId)
  return sub ? categoryLabel(sub) : ''
})

const selectedProjectName = computed(() => {
  const proj = projects.value.find(p => p.id === filters.value.projectId)
  return proj ? `${proj.icon || ''} ${proj.name}` : ''
})

function buildParams() {
  const params = { sort: sortOption.value }
  if (filters.value.search) params.search = filters.value.search
  if (filters.value.categoryId) params.category_id = filters.value.categoryId
  if (filters.value.subcategoryId) params.subcategory_id = filters.value.subcategoryId
  if (filters.value.projectId) params.project_id = filters.value.projectId
  if (filters.value.from) params.from = filters.value.from
  if (filters.value.to) params.to = filters.value.to
  if (filters.value.unsettledOnly) params.unsettled_only = 'true'
  return params
}

function toggleUnsettledOnly() {
  filters.value.unsettledOnly = !filters.value.unsettledOnly
  onFiltersChanged()
}

// A subcategory belongs to one category: changing the category drops it.
function onCategoryChanged() {
  filters.value.subcategoryId = ''
  onFiltersChanged()
}

function onRangeChanged({ from, to }) {
  filters.value.from = from
  filters.value.to = to
  onFiltersChanged()
}

function onFiltersChanged() {
  filtersFromLink = false
  const params = buildParams()
  currentFilters.value = params
  expensesStore.fetchExpenses(params, { page: 1 })
}

function applyFilters() {
  onFiltersChanged()
}

// Whether the current filters were put there by a link rather than by the user
// touching the controls: those belong to that one visit.
let filtersFromLink = false

// Filters a link can carry, e.g. the dashboard's subcategory chart:
// /expenses?category_id=3&subcategory_id=7&from=2026-10-01&to=2026-10-12
const ROUTE_FILTER_KEYS = ['category_id', 'subcategory_id', 'from', 'to']

// Replaces the filters with the ones in the URL, then drops them from the URL:
// this view is kept alive, so the same link followed twice must still read as
// a query change. Returns whether the URL carried any.
function applyRouteFilters() {
  const q = route.query
  // Kept alive, the watcher below also sees other pages' queries.
  if (route.name !== 'expenses' || !ROUTE_FILTER_KEYS.some((k) => q[k])) return false
  const id = (v) => (v ? Number(v) : '')
  filters.value = {
    search: '',
    categoryId: id(q.category_id),
    subcategoryId: q.subcategory_id === NO_SUBCATEGORY ? NO_SUBCATEGORY : id(q.subcategory_id),
    projectId: '',
    from: q.from || '',
    to: q.to || '',
    unsettledOnly: false
  }
  activeTab.value = 'lista'
  const rest = { ...q }
  ROUTE_FILTER_KEYS.forEach((k) => delete rest[k])
  router.replace({ query: rest })
  return true
}

function resetFilters() {
  filtersFromLink = false
  filters.value = { search: '', categoryId: '', subcategoryId: '', projectId: '', from: '', to: '', unsettledOnly: false }
  const params = { sort: sortOption.value }
  currentFilters.value = params
  expensesStore.fetchExpenses(params, { page: 1 })
}

async function loadMore() {
  await expensesStore.fetchMore(currentFilters.value)
}

// ── Infinite scroll ──────────────────────────────────────────────────────────
const sentinel = ref(null)
let observer = null

function setupIntersectionObserver() {
  if (!sentinel.value) return
  observer = new IntersectionObserver(
    (entries) => {
      if (entries[0].isIntersecting) loadMore()
    },
    { rootMargin: '200px' } // trigger 200px before sentinel enters viewport
  )
  observer.observe(sentinel.value)
}

function formatCurrency(value) {
  return _formatCurrency(value, settingsStore.formatSettings)
}

function formatOriginalCurrency(value, currency) {
  return _formatCurrency(value, { ...settingsStore.formatSettings, currency })
}

function formatDate(dateStr) {
  return _formatDate(dateStr, settingsStore.dateSettings)
}

function isOwner(expense) {
  return expense.user_id === authStore.user?.id
}

function isExpenseSettled(expense) {
  if (!expense.is_split || !expense.splits || expense.splits.length === 0) return true
  return expense.splits.every(s => s.is_settled)
}

function getSplitPartners(expense) {
  if (!expense.is_split || !expense.splits) return ''
  return expense.splits
    .filter(s => s.member_id !== expense.paid_by_member_id && s.member)
    .map(s => s.member.name)
    .join(', ')
}

function editExpense(expense) {
  editingExpense.value = expense
  showEditExpense.value = true
}

function onExpenseCreated() {
  showAddExpense.value = false
  applyFilters()
}

function onExpenseUpdated() {
  showEditExpense.value = false
  editingExpense.value = null
  applyFilters()
}

async function deleteExpenseConfirm(id) {
  const ok = await confirm({
    title: t('expenses.deleteConfirmTitle'),
    message: t('expenses.deleteConfirmMessage'),
    confirmText: t('expenses.deleteConfirmAction'),
    variant: 'danger'
  })
  if (ok) {
    try {
      await expensesStore.deleteExpense(id)
    } catch (err) {
      window.$toast?.error(t('expenses.deleteError', { error: apiErrorMessage(err) }))
    }
  }
}

async function fetchFiltersData() {
  try {
    const [catRes, projRes] = await Promise.all([
      categoriesAPI.list(),
      projectsAPI.list()
    ])
    categories.value = catRes.data || []
    projects.value = projRes.data?.projects || projRes.data || []
  } catch (err) {
    console.error('Error fetching filter data:', err)
  }
}

// Comparator matching the active sort so `ensureExpense` can insert a
// deep-link target in the right row rather than prepending (which would
// stick an old expense at the top of a date-desc list).
function expenseComparator() {
  switch (sortOption.value) {
    case 'date_asc':        return (a, b) => new Date(a.date) - new Date(b.date)
    case 'amount_desc':     return (a, b) => b.amount - a.amount
    case 'amount_asc':      return (a, b) => a.amount - b.amount
    case 'description_asc': return (a, b) => (a.description || '').localeCompare(b.description || '')
    case 'date_desc':
    default:                return (a, b) => new Date(b.date) - new Date(a.date)
  }
}

// Surface a `?highlight=<id>` target: if it isn't in the already-loaded
// list, pull the single row so useHighlight can scroll/flash it.
async function applyHighlightTarget() {
  const targetId = Number(route.query.highlight)
  if (!Number.isFinite(targetId) || targetId <= 0) return
  if (expensesStore.expenses.some(e => e.id === targetId)) return
  await expensesStore.ensureExpense(targetId, { comparator: expenseComparator() })
}

onMounted(async () => {
  fetchFiltersData()
  if (applyRouteFilters()) filtersFromLink = true
  const params = buildParams()
  currentFilters.value = params
  await expensesStore.fetchExpenses(params, { page: 1 })
  await applyHighlightTarget()
  setupIntersectionObserver()
})

// The active household loads after mount; switching it remounts the view.
watch(
  () => settingsStore.householdId,
  async (id, prev) => {
    if (!id || id === prev) return
    await expensesStore.fetchExpenses(currentFilters.value, { page: 1 })
    await applyHighlightTarget()
  },
)

// ExpensesView is cached by <keep-alive> in App.vue, so a second click on a
// global-search result (same route, new `highlight`) does NOT re-run
// onMounted. Watch the query so deep-links keep working on re-entry.
watch(
  () => route.query.highlight,
  (next, prev) => {
    if (next === prev) return
    applyHighlightTarget()
  },
)

watch(
  () => ROUTE_FILTER_KEYS.map((k) => route.query[k] ?? '').join('|'),
  () => {
    if (!applyRouteFilters()) return
    onFiltersChanged()
    filtersFromLink = true // the fetch above is the link's doing, not the user's
  },
)

// This view is kept alive, so a query-only navigation (e.g. /balance →
// /expenses?tab=bilancio) never re-runs setup: the tab must follow the query.
watch(
  () => route.query.tab,
  (next) => {
    if (validTabs.includes(next)) activeTab.value = next
  },
)

// The view is kept alive, so its filters outlive the visit. A link-driven
// filter (the dashboard drill-through) must not: opening Expenses from the nav
// shows the whole list, never the period someone drilled into earlier. Filters
// the user set by hand stay, as they would on any other page.
onActivated(() => {
  if (!filtersFromLink) return
  if (ROUTE_FILTER_KEYS.some((k) => route.query[k])) return
  resetFilters()
})

onUnmounted(() => {
  observer?.disconnect()
})
</script>

<style scoped>
.filter-expand-enter-active,
.filter-expand-leave-active {
  transition: opacity 0.2s ease, max-height 0.25s ease;
  overflow: hidden;
  max-height: 500px;
}
.filter-expand-enter-from,
.filter-expand-leave-to {
  opacity: 0;
  max-height: 0;
}
</style>
