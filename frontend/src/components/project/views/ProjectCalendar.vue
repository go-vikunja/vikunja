<script setup lang="ts">
import {computed, ref, watch} from 'vue'
import {useRouter} from 'vue-router'
import {useI18n} from 'vue-i18n'
import {useQuery, useMutation} from '@tanstack/vue-query'
import FullCalendar from '@fullcalendar/vue3'
import dayGridPlugin from '@fullcalendar/daygrid'
import interactionPlugin from '@fullcalendar/interaction'
import calendarLocales from '@fullcalendar/core/locales-all'
import type {CalendarOptions, EventInput, EventDropArg} from '@fullcalendar/core'
import type {EventResizeDoneArg} from '@fullcalendar/interaction'
import {allTasksQuery, type TaskResponse} from '@/client/queries/tasks'
import {updateTaskMutationOptions} from '@/client/queries/taskMutations'
import ProjectWrapper from '@/components/project/ProjectWrapper.vue'
import AddTask from '@/components/tasks/AddTask.vue'

import Modal from '@/components/misc/Modal.vue'
import XButton from '@/components/input/Button.vue'

const props = defineProps<{projectId:number,viewId:number,isLoadingProject?:boolean}>()
const {t, locale} = useI18n({useScope: 'global'})
const router = useRouter()
const calendar = ref<InstanceType<typeof FullCalendar>>()
const tasks = ref<TaskResponse[]>([]), error = ref('')
const createOpen = ref(false), createDay = ref(localDay(new Date()))

const createDueDate = computed(()=>{
	const [year,month,day]=createDay.value.split('-').map(Number)
	return new Date(year,month-1,day,23,59,59).toISOString()
})
function openCreate(day=localDay(new Date())) {createDay.value=day;createOpen.value=true}
async function tasksAdded() {createOpen.value=false;await refreshTasks()}
const mutation = useMutation(updateTaskMutationOptions())
const taskListQuery = useQuery(computed(()=>allTasksQuery({project:props.projectId,view:props.viewId})))
watch(taskListQuery.data,data=>{if(data) tasks.value=data},{immediate:true})
function date(value?:string) {
	if(!value||value.startsWith('0001-')) return null
	const parsed=new Date(value)
	return Number.isFinite(parsed.getTime())?parsed:null
}

