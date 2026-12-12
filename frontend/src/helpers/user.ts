import type {User, UserSearchResult} from '@/client/generated'

export type UserWithId = User & {id: number}

export function getDisplayName(user: Pick<User, 'name' | 'username'> | null | undefined) {
	return user?.name || user?.username || ''
}


export function getDirectoryDisplayName(user: Pick<UserSearchResult, 'name' | 'username' | 'employee_number'>) {
	const name = getDisplayName(user)
	return user.employee_number ? `${name} (${user.employee_number})` : name
}
