<template>
	<DatepickerShell
		v-model:open="isPopupOpen"
		:sheet-title="$t('misc.dateRange')"
		:selections="selections"
	>
		<template #trigger="{toggle}">
			<slot
				name="trigger"
				:toggle="toggle"
				:button-text="buttonText"
			/>
		</template>
		<template #default>
			<div class="date-fields">
				<label class="label">
					{{ $t('input.datepickerRange.from') }}
					<input
						v-model="from"
						class="input"
						type="text"
					>
				</label>
				<label class="label">
					{{ $t('input.datepickerRange.to') }}
					<input
						v-model="to"
						class="input"
						type="text"
					>
				</label>
			</div>

			<CalendarMonth
				mode="range"
				:range-start="rangeStart"
				:range-end="rangeEnd"
				@pick="pickDay"
			/>
		</template>
	</DatepickerShell>
</template>

<script lang="ts" setup>
import {computed, ref} from 'vue'
import {useI18n} from 'vue-i18n'

import {parseDateOrString} from '@/helpers/time/parseDateOrString'
import {formatDate} from '@/helpers/time/formatDate'
import {parseDateMath} from '@/helpers/time/parseDateMath'

import {useRangePick} from '@/composables/useRangePick'

import CalendarMonth from '@/components/input/datepicker/CalendarMonth.vue'
import DatepickerShell from '@/components/date/DatepickerShell.vue'
import {DATE_RANGES, findRangePreset} from '@/components/date/dateRanges'

const props = withDefaults(defineProps<{
	// null for a side that's been cleared (the Custom option) — emitted, so accepted too.
	modelValue?: {
		dateFrom: string | null,
		dateTo: string | null,
	},
}>(), {
	modelValue: () => ({dateFrom: null, dateTo: null}),
})

const emit = defineEmits<{
	'update:modelValue': [value: {
		dateFrom: string | null,
		dateTo: string | null
	}]
}>()

const {t} = useI18n({useScope: 'global'})

const from = computed({
	get: () => props.modelValue.dateFrom ?? '',
	set: value => emitRange(value, to.value),
})
const to = computed({
	get: () => props.modelValue.dateTo ?? '',
	set: value => emitRange(from.value, value),
})

function emitRange(dateFrom: string, dateTo: string) {
	emit('update:modelValue', {
		dateFrom: dateFrom || null,
		dateTo: dateTo || null,
	})
}

function asDate(value: string): Date | null {
	const parsed = parseDateOrString(value, null)
	return parsed instanceof Date ? parsed : parseDateMath(value)
}

// Datemath ends are exclusive (`now/d+1d` is tomorrow 00:00), so step back into the last included day.
function asEndDate(value: string): Date | null {
	const parsed = parseDateOrString(value, null)
	if (parsed instanceof Date) {
		return parsed
	}
	const end = parseDateMath(value)
	return end && new Date(end.getTime() - 1)
}

const isPopupOpen = ref(false)

const {rangeStart, rangeEnd, pickDay, reset: resetPendingRange} = useRangePick(
	() => asDate(from.value),
	() => asEndDate(to.value),
	// Inclusive end: a range ending "Sep 22" should cover the whole 22nd.
	(start, end) => emitRange(formatDate(start, 'YYYY-MM-DD 00:00'), formatDate(end, 'YYYY-MM-DD 23:59')),
	isPopupOpen,
)

function setDateRange(range: readonly [string, string]) {
	resetPendingRange()
	emitRange(...range)
}

const preset = computed(() => findRangePreset(from.value, to.value))

const selections = computed(() => [
	{
		key: 'custom',
		label: t('misc.custom'),
		active: !preset.value,
		onSelect: () => setDateRange(['', '']),
	},
	...Object.entries(DATE_RANGES).map(([text, range]) => ({
		key: text,
		label: t(`input.datepickerRange.ranges.${text}`),
		active: preset.value === text,
		onSelect: () => setDateRange(range),
	})),
])

const buttonText = computed<string>(() => {
	if (from.value === '' || to.value === '') {
		return t('task.show.select')
	}

	// Show the preset's name when the range matches one, rather than the raw datemath.
	if (preset.value) {
		return t(`input.datepickerRange.ranges.${preset.value}`)
	}

	return t('input.datepickerRange.fromto', {
		from: from.value,
		to: to.value,
	})
})
</script>

<style lang="scss" scoped>
.date-fields {
	display: flex;
	gap: .5rem;
	margin-block-end: .5rem;

	.label {
		flex: 1;
	}
}
</style>
