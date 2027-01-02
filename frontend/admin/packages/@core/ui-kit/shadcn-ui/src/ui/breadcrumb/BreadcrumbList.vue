<script lang="ts" setup>
import { cn } from '@vben-core/shared/utils';

const props = defineProps<{
  class?: any;
}>();
</script>

<template>
  <ol
    :class="
      cn(
        'text-muted-foreground flex flex-nowrap items-center gap-1.5 overflow-hidden whitespace-nowrap text-sm sm:gap-2',
        props.class,
      )
    "
  >
    <slot></slot>
  </ol>
</template>