function schedule(task:TaskResponse) {
	const start=date(task.start_date), end=date(task.end_date), due=date(task.due_date)
	return {start:start??due,end:start&&end&&end>start?end:null,due}
}
function localDay(d:Date) { return `${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')}` }
function shift(value:Date,days:number) { const moved=new Date(value);moved.setDate(moved.getDate()+days);return moved.toISOString() }
// Calendar-only compact label; keep the persisted title and detail popup unchanged.
function calendarTitle(title:string) { return title.replace(/\s*·\s*\d{1,2}\.\d{1,2}(?:\.\d{4})?\s*·\s*/g,' · ') }
const events=computed<EventInput[]>(()=>tasks.value.flatMap(task=>{
	const {start,end}=schedule(task)
	if(!start) return []
	// Display dates only; keep the original instants on extendedProps.task.
	const allDay=true
	const color=/^[\da-f]{6}$/i.test(task.hex_color)?`#${task.hex_color}`:'#2563eb'
	const exclusiveEnd=end?localDay(new Date(end.getFullYear(),end.getMonth(),end.getDate()+1)):undefined
	const base:EventInput={id:String(task.id),title:task.title,start:localDay(start),end:exclusiveEnd??undefined,allDay,backgroundColor:color,borderColor:color,classNames:task.done?['calendar-done']:[],extendedProps:{task}}
	return [base]
}))
const calendarTitleFormat:CalendarOptions['titleFormat']=arg=>{
	const date=new Date(arg.date.marker)
	const month=new Intl.DateTimeFormat(locale.value,{month:'long'}).format(date)
	return `${month} ${date.getFullYear()}`
}
async function refreshTasks() {
	error.value=''
	try {
		await taskListQuery.refetch()
	} catch { error.value=t('project.calendar.loadError') }
}
async function moveEvent(info:EventDropArg|EventResizeDoneArg) {
	const task=info.event.extendedProps.task as TaskResponse
	const start=date(task.start_date), end=date(task.end_date), due=date(task.due_date)
	const resize='startDelta' in info
	const startDays=resize?info.startDelta.days:info.delta.days
	const endDays=resize?info.endDelta.days:info.delta.days
	if(!start&&!due) {info.revert();return}
	const changes:{id:number,start_date?:string,end_date?:string,due_date?:string}={id:task.id}
	if(start) changes.start_date=shift(start,startDays)
	else if(!resize) changes.due_date=shift(due!,startDays)
	if(resize&&!end) {
		// Resizing a deadline-only task creates an explicit planned interval.
		changes.start_date=shift(due!,startDays)
		changes.end_date=shift(due!,endDays)
	}
	if(end) changes.end_date=shift(end,endDays)
	if(due&&start&&startDays) changes.due_date=shift(due,startDays)
	try {
		await mutation.mutateAsync(changes)
	}
	catch {info.revert();error.value=t('project.calendar.saveError')}
}
const options=computed<CalendarOptions>(()=>({
	plugins:[dayGridPlugin,interactionPlugin],locales:calendarLocales,locale:locale.value,initialView:'dayGridMonth',firstDay:1,
	headerToolbar:{left:'prev,next title',center:'',right:'dayGridMonth,dayGridWeek,dayGridDay'},

	height:'auto',titleFormat:calendarTitleFormat,dayMaxEvents:3,views:{dayGridWeek:{dayMaxEvents:false},dayGridDay:{dayMaxEvents:false}},fixedWeekCount:false,editable:true,eventResizableFromStart:true,
	allDayMaintainDuration:true,displayEventTime:false,eventDisplay:'block',
	events:events.value,eventDrop:moveEvent,eventResize:moveEvent,eventClick:info=>{openTask(info.event.extendedProps.task)},

	eventDidMount:info=>{info.el.title=info.event.title;info.el.setAttribute('aria-label',info.event.title);info.el.tabIndex=0;info.el.setAttribute('data-task-id',String(info.event.extendedProps.task.id));info.el.addEventListener('keydown',event=>{if(event.key==='Enter'||event.key===' '){event.preventDefault();openTask(info.event.extendedProps.task)}})},
	selectable:true,selectMinDistance:8,dateClick:info=>openCreate(localDay(info.date)),
	select:info=>{openCreate(localDay(info.start));calendar.value?.getApi().unselect()},
}))
function openTask(task:TaskResponse) {
	router.push({name:'task.detail',params:{id:task.id},state:{backdropView:router.currentRoute.value.fullPath}})
}

</script>

<template>
	<ProjectWrapper
		:project-id="projectId"
		:view-id="viewId"
		:is-loading-project="isLoadingProject??false"
		class="calendar-project-wrapper"
	>
		<section
			class="project-calendar"
			:aria-label="t('project.calendar.title')"
		>
			<Modal
				:enabled="createOpen"
				@close="createOpen=false"
			>
				<section
					class="calendar-create"
					:aria-label="t('project.calendar.create')"
				>
					<h2>{{ t('project.calendar.create') }}</h2>
					<input
						v-model="createDay"
						class="input"
						type="date"
						:aria-label="t('project.calendar.date')"
						required
					>
					<AddTask
						v-if="createDay"
						:project-id="projectId"
						:default-due-date="createDueDate"
						@tasksAdded="tasksAdded"
					/>

					<XButton
						variant="secondary"
						@click="createOpen=false"
					>
						{{ t('project.calendar.cancel') }}
					</XButton>
				</section>
			</Modal>
			<div
				v-if="error"
				class="calendar-error"
				role="alert"
			>
				{{ error }} <button @click="refreshTasks">
					{{ t('project.calendar.retry') }}
				</button>
			</div>
			<FullCalendar
				ref="calendar"
				:options="options"
			>
				<template #eventContent="arg">
					<div class="calendar-event-content">
						<span class="calendar-event-title">{{ calendarTitle(arg.event.title) }}</span>
					</div>
				</template>
			</FullCalendar>
			<div class="calendar-add-task">
				<XButton
					:shadow="false"
					icon="plus"
					@click="openCreate()"
				>
					{{ t('task.new') }}
				</XButton>
			</div>
		</section>
	</ProjectWrapper>
</template>

<style scoped>
.calendar-create{
color:var(--text);
background:var(--white);
border-radius:12px;
padding:24px;
min-inline-size:min(620px,80vw);
display:grid;
gap:18px
}

