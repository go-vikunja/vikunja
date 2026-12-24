import {VueQueryPlugin, type QueryClient} from '@tanstack/vue-query'
import {createApp, effectScope} from 'vue'

export function runMutation<TInput, TData>(
	client: QueryClient,
	useHook: () => {mutateAsync: (input: TInput) => Promise<TData>},
	input: TInput,
): Promise<TData> {
	const app = createApp({})
	app.use(VueQueryPlugin, {queryClient: client})
	const scope = effectScope()
	const mutation = app.runWithContext(() => scope.run(useHook)!)
	return mutation.mutateAsync(input).finally(() => scope.stop())
}
