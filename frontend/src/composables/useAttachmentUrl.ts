import {computed, toValue, type MaybeRefOrGetter} from 'vue'
import {useQuery} from '@tanstack/vue-query'
import {useObjectUrl} from '@vueuse/core'

import {queryClient} from '@/client/queryClient'
import type {TaskAttachment} from '@/client/generated'
import {attachmentBlobQuery, type PreviewSize} from '@/client/queries/attachments'
import {inertBlob} from '@/helpers/attachments'

export function useAttachmentUrl(attachment: MaybeRefOrGetter<TaskAttachment | null | undefined>, size?: PreviewSize) {
	const {data, error} = useQuery(computed(() => {
		const {id = 0, task_id = 0} = toValue(attachment) ?? {}
		return {
			...attachmentBlobQuery({id, task_id}, size),
			enabled: id > 0 && task_id > 0,
		}
	}), queryClient)

	return {
		url: useObjectUrl(computed(() => data.value && inertBlob(data.value))),
		error,
	}
}
