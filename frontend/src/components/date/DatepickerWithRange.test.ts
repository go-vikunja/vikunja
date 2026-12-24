import {describe, it, expect, beforeEach} from 'vitest'
import {mount} from '@vue/test-utils'
import {setActivePinia, createPinia} from 'pinia'
import {createI18n} from 'vue-i18n'
import DatepickerWithRange from './DatepickerWithRange.vue'
import en from '@/i18n/lang/en.json'

const i18n = createI18n({legacy: false, locale: 'en', messages: {en}})

async function clickPreset(wrapper: ReturnType<typeof mountPicker>, label: string) {
    await wrapper.findAll('button').find(button => button.text() === label)!.trigger('click')
}

function mountPicker() {
    return mount(DatepickerWithRange, {
        props: {modelValue: {dateFrom: '', dateTo: ''}},
        global: {
            plugins: [i18n],
            directives: {tooltip: () => {}},
            stubs: {
                RouterLink: true,
                Modal: true,
                Icon: true,
                Popup: {template: '<div><slot name="content" :is-open="true" /></div>'},
            },
        },
    })
}

describe('DatepickerWithRange predefined ranges', () => {
    beforeEach(() => {
        setActivePinia(createPinia())
    })
    it('selects Last Week range', async () => {
        const wrapper = mountPicker()
        await clickPreset(wrapper, 'Last Week')
        const last = wrapper.emitted('update:modelValue')?.pop()?.[0]
        expect(last).toEqual({dateFrom: 'now/w-1w', dateTo: 'now/w'})
    })

    it('selects Last Month range', async () => {
        const wrapper = mountPicker()
        await clickPreset(wrapper, 'Last Month')
        const last = wrapper.emitted('update:modelValue')?.pop()?.[0]
        expect(last).toEqual({dateFrom: 'now/M-1M', dateTo: 'now/M'})
    })

    it('emits a selected range once', async () => {
        const wrapper = mountPicker()
        ;(wrapper.vm as any).setDateRange(['now/w', 'now/w+1w'])
        await wrapper.vm.$nextTick()
        expect(wrapper.emitted('update:modelValue')).toHaveLength(1)
    })

    it('does not emit a range set by the parent', async () => {
        const wrapper = mountPicker()
        await wrapper.setProps({modelValue: {dateFrom: 'now/w', dateTo: 'now/w+1w'}})
        expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    })

    // A cleared range (the Custom option) comes back as null via v-model.
    it('accepts a null modelValue without crashing', async () => {
        const wrapper = mountPicker()
        await wrapper.setProps({modelValue: {dateFrom: 'now/w', dateTo: 'now/w+1w'}})
        await wrapper.vm.$nextTick()
        expect((wrapper.vm as any).from).toBe('now/w')

        await wrapper.setProps({modelValue: {dateFrom: null, dateTo: null}})
        await wrapper.vm.$nextTick()
        expect((wrapper.vm as any).from).toBe('')
        expect((wrapper.vm as any).to).toBe('')
    })
})
