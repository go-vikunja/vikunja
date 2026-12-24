import {queryOptions, useMutation} from '@tanstack/vue-query'

import {
	labelsCreate,
	labelsDelete,
	labelsList,
	labelsUpdate,
} from '@/client/generated'
import type {Label, LabelWritable} from '@/client/generated'
import {queryClient} from '@/client/queryClient'
import {contextMutationOptions} from './contextMutation'
import {fetchAllPages} from './fetchAllPages'
import {colorFromHex} from '@/helpers/color/colorFromHex'
import {i18n} from '@/i18n'

export const labelKeys = {
	all: ['labels'] as const,
}

export type LabelDraft = Required<Pick<LabelWritable, 'title' | 'description' | 'hex_color'>>
export type CreateLabelInput = Required<Pick<LabelWritable, 'title'>> &
	Pick<LabelWritable, 'description' | 'hex_color'>
export type UpdateLabelInput = Required<Pick<Label, 'id' | 'title'>> &
	Pick<Label, 'description' | 'hex_color'>

export function createLabelDraft(label: Partial<LabelWritable> = {}): LabelDraft {
	return {
		title: '',
		description: '',
		hex_color: '',
		...label,
	}
}

function fetchAllLabels(): Promise<Label[]> {
	return fetchAllPages(async page => (await labelsList({query: {page}})).data)
}

export function sortLabelsAlphabetically(labels: Label[], locale = i18n.global.locale.value): Label[] {
	return [...labels].sort((a, b) => (a.title ?? '').localeCompare(
		b.title ?? '',
		locale,
		{ignorePunctuation: true},
	))
}

export function labelsQuery() {
	return queryOptions({
		queryKey: labelKeys.all,
		queryFn: fetchAllLabels,
		select: sortLabelsAlphabetically,
		staleTime: 5 * 60 * 1000,
	})
}

export function ensureLabels(): Promise<Label[]> {
	return queryClient.ensureQueryData(labelsQuery())
}

export function refreshLabels(): Promise<Label[]> {
	return queryClient.fetchQuery({...labelsQuery(), staleTime: 0})
}

export function getLabelById(labels: Label[], id: number): Label | undefined {
	return labels.find(label => label.id === id)
}

export function getLabelsByIds(labels: Label[], ids: number[]): Label[] {
	return ids.map(id => getLabelById(labels, id)).filter((label): label is Label => Boolean(label))
}

export function getLabelByExactTitle(labels: Label[], title: string): Label | undefined {
	return labels.find(label => (label.title ?? '').toLowerCase() === title.toLowerCase())
}

export function getLabelsByExactTitles(labels: Label[], titles: string[]): Label[] {
	return labels.filter(label => titles.some(title => title.toLowerCase() === (label.title ?? '').toLowerCase()))
}

export function filterLabelsByQuery(labels: Label[], labelsToHide: Label[], query: string): Label[] {
	if (query === '') {
		return []
	}

	const hiddenIds = new Set(labelsToHide.map(label => label.id))
	const normalizedQuery = query.toLowerCase()
	return labels
		.filter(label => !hiddenIds.has(label.id))
		.filter(label => (label.title ?? '').toLowerCase().includes(normalizedQuery) ||
			(label.description ?? '').toLowerCase().includes(normalizedQuery))
}

function labelBody(label: CreateLabelInput): LabelWritable {
	return {
		title: label.title,
		description: label.description,
		hex_color: colorFromHex(label.hex_color ?? ''),
	}
}

// Label callers let failures reach the global Vue error handler, which toasts them.
const toastError = () => false

export function createLabelMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (label: CreateLabelInput) => {
			const {data} = await labelsCreate({body: labelBody(label)})
			return data
		},
		onSuccess: (created, _label, client) => {
			client.setQueryData<Label[]>(labelKeys.all, current => current ? [...current, created] : current)
		},
		onSettled: (_label, client) => client.invalidateQueries({queryKey: labelKeys.all}),
		toastError,
	})
}

export function updateLabelMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({id, ...label}: UpdateLabelInput) => {
			const {data} = await labelsUpdate({path: {id}, body: labelBody(label)})
			return data
		},
		optimistic: {
			queryKeys: () => [labelKeys.all],
			update: ({id, ...label}, client) => {
				client.setQueryData<Label[]>(labelKeys.all, current =>
					current?.map(existing => existing.id === id ? {...existing, ...labelBody(label)} : existing),
				)
			},
		},
		onSuccess: (updated, _label, client) => {
			client.setQueryData<Label[]>(labelKeys.all, current =>
				current?.map(existing => existing.id === updated.id ? updated : existing),
			)
		},
		onSettled: (_label, client) => client.invalidateQueries({queryKey: labelKeys.all}),
		successMessage: () => i18n.global.t('label.edit.success'),
		toastError,
	})
}

export function deleteLabelMutationOptions() {
	return contextMutationOptions({
		mutationFn: async (label: Label) => {
			if (typeof label.id === 'undefined') {
				throw new Error('Cannot delete a label without an id')
			}
			await labelsDelete({path: {id: label.id}})
		},
		optimistic: {
			queryKeys: () => [labelKeys.all],
			update: (label, client) => {
				client.setQueryData<Label[]>(labelKeys.all, current =>
					current?.filter(existing => existing.id !== label.id),
				)
			},
		},
		onSettled: (_label, client) => client.invalidateQueries({queryKey: labelKeys.all}),
		successMessage: () => i18n.global.t('label.deleteSuccess'),
		toastError,
	})
}

export function useCreateLabelMutation() {
	return useMutation(createLabelMutationOptions())
}

export function useUpdateLabelMutation() {
	return useMutation(updateLabelMutationOptions())
}

export function useDeleteLabelMutation() {
	return useMutation(deleteLabelMutationOptions())
}
