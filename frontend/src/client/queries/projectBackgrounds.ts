import {infiniteQueryOptions, keepPreviousData, queryOptions, useMutation} from '@tanstack/vue-query'

import {
	backgroundsUnsplashSearch,
	backgroundsUnsplashThumb,
	projectsBackgroundDelete,
	projectsBackgroundGet,
	projectsBackgroundUnsplashSet,
	projectsBackgroundUpload,
} from '@/client/generated'
import type {Image, Project} from '@/client/generated'
import {expectBlob} from '@/client/queries/blobResponse'
import {contextMutationOptions} from '@/client/queries/contextMutation'
import {mapProjectEverywhere, projectKeys} from '@/client/queries/projects'
import {i18n} from '@/i18n'

export const projectBackgroundKeys = {
	all: ['project-backgrounds'] as const,
	project: (projectId: number) => ['project-backgrounds', 'project', projectId] as const,
	search: (query: string) => ['project-backgrounds', 'unsplash', 'search', query] as const,
	thumbnail: (imageId: string) => ['project-backgrounds', 'unsplash', 'thumbnail', imageId] as const,
}

export function unsplashAuthor(info: unknown): {author: string, author_name: string} | null {
	if (
		typeof info !== 'object' ||
		info === null ||
		!('author' in info) ||
		typeof info.author !== 'string' ||
		!('author_name' in info) ||
		typeof info.author_name !== 'string'
	) {
		return null
	}

	return {author: info.author, author_name: info.author_name}
}

export function projectBackgroundQuery(projectId: number) {
	return queryOptions({
		queryKey: projectBackgroundKeys.project(projectId),
		queryFn: async () => {
			const {data} = await projectsBackgroundGet({path: {project: projectId}})
			return expectBlob(data, 'Background')
		},
	})
}

export function unsplashBackgroundSearchQuery(query: string) {
	return infiniteQueryOptions({
		queryKey: projectBackgroundKeys.search(query),
		queryFn: async ({pageParam}): Promise<Image[]> => {
			const {data} = await backgroundsUnsplashSearch({
				query: {q: query, page: pageParam},
			})
			return data.items ?? []
		},
		initialPageParam: 1,
		getNextPageParam: (lastPage, _pages, lastPageParam) =>
			lastPage.length > 0 ? lastPageParam + 1 : undefined,
		placeholderData: keepPreviousData,
	})
}

export function unsplashBackgroundThumbnailQuery(imageId: string) {
	return queryOptions({
		queryKey: projectBackgroundKeys.thumbnail(imageId),
		queryFn: async () => {
			const {data} = await backgroundsUnsplashThumb({path: {image: imageId}})
			return expectBlob(data, 'Background')
		},
	})
}

type BackgroundFields = Required<Pick<Project, 'background_information' | 'background_blur_hash'>>

function backgroundFromResponse(project: Project): BackgroundFields {
	return {
		background_information: project.background_information ?? null,
		background_blur_hash: project.background_blur_hash ?? '',
	}
}

function backgroundMutationOptions<TInput extends {projectId: number}>(
	mutationFn: (input: TInput) => Promise<Project>,
	successMessage: () => string,
) {
	return contextMutationOptions({
		mutationFn: async (input: TInput) => backgroundFromResponse(await mutationFn(input)),
		onSuccess: (background, {projectId}, client) =>
			mapProjectEverywhere(client, projectId, project => ({...project, ...background})),
		onSettled: ({projectId}, client) => Promise.all([
			client.invalidateQueries({queryKey: projectKeys.list()}),
			client.invalidateQueries({queryKey: projectKeys.detail(projectId)}),
			client.invalidateQueries({queryKey: projectBackgroundKeys.project(projectId), exact: true}),
		]),
		successMessage,
	})
}

export function setUnsplashProjectBackgroundMutationOptions() {
	return backgroundMutationOptions(
		async ({projectId, imageId}: {projectId: number; imageId: string}) => (await projectsBackgroundUnsplashSet({
			path: {project: projectId},
			body: {id: imageId},
		})).data,
		() => i18n.global.t('project.background.success'),
	)
}

export function uploadProjectBackgroundMutationOptions() {
	return backgroundMutationOptions(
		async ({projectId, file}: {projectId: number; file: Blob | File}) => (await projectsBackgroundUpload({
			path: {project: projectId},
			body: {background: file},
		})).data,
		() => i18n.global.t('project.background.success'),
	)
}

export function deleteProjectBackgroundMutationOptions() {
	return backgroundMutationOptions(
		async ({projectId}: {projectId: number}) => (await projectsBackgroundDelete({path: {project: projectId}})).data,
		() => i18n.global.t('project.background.removeSuccess'),
	)
}

export function useSetUnsplashProjectBackgroundMutation() {
	return useMutation(setUnsplashProjectBackgroundMutationOptions())
}

export function useUploadProjectBackgroundMutation() {
	return useMutation(uploadProjectBackgroundMutationOptions())
}

export function useDeleteProjectBackgroundMutation() {
	return useMutation(deleteProjectBackgroundMutationOptions())
}
