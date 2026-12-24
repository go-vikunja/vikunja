import MentionList from './MentionList.vue'
import { suggestionPopup } from '../suggestionPopup'
import {searchProjectUsers} from '@/client/queries/userSearch'
import { getDisplayName } from '@/helpers/user'
import type { MentionNodeAttrs } from '@tiptap/extension-mention'

interface MentionItem extends MentionNodeAttrs {
	id: string
	label: string
	username: string
}

async function searchUsersForProject(projectId: number, query: string): Promise<MentionItem[]> {
	const users = await searchProjectUsers(projectId, query)

	return users.flatMap(user => user.username ? [{
		id: user.username,
		label: getDisplayName(user),
		username: user.username,
	}] : [])
}

export default function mentionSuggestionSetup(projectId: number) {
	return {
		...suggestionPopup(MentionList),
		char: '@',
		debounce: 300,

		items: async ({ query }: { query: string }): Promise<MentionItem[]> => {
			try {
				// Use server-side search - the backend will handle searching by username and display name
				const users = await searchUsersForProject(projectId, query)

				// Limit results to avoid overwhelming the UI
				const limit = query ? 10 : 5
				return users.slice(0, limit)
			} catch (error) {
				console.error('Failed to fetch users for mentions:', error)
				return []
			}
		},
	}
}
