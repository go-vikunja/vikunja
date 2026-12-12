type BucketTitle = {id?: number, title?: string}
type BucketView = {bucket_configuration_mode?: string, default_bucket_id?: number, done_bucket_id?: number}

export function kanbanBucketTitle(bucket: BucketTitle, view: BucketView | null, t: (key: string) => string): string {
	const title = bucket.title ?? ''
	const id = bucket.id
	if (!id || view?.bucket_configuration_mode !== 'manual') return title

	// Seeded manual views create these three buckets consecutively.
	// Match their roles and original titles; don't translate arbitrary column names.
	const start = view.default_bucket_id
	const end = view.done_bucket_id
	if (id === start && title === 'To-Do') return t('project.kanban.seededColumns.todo')
	if (id === end && title === 'Done') return t('project.kanban.seededColumns.done')
	if (start && end && id === start + 1 && id === end - 1 && title === 'Doing') {
		return t('project.kanban.seededColumns.doing')
	}
	return title
}
