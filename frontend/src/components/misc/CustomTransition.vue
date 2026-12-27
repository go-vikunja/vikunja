<template>
	<transition :name="name">
		<!-- eslint-disable-next-line -->
		<slot/>
	</transition>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
	name?: 'fade' | 'width'
}>(), {
	name: 'fade',
})
</script>

<style scoped lang="scss">
.fade-enter-active,
.fade-leave-active {
  transition: opacity $transition-duration;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.width-enter-active,
.width-leave-active {
  transition: width $transition-duration;
}

.width-enter-from,
.width-leave-to {
  inline-size: 0;
}

</style>
