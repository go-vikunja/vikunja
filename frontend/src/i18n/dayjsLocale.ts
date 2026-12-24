import type {SupportedLocale} from '@/i18n'

const DAYJS_LOCALES = {
	'de-DE': () => import('dayjs/locale/de'),
	'de-swiss': () => import('dayjs/locale/de-ch'),
	'ru-RU': () => import('dayjs/locale/ru'),
	'fr-FR': () => import('dayjs/locale/fr'),
	'vi-VN': () => import('dayjs/locale/vi'),
	'it-IT': () => import('dayjs/locale/it'),
	'cs-CZ': () => import('dayjs/locale/cs'),
	'pl-PL': () => import('dayjs/locale/pl'),
	'nl-NL': () => import('dayjs/locale/nl'),
	'pt-PT': () => import('dayjs/locale/pt'),
	'zh-CN': () => import('dayjs/locale/zh-cn'),
	'zh-TW': () => import('dayjs/locale/zh-tw'),
	'no-NO': () => import('dayjs/locale/nb'),
	'es-ES': () => import('dayjs/locale/es'),
	'da-DK': () => import('dayjs/locale/da'),
	'ja-JP': () => import('dayjs/locale/ja'),
	'hu-HU': () => import('dayjs/locale/hu'),
	'ar-SA': () => import('dayjs/locale/ar-sa'),
	'fa-IR': () => import('dayjs/locale/fa'),
	'sl-SI': () => import('dayjs/locale/sl'),
	'pt-BR': () => import('dayjs/locale/pt-br'),
	'hr-HR': () => import('dayjs/locale/hr'),
	'uk-UA': () => import('dayjs/locale/uk'),
	'lt-LT': () => import('dayjs/locale/lt'),
	'bg-BG': () => import('dayjs/locale/bg'),
	'ko-KR': () => import('dayjs/locale/ko'),
	'tr-TR': () => import('dayjs/locale/tr'),
	'fi-FI': () => import('dayjs/locale/fi'),
	'he-IL': () => import('dayjs/locale/he'),
	'sv-SE': () => import('dayjs/locale/sv'),
	'el-GR': () => import('dayjs/locale/el'),
} satisfies Record<Exclude<SupportedLocale, 'en'>, () => Promise<unknown>>

const loadedLocaleNames: Partial<Record<SupportedLocale, string>> = {}

export async function loadDayJsLocale(language: SupportedLocale) {
	if (language === 'en') {
		return
	}

	const {default: locale} = await DAYJS_LOCALES[language]()
	loadedLocaleNames[language] = locale.name
}

export function getDayJsLocaleName(language: SupportedLocale): string {
	return loadedLocaleNames[language] ?? 'en'
}
