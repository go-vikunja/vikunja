<template>
	<div class="daily-report">
		<header class="report-header">
			<div>
				<p class="report-eyebrow">工时与报表</p>
				<h1 class="title is-3">工时统计</h1>
				<p class="report-muted">按项目、人员和日期核对每日投入。工时请在对应任务中记录。</p>
			</div>
			<div class="report-exports">
				<XButton variant="secondary" icon="download" :disabled="!canExport || exporting !== null" :loading="exporting === 'excel'" @click="exportReport('excel')">
					导出工时表（Excel）
				</XButton>
				<XButton variant="secondary" icon="download" :disabled="exporting !== null" @click="openWeeklyExport">
					导出周报（Excel）
				</XButton>
			</div>
		</header>

		<Modal :enabled="weeklyOpen" aria-label="导出工时周报" @close="closeWeeklyExport">
			<form class="weekly-export" @submit.prevent="exportReport('weekly')">
				<h2 class="title is-5">导出工时周报</h2>
				<p class="report-muted">默认导出截至今天的最近 7 天，含今天；也可以手动选择起止日期。</p>
				<div class="weekly-export-dates">
					<div class="field">
						<label class="label" for="weekly-export-from">开始日期</label>
						<FormInput id="weekly-export-from" :model-value="weeklyDates.fromDate" type="date" @update:model-value="weeklyDates.fromDate = String($event)" />
					</div>
					<div class="field">
						<label class="label" for="weekly-export-to">结束日期</label>
						<FormInput id="weekly-export-to" :model-value="weeklyDates.toDate" type="date" @update:model-value="weeklyDates.toDate = String($event)" />
					</div>
				</div>
				<div class="report-periods">
					<XButton type="button" variant="secondary" @click="Object.assign(weeklyDates, worklogRollingWeek())">最近 7 天</XButton>
					<XButton
						type="button"
						variant="tertiary"
						:disabled="!validRange"
						@click="Object.assign(weeklyDates, {fromDate, toDate})"
					>使用当前筛选日期</XButton>
				</div>
				<p class="report-muted">{{ reportScopeLabels.join(' · ') }}</p>
				<p v-if="!validWeeklyRange" class="report-feedback" role="alert">请选择有效的开始和结束日期。</p>
				<p v-else-if="weeklyPeople.isError.value" class="report-feedback" role="alert">
					人员选项加载失败。<XButton type="button" variant="tertiary" @click="weeklyPeople.refetch()">重试</XButton>
				</p>
				<p v-else-if="weeklyPersonUnavailable" class="report-feedback" role="status">所选人员在周报范围内没有可查看的工时。</p>
				<p v-if="reportError" class="report-feedback" role="alert">{{ reportError }}</p>
				<div class="weekly-export-actions">
					<XButton type="button" variant="tertiary" :disabled="exporting !== null" @click="closeWeeklyExport">
						{{ $t('misc.cancel') }}
					</XButton>
					<XButton
						type="submit"
						icon="download"
						:disabled="!canExportWeekly || exporting !== null"
						:loading="exporting === 'weekly'"
					>下载周报（Excel）</XButton>
				</div>
			</form>
		</Modal>

		<Card title="筛选条件">
			<div class="report-filters">
				<div class="field">
					<label class="label" for="daily-report-project">项目</label>
					<FormSelect id="daily-report-project" :model-value="projectId" @update:model-value="selectProject" :options="projectOptions" />
				</div>
				<div class="field">
					<label class="label" for="daily-report-from">开始日期</label>
					<FormInput id="daily-report-from" :model-value="fromDate" type="date" @update:model-value="setFilters({fromDate: String($event ?? '')})" />
				</div>
				<div class="field">
					<label class="label" for="daily-report-to">结束日期</label>
					<FormInput id="daily-report-to" :model-value="toDate" type="date" @update:model-value="setFilters({toDate: String($event ?? '')})" />
				</div>
				<div class="field">
					<label class="label" for="daily-report-user">人员</label>
					<FormSelect id="daily-report-user" :model-value="userId" :options="peopleOptions" :loading="validRange && peopleQuery.isFetching.value" @update:model-value="setFilters({userId: worklogReportId($event)})" />
				</div>
			</div>
			<div class="report-filter-tools">
				<XButton
					v-if="currentUserId"
					type="button"
					variant="secondary"
					:aria-pressed="isMyWeek"
					@click="showMyWeek"
				>{{ $t('worklogReport.title') }}</XButton>
				<div class="report-periods" role="group" aria-label="日期快捷选择">
					<XButton
						v-for="period in worklogPeriods"
						:key="period"
						type="button"
						variant="secondary"
						:aria-pressed="matchesPeriod(period)"
						@click="setFilters(worklogDatePeriod(period))"
					>{{ periodLabels[period] }}</XButton>
				</div>
				<XButton type="button" variant="tertiary" :disabled="!validRange" @click="copyReportLink">复制筛选链接</XButton>
				<XButton v-if="taskId" type="button" variant="tertiary" @click="setFilters({taskId: 0})">清除任务筛选 #{{ taskId }}</XButton>
			</div>
			<p v-if="validRange" class="report-muted">导出范围：{{ exportScope }}</p>
			<div v-if="validRange && peopleQuery.isError.value" class="report-feedback" role="alert">
				人员选项加载失败。<XButton variant="tertiary" @click="peopleQuery.refetch()">重试</XButton>
			</div>
			<p v-else-if="validRange && unavailablePerson" class="report-feedback" role="status">
				所选人员在当前范围内没有可查看的工时。可调整范围，或明确选择「全部人员」。
			</p>
			<div class="report-filter-footer">
				<p class="report-muted">{{ $t('task.detail.actions.worklogs.visibility') }}</p>
				<XButton type="button" variant="tertiary" @click="resetFilters">重置筛选</XButton>
			</div>
		</Card>

		<div v-if="!validRange" class="report-feedback" role="alert">请选择有效的开始和结束日期，且结束日期不能早于开始日期。</div>
		<template v-else>
			<div class="report-metrics">
				<Card>
					<p class="metric-label">累计投入</p>
					<strong class="metric-value">{{ summaryQuery.isSuccess.value ? formatMinutes(summaryQuery.data.value?.total_minutes ?? 0) : '—' }}</strong>
				</Card>
				<Card>
					<p class="metric-label">工时记录</p>
					<strong class="metric-value">{{ summaryQuery.isSuccess.value ? summaryQuery.data.value?.record_count ?? 0 : '—' }} <small>条</small></strong>
				</Card>
				<Card>
					<p class="metric-label">参与人员</p>
					<strong class="metric-value">{{ summaryQuery.isSuccess.value ? participantCount : '—' }} <small>人</small></strong>
				</Card>
			</div>

			<Card title="每日投入">
				<div v-if="summaryQuery.isPending.value" class="report-loading">正在获取每日汇总…</div>
				<div v-else-if="summaryQuery.isError.value" class="report-feedback" role="alert">
					加载每日汇总失败。<XButton variant="tertiary" @click="summaryQuery.refetch()">重试</XButton>
				</div>
				<div v-else-if="!summaryQuery.data.value?.days.length" class="report-empty report-empty--in-card">
					当前范围没有工时记录。请打开对应任务，在任务详情填写工时。
				</div>
				<div v-else class="report-table-scroll">
					<table class="report-table">
						<thead>
							<tr><th>日期</th><th>项目</th><th>人员</th><th class="report-number">投入工时</th></tr>
						</thead>
						<tbody>
							<tr v-for="d in summaryQuery.data.value.days" :key="d.work_date + '-' + d.project_id + '-' + d.user_id">
								<td>{{ d.work_date }}</td>
								<td>{{ getProjectTitle({id: d.project_id, title: d.project_title}) }}</td>
								<td>{{ d.username || '#' + d.user_id }}</td>
								<td class="report-number"><strong>{{ formatMinutes(d.minutes) }}</strong></td>
							</tr>
						</tbody>
					</table>
				</div>
				<div class="report-actions">
					<XButton
						variant="secondary"
						icon="download"
						:disabled="!canExport || exporting !== null"
						:loading="exporting === 'excel'"
						@click="exportReport('excel')"
					>
						导出工时表（Excel）
					</XButton>
				</div>
			</Card>

			<Card v-if="isMyWeek" :title="$t('worklogReport.daily')">
				<p class="report-muted">{{ $t('worklogReport.hint') }}</p>
				<div v-if="summaryQuery.isSuccess.value" class="report-table-scroll">
					<table class="report-table">
						<thead><tr><th scope="col">{{ $t('worklogReport.date') }}</th><th scope="col" class="report-number">{{ $t('worklogReport.logged') }}</th></tr></thead>
						<tbody>
							<tr v-for="day in myWeekDays" :key="day.date">
								<th scope="row">{{ day.date }}</th>
								<td class="report-number">{{ day.minutes === null ? $t('worklogReport.noRecord') : formatMinutes(day.minutes) }}</td>
							</tr>
						</tbody>
					</table>
				</div>
			</Card>

			<Card title="工时明细">
				<div v-if="listQuery.isPending.value" class="report-loading">正在获取工时明细…</div>
				<div v-else-if="listQuery.isError.value" class="report-feedback" role="alert">
					加载工时明细失败。<XButton variant="tertiary" @click="listQuery.refetch()">重试</XButton>
				</div>
				<div v-else-if="entries.length === 0" class="report-empty report-empty--in-card">没有匹配的工时记录。</div>
				<div v-else class="report-table-scroll">
					<table class="report-table">
						<thead>
							<tr><th>日期</th><th>项目</th><th>人员</th><th>关联任务</th><th>工作内容</th><th class="report-number">投入工时</th><th>操作</th></tr>
						</thead>
						<tbody>
							<tr v-for="entry in entries" :key="entry.id">
								<td>{{ entry.work_date.slice(0, 10) }}</td>
								<td>{{ getProjectTitle({id: entry.project_id, title: entry.project_title}) }}</td>
								<td>{{ entry.username || '#' + entry.user_id }}</td>
								<td>
									<RouterLink :to="{name: 'task.detail', params: {id: entry.task_id}}" class="report-task-link">
										#{{ entry.task_id }} <Icon icon="external-link-alt" />
									</RouterLink>
								</td>
								<td class="report-comment">
						<span v-if="isMyWeek && !entry.comment.trim()" class="has-text-weight-semibold">{{ $t('worklogReport.noNote') }}</span>
						<template v-else>{{ entry.comment || '—' }}</template>
					</td>
								<td class="report-number"><strong>{{ formatMinutes(entry.minutes) }}</strong></td>
								<td>
									<RouterLink
										v-if="entry.can_edit"
										:to="{name: 'task.detail', params: {id: entry.task_id}, hash: '#task-daily-worklogs'}"
										class="report-task-link"
									>{{ isMyWeek && !entry.comment.trim() ? $t('worklogReport.fillNote') : '在任务中编辑' }}</RouterLink>
									<span v-else>—</span>
								</td>
							</tr>
						</tbody>
					</table>
				</div>
				<div v-if="(listQuery.data.value?.total_pages ?? 0) > 1" class="report-pagination">
					<XButton variant="secondary" :disabled="page <= 1" @click="page--">上一页</XButton>
					<span>{{ page }} / {{ listQuery.data.value?.total_pages }}</span>
					<XButton variant="secondary" :disabled="page >= (listQuery.data.value?.total_pages ?? 0)" @click="page++">下一页</XButton>
				</div>
			</Card>
			<p v-if="reportError && !weeklyOpen" class="report-feedback" role="alert">{{ reportError }}</p>
		</template>
	</div>
