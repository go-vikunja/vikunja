import {defineConfig, mergeConfig, type PluginOption} from 'vitest/config'
import viteConfig from './vite.config'

// The i18n plugin serves the language files as virtual modules that the
// runner cannot reload after a mutant invalidates them; plain JSON works.
function withoutI18nPlugin(plugins: PluginOption[] = []): PluginOption[] {
	return plugins.flat(Infinity as 1).filter(p => {
		const name = p && typeof p === 'object' && 'name' in p ? String(p.name) : ''
		return !name.includes('vue-i18n')
	})
}

// Only the tests next to the mutated modules; the full suite is far too slow per mutant.
export default defineConfig(env => {
	const base = typeof viteConfig === 'function' ? viteConfig(env) : viteConfig
	return mergeConfig(
		{...base, plugins: withoutI18nPlugin(base.plugins as PluginOption[])},
		{
			// Stryker's sandbox symlinks node_modules from outside its root.
			server: {fs: {strict: false}},
			test: {
				include: [
					'src/modules/quickAddMagic/**/*.test.ts',
					'src/helpers/filters.test.ts',
					'src/helpers/task.test.ts',
					'src/helpers/time/**/*.test.ts',
				],
			},
		},
	)
})
