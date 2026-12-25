<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";

const props = withDefaults(
  defineProps<{
    value: number | string | null | undefined;
    from?: number;
    duration?: number;
    delay?: number;
    decimals?: number;
    currency?: boolean;
    startOnVisible?: boolean;
  }>(),
  { from: 0, duration: 1200, delay: 0, decimals: 2, currency: true, startOnVisible: true },
);

const el = ref<HTMLElement | null>(null);
const current = ref(props.from);
let raf = 0;
let timer: number | undefined;
let observer: IntersectionObserver | null = null;
let started = false;

const target = computed(() => Number(props.value ?? 0) || 0);

const formatter = computed(
  () =>
    new Intl.NumberFormat("pt-BR", {
      ...(props.currency ? { style: "currency", currency: "BRL" } : {}),
      minimumFractionDigits: props.decimals,
      maximumFractionDigits: props.decimals,
    }),
);
const display = computed(() => formatter.value.format(current.value));

const easeOutCubic = (t: number) => 1 - Math.pow(1 - t, 3);
const prefersReducedMotion = () =>
  typeof window !== "undefined" &&
  typeof window.matchMedia === "function" &&
  window.matchMedia("(prefers-reduced-motion: reduce)").matches;

function animate(fromValue: number, toValue: number) {
  cancelAnimationFrame(raf);
  if (prefersReducedMotion() || props.duration <= 0) {
    current.value = toValue;
    return;
  }
  const start = performance.now();
  const step = (now: number) => {
    const t = Math.min(1, (now - start) / props.duration);
    current.value = fromValue + (toValue - fromValue) * easeOutCubic(t);
    if (t < 1) raf = requestAnimationFrame(step);
    else current.value = toValue;
  };
  raf = requestAnimationFrame(step);
}

function start() {
  if (started) return;
  started = true;
  timer = window.setTimeout(() => animate(props.from, target.value), props.delay);
}

onMounted(() => {
  if (props.startOnVisible && el.value && "IntersectionObserver" in window) {
    observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) {
          start();
          observer?.disconnect();
        }
      },
      { threshold: 0.2 },
    );
    observer.observe(el.value);
  } else {
    start();
  }
});

watch(target, (novo, antigo) => {
  if (!started) return;
  animate(antigo, novo);
});

onBeforeUnmount(() => {
  cancelAnimationFrame(raf);
  if (timer) clearTimeout(timer);
  observer?.disconnect();
});
</script>

<template>
  <span ref="el" class="number-ticker">{{ display }}</span>
</template>

<style scoped>
.number-ticker {
  font-variant-numeric: tabular-nums;
  display: inline-block;
}
</style>
