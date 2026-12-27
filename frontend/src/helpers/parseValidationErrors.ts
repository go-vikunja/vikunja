import type {VikunjaErrorModel} from '@/client/generated'

export type ValidationError = Pick<VikunjaErrorModel, 'code' | 'errors'>

export function parseValidationErrors(error: ValidationError | null | undefined): Record<string, string> {
	if (!error) {
		return {}
	}

	const fieldErrors: Record<string, string> = {}
	for (const field of error.errors ?? []) {
		if (field.location?.startsWith('body.') && field.message) {
			fieldErrors[field.location.slice(5)] = field.message
		}
	}

	return fieldErrors
}