.calendar-project-wrapper{
inline-size:100%;
max-inline-size:none
}

.project-calendar{
background:var(--white);
border:1px solid var(--border);
border-radius:16px;
padding:20px;
min-inline-size:0;

--fc-border-color:var(--border);
--fc-page-bg-color:var(--white);
--fc-neutral-bg-color:var(--grey-100);
--fc-today-bg-color:#4285f40b;
--fc-button-bg-color:var(--white);
--fc-button-text-color:var(--text);
--fc-button-border-color:var(--border);
--fc-button-hover-bg-color:var(--grey-100);
--fc-button-hover-border-color:var(--grey-300);
--fc-button-active-bg-color:#2563eb;
--fc-button-active-border-color:#2563eb
}

.project-calendar :deep(.fc-toolbar-title){
font-size:24px;
font-weight:500;
text-transform:capitalize
}

.project-calendar :deep(.fc-toolbar-chunk){
display:flex;
align-items:center
}

.project-calendar :deep(.fc-button){
font-size:13px;
padding:8px 12px;
box-shadow:none;
text-transform:capitalize
}

.project-calendar :deep(.fc-button-active){
color:white!important
}

.project-calendar :deep(.fc-scrollgrid){
border-radius:10px;
overflow:hidden
}

.project-calendar :deep(.fc-col-header-cell){
padding-block:10px;
font-size:12px;
font-weight:500;
color:var(--text-light)
}

.project-calendar :deep(.fc-dayGridMonth-view .fc-daygrid-day-frame){
min-block-size:115px
}

.project-calendar :deep(.fc-view-harness){
overflow-x:auto;
overscroll-behavior-inline:contain
}

.project-calendar :deep(.fc-dayGridWeek-view){
min-inline-size:840px
}

.project-calendar :deep(.fc-dayGridWeek-view .fc-daygrid-day-frame),.project-calendar :deep(.fc-dayGridDay-view .fc-daygrid-day-frame){
min-block-size:240px
}

.project-calendar :deep(.fc-dayGridWeek-view .calendar-event-title),.project-calendar :deep(.fc-dayGridDay-view .calendar-event-title){
white-space:normal;
display:-webkit-box;
-webkit-line-clamp:3;
-webkit-box-orient:vertical;
overflow:hidden
}

.project-calendar :deep(.fc-daygrid-day-number){
font-size:12px;
padding:7px 9px
}

.project-calendar :deep(.fc-day-today .fc-daygrid-day-number){
background:#2563eb;
color:white;
border-radius:50%;
margin:3px;
inline-size:28px;
block-size:28px;
box-sizing:border-box;
padding:0;
display:flex;
align-items:center;
justify-content:center;
flex-shrink:0
}

.project-calendar :deep(.fc-event){
border-radius:4px;
cursor:pointer
}

.project-calendar :deep(.fc-daygrid-event){
padding:2px 4px;
margin:2px 3px
}


.project-calendar :deep(.fc-daygrid-more-link){
font-size:12px;
color:#2563eb;
padding-inline:6px
}

.project-calendar :deep(.fc-popover){
background:var(--white);
color:var(--text);
border-radius:10px;
box-shadow:var(--shadow-md);
max-inline-size:430px
}

.project-calendar :deep(.fc-popover .calendar-event-title){
white-space:normal
}

.calendar-event-content{
min-inline-size:0;
overflow:hidden;
font-size:12px;
line-height:1.4
}


.calendar-event-title{
display:block;
white-space:nowrap;
overflow:hidden;
text-overflow:ellipsis;
word-break:normal;
overflow-wrap:normal
}

.project-calendar :deep(.calendar-done){
opacity:.5;
text-decoration:line-through
}

.calendar-add-task{
padding:16px 11px 0
}

.calendar-add-task :deep(.button){
font-size:.68rem
}

.calendar-error{
padding:12px;
background:#fee2e2;
color:#991b1b;
margin-block-end:12px
}

@media(width <=800px){
.project-calendar{
padding:10px
}
.project-calendar :deep(.fc-toolbar){
flex-wrap:wrap;
gap:12px
}
.project-calendar :deep(.fc-toolbar-title){
font-size:18px
}
.project-calendar :deep(.fc-toolbar-chunk:nth-child(2)){
order:-1;
inline-size:100%
}

}

</style>