</template>

<script setup lang="ts">
import {computed, reactive, ref, watch, onMounted, toRefs} from 'vue'
import {useRoute, useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import Card from '@/components/misc/Card.vue'
import Modal from '@/components/misc/Modal.vue'
import FormSelect from '@/components/input/FormSelect.vue'
import FormInput from '@/components/input/FormInput.vue'
import {useProjects} from '@/composables/useProjects'
import {useCopyToClipboard} from '@/composables/useCopyToClipboard'
import {useBaseStore} from '@/stores/base'
import {useAuthStore} from '@/stores/auth'
import {useTitle} from '@/composables/useTitle'
import {getProjectTitle} from '@/helpers/getProjectTitle'
import {
	downloadWorklogWorkbook,
	downloadWeeklyWorklogReport,
	useWorklogs,
	useWorklogSummary,
	useWorklogPeople,
} from '@/client/queries/worklogs'

import {
	readWorklogReportFilters, validWorklogDateRange, worklogCalendarDays, worklogDatePeriod, worklogPeriods, worklogReportId, worklogRollingWeek,
	writeWorklogReportFilters, type WorklogPeriod, type WorklogReportFilters,
} from '@/helpers/worklogReportFilters'

const route = useRoute()
const router = useRouter()
const copy = useCopyToClipboard()
const {t} = useI18n({useScope: 'global'})
const projects = useProjects()
const baseStore = useBaseStore()
const auth = useAuthStore()
const currentUserId = computed(() => auth.info?.id ?? 0)
useTitle('工时统计')

const selected = reactive(readWorklogReportFilters(route.query))
const {projectId, taskId, fromDate, toDate, userId} = toRefs(selected)
watch(() => route.query, query => {
	if (route.name === 'daily-worklogs') Object.assign(selected, readWorklogReportFilters(query))
})
const page = ref(1)
const validRange = computed(() => validWorklogDateRange(fromDate.value, toDate.value))
const periodLabels: Record<WorklogPeriod, string> = {thisWeek: '本周', lastWeek: '上周', thisMonth: '本月'}
function matchesPeriod(period: WorklogPeriod) {
	const range = worklogDatePeriod(period)
	return range.fromDate === fromDate.value && range.toDate === toDate.value
}
const isMyWeek = computed(() => currentUserId.value > 0 && userId.value === currentUserId.value
	&& projectId.value === 0 && taskId.value === 0 && matchesPeriod('thisWeek'))
function showMyWeek() {
	if (currentUserId.value) {
		setFilters({projectId: 0, taskId: 0, userId: currentUserId.value, ...worklogDatePeriod('thisWeek')})
	}
}
const projectOptions = computed(() => {
	const items = projects.projectsArray.filter(p => p.id > 0)
		.map(p => ({value: p.id, label: getProjectTitle(p) + (p.is_archived ? '（已归档）' : '')}))
	if (projectId.value && !items.some(p => p.value === projectId.value)) {
		items.unshift({value: projectId.value, label: '项目 #' + projectId.value})
	}
	return [{value: 0, label: '全部项目'}, ...items]
})
const filter = computed(() => ({
	project_id: validRange.value ? projectId.value : -1,
	task_id: taskId.value,
	user_id: userId.value,
	from_date: fromDate.value,
	to_date: toDate.value,
}))
const everyoneFilter = computed(() => ({...filter.value, user_id: 0}))
const listQuery = useWorklogs(filter, page)
const summaryQuery = useWorklogSummary(filter)
const peopleQuery = useWorklogPeople(everyoneFilter)
const myWeekDays = computed(() => isMyWeek.value && summaryQuery.isSuccess.value
	? worklogCalendarDays(fromDate.value, toDate.value, summaryQuery.data.value?.days ?? [])
	: [])
const entries = computed(() => listQuery.data.value?.items ?? [])
const peopleOptions = computed(() => {
	const items = (peopleQuery.data.value ?? []).map(person => ({
		value: person.userId,
		label: person.name && person.username && person.name !== person.username
			? `${person.name}（${person.username}）`
			: person.name || person.username || '#' + person.userId,
	}))
	if (userId.value && !items.some(p => p.value === userId.value)) {
		items.unshift({value: userId.value, label: userId.value === currentUserId.value ? t('worklogReport.self') : '人员 #' + userId.value})
	}
	return [{value: 0, label: t('task.detail.actions.worklogs.allPeople')}, ...items]
})
const unavailablePerson = computed(() => userId.value > 0 && peopleQuery.isSuccess.value
	&& !peopleQuery.data.value?.some(person => person.userId === userId.value))
const canExport = computed(() => validRange.value && !summaryQuery.isError.value
	&& (!userId.value || (peopleQuery.isSuccess.value && !unavailablePerson.value)))
const reportScopeLabels = computed(() => [
	projectOptions.value.find(p => p.value === projectId.value)?.label,
	taskId.value ? '任务 #' + taskId.value : undefined,
	peopleOptions.value.find(p => p.value === userId.value)?.label,
].filter(Boolean))
const exportScope = computed(() => [fromDate.value + ' 至 ' + toDate.value, ...reportScopeLabels.value].join(' · '))
const weeklyOpen = ref(false)
const weeklyDates = reactive(worklogRollingWeek())
const validWeeklyRange = computed(() => validWorklogDateRange(weeklyDates.fromDate, weeklyDates.toDate))
const weeklyFilter = computed(() => ({
	...filter.value,
	project_id: weeklyOpen.value && validWeeklyRange.value ? projectId.value : -1,
	from_date: weeklyDates.fromDate,
	to_date: weeklyDates.toDate,
}))
const weeklyPeople = useWorklogPeople(() => ({
	...weeklyFilter.value,
	project_id: userId.value ? weeklyFilter.value.project_id : -1,
	user_id: 0,
}))
const weeklyPersonUnavailable = computed(() => userId.value > 0 && weeklyPeople.isSuccess.value
	&& !weeklyPeople.data.value?.some(person => person.userId === userId.value))
const canExportWeekly = computed(() => validWeeklyRange.value
	&& (!userId.value || (weeklyPeople.isSuccess.value && !weeklyPersonUnavailable.value)))
const participantCount = computed(() => new Set((summaryQuery.data.value?.days ?? []).map(day => day.user_id)).size)
const reportExports = {
	excel: {download: downloadWorklogWorkbook, prefix: '人员工时记录表'},
	weekly: {download: downloadWeeklyWorklogReport, prefix: '工时周报'},
}
type ReportFormat = keyof typeof reportExports
const exporting = ref<ReportFormat | null>(null)
const reportError = ref('')
watch([projectId, taskId, fromDate, toDate, userId], () => {page.value = 1; reportError.value = ''})
watch(weeklyDates, () => {reportError.value = ''})
onMounted(() => {baseStore.setCurrentProject(null)})

function formatMinutes(minutes: number): string {
	return (minutes / 60).toFixed(2) + ' 小时'
}
function setFilters(change: Partial<WorklogReportFilters>) {
	Object.assign(selected, change)
	if (validRange.value) {
		void router.replace({name: 'daily-worklogs', query: {...route.query, ...writeWorklogReportFilters(selected)}})
	}
}
function selectProject(value: string | number) {
	setFilters({projectId: worklogReportId(value), taskId: 0})
}
function resetFilters() {
	setFilters(readWorklogReportFilters({}))
}
async function copyReportLink() {
	const {href} = router.resolve({name: 'daily-worklogs', query: writeWorklogReportFilters(selected)})
	await copy(new URL(href, window.location.href).href)
}
function openWeeklyExport() {
	Object.assign(weeklyDates, worklogRollingWeek())
	reportError.value = ''
	weeklyOpen.value = true
}

function closeWeeklyExport() {
	if (exporting.value === 'weekly') return
	weeklyOpen.value = false
	reportError.value = ''
}

async function exportReport(format: ReportFormat) {
	const weekly = format === 'weekly'
	if (exporting.value !== null || !(weekly ? canExportWeekly.value : canExport.value)) return
	reportError.value = ''
	exporting.value = format
	const activeFilter = weekly ? weeklyFilter.value : filter.value
	const range = activeFilter.from_date + '-' + activeFilter.to_date
	const {download, prefix} = reportExports[format]
	try {
		const file = await download(activeFilter)
		const url = URL.createObjectURL(file)
		const link = document.createElement('a')
		link.href = url
		link.download = `${prefix}-${range}.xlsx`
		document.body.appendChild(link)
		link.click()
		link.remove()
		URL.revokeObjectURL(url)
		if (weekly) weeklyOpen.value = false
	} catch {
		reportError.value = '工时导出失败，请检查项目权限和日期范围。'
	} finally {
		exporting.value = null
	}
}
</script>

<style scoped lang="scss">
.daily-report {
	max-inline-size: 1320px;
	margin-inline: auto;
	padding: clamp(.5rem, 1.8vw, 1.5rem);
}
.weekly-export {
	display: grid;
	gap: 1rem;
	border-radius: $radius;
	background: var(--white);
	padding: clamp(1rem, 3vw, 1.75rem);

	.title, .field {
		margin: 0;
	}
}
.weekly-export-dates {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr));
	gap: .75rem;
}
.weekly-export-actions {
	display: flex;
	flex-wrap: wrap;
	justify-content: flex-end;
	gap: .5rem;
}
.report-header {
	display: flex;
	justify-content: space-between;
	align-items: center;
	gap: 1.25rem;
	margin-block-end: 1.6rem;
}
.report-exports {
	display: flex;
	flex-wrap: wrap;
	gap: .5rem;
}
.report-eyebrow {
	font-size: .73rem;
	font-weight: 800;
	letter-spacing: .11em;
	color: var(--primary);
	margin-block-end: .6rem;
}
.report-header .title {
	font-size: clamp(1.6rem, 3vw, 2.25rem);
	font-weight: 760;
	line-height: 1.2;
	margin: 0 0 .5rem;
	color: var(--text-strong);
}
.report-muted { color: var(--text-light); font-size: .88rem; line-height: 1.55; }
.report-filters {
	display: grid;
	grid-template-columns: repeat(4, minmax(0, 1fr));
	gap: .9rem;
}
.report-filters .field { min-inline-size: 0; margin-block-end: 0; }
.report-filters .label { color: var(--text-strong); font-size: .85rem; font-weight: 680; }
.report-filter-tools, .report-periods { display: flex; gap: .5rem; flex-wrap: wrap; }
.report-filter-tools { margin-block: .85rem; }
.report-periods :deep([aria-pressed="true"]) { border-color: var(--primary); background: var(--grey-50); }
.report-filter-footer {
	display: flex;
	justify-content: space-between;
	align-items: center;
	gap: 1rem;
	flex-wrap: wrap;
	padding-block-start: 1rem;
	margin-block-start: 1rem;
	border-block-start: 1px solid var(--card-border-color);
}
.report-metrics {
	display: grid;
	grid-template-columns: repeat(3, minmax(0, 1fr));
	gap: 1rem;
	margin-block: 1.3rem;
}
.report-metrics :deep(.card) {
	block-size: 100%;
	margin: 0;
	border-inline-start: 3px solid color-mix(in srgb, var(--primary) 70%, var(--card-border-color));
}
.report-metrics :deep(.card-content) { padding: 1.3rem 1.45rem; }
.metric-label { margin: 0 0 .65rem; font-size: .82rem; font-weight: 620; color: var(--text-light); }
.metric-value {
	display: block;
	font-size: clamp(1.5rem, 2.7vw, 2.2rem);
	font-weight: 770;
	line-height: 1.2;
	letter-spacing: -.025em;
	color: var(--text-strong);
}
.metric-value small { font-size: .77rem; color: var(--text-light); font-weight: 500; }
.report-table-scroll { inline-size: 100%; overflow-x: auto; border: 1px solid var(--card-border-color); border-radius: 10px; }
.report-table { inline-size: 100%; border-collapse: collapse; min-inline-size: 600px; font-size: .88rem; }
.report-table thead { background: var(--grey-50); color: var(--text-strong); }
.report-table th {
	font-size: .78rem;
	font-weight: 750;
	text-align: start;
	padding: .9rem 1rem;
	white-space: nowrap;
}
.report-table td {
	border-block-start: 1px solid var(--card-border-color);
	padding: .9rem 1rem;
	color: var(--text);
	vertical-align: middle;
}
.report-table tbody tr { transition: background .12s ease; }
.report-table tbody tr:hover { background: var(--grey-50); }
.report-table .report-number { text-align: end; white-space: nowrap; font-variant-numeric: tabular-nums; }
.report-table .report-number strong { color: var(--text-strong); }
.report-table .report-comment { min-inline-size: 200px; overflow-wrap: anywhere; }
.report-task-link {
	color: var(--primary);
	text-decoration: none;
	font-weight: 680;
	white-space: nowrap;
	&:hover { text-decoration: underline; }
}
.report-actions { display: flex; justify-content: flex-end; padding-block-start: 1rem; }
.report-pagination { display: flex; align-items: center; justify-content: center; gap: 1rem; margin-block-start: 1rem; }
.report-loading { padding: 1.25rem 0; color: var(--text-light); }
.report-feedback { padding: .9rem 1rem; margin-block: .75rem; color: var(--danger); background: var(--white); border: 1px solid var(--danger); border-radius: 10px; }
.report-empty { padding: 3rem 1rem; text-align: center; color: var(--text-light); }
.report-empty h2 { font-size: 1.1rem; font-weight: 700; margin-block: .65rem; }
.report-empty--in-card { padding: 1.5rem; }
@media (max-width: $desktop) { .report-filters { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: $tablet) {
	.report-header { align-items: flex-start; flex-direction: column; }
	.report-filters { grid-template-columns: 1fr; }
	.report-metrics { grid-template-columns: 1fr; }
}
</style>
