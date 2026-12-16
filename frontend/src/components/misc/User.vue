<template>
	<div
		class="user"
		:class="{'is-inline': isInline}"
		:style="{'--avatar-size': `${avatarSize}px`}"
	>
		<span class="avatar-wrapper">
			<UserAvatar
				v-tooltip="displayName"
				:user="user"
				:size="avatarSize"
				:alt="showUsername ? '' : t('misc.avatarOfUser', {user: displayName})"
				class="avatar"
			/>
			<span
				v-if="isBot"
				v-tooltip="botBadgeLabel"
				class="bot-badge"
				:aria-label="botBadgeLabel"
			>B</span>
			<span
				v-if="user.is_guest"
				v-cy="'guest-badge'"
				v-tooltip="t('misc.guest')"
				class="guest-dot"
				role="img"
				:aria-label="t('misc.guest')"
			/>
		</span>
		<span
			v-if="showUsername"
			class="username"
		>
			{{ displayName }}
		</span>
	</div>
</template>

<script lang="ts" setup>
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'

import UserAvatar from '@/components/misc/UserAvatar.vue'
import {getDisplayName} from '@/helpers/user'
import type {User as IUser} from '@/client/generated'

const props = withDefaults(defineProps<{
	user: Pick<IUser, 'name' | 'username' | 'bot_owner_id' | 'bot_owner' | 'is_guest'> & {botOwnerId?: number},
	showUsername?: boolean,
	avatarSize?: number,
	isInline?: boolean,
}>(), {
	showUsername: true,
	avatarSize: 50,
	isInline: false,
})

const {t} = useI18n({useScope: 'global'})

const displayName = computed(() => getDisplayName(props.user))
const isBot = computed(() => (props.user.bot_owner_id ?? props.user.botOwnerId ?? 0) > 0)
const botBadgeLabel = computed(() => props.user.bot_owner
	? t('user.settings.bots.badgeOwner', {user: getDisplayName(props.user.bot_owner)})
	: t('user.settings.bots.badge'))
</script>

<style lang="scss" scoped>
.user {
	display: flex;
	align-items: center;

	&.is-inline {
		display: inline-flex;
	}
}

.avatar-wrapper {
	position: relative;
	display: inline-flex;
	flex-shrink: 0;
	margin-inline-end: .5rem;
}

.avatar {
	inline-size: var(--avatar-size);
	block-size: var(--avatar-size);
	border-radius: 100%;
	vertical-align: middle;
}

.bot-badge {
	position: absolute;
	inset-block-end: 0;
	inset-inline-start: 0;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	inline-size: 40%;
	block-size: 40%;
	min-inline-size: 14px;
	min-block-size: 14px;
	max-inline-size: 22px;
	max-block-size: 22px;
	font-size: .65rem;
	font-weight: 700;
	line-height: 1;
	color: var(--white);
	background: var(--primary);
	border: 2px solid var(--white);
	border-radius: 100%;
	text-transform: uppercase;
	pointer-events: auto;
}

.guest-dot {
	position: absolute;
	inset-block-end: 0;
	inset-inline-start: 0;
	inline-size: 30%;
	block-size: 30%;
	min-inline-size: 10px;
	min-block-size: 10px;
	max-inline-size: 16px;
	max-block-size: 16px;
	background: var(--warning);
	border: 2px solid var(--white);
	border-radius: 100%;
}
</style>
