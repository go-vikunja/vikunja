import {defineConfig, mergeConfig} from 'vitest/config'
import viteConfig from './vite.config'

// Only the unit tests next to the mutated helpers; the full suite is far too slow per mutant.
export default defineConfig(env => mergeConfig(
	typeof viteConfig === 'function' ? viteConfig(env) : viteConfig,
	{
		// Stryker's sandbox symlinks node_modules from outside its root.
		server: {fs: {strict: false}},
		test: {include: ['src/helpers/**/*.{test,spec}.ts']},
	},
))
