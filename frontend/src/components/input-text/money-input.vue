<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from "vue";
import { formatRupiah } from "../../utils/format";
import { groupInput, parseNumber } from "../../utils/number-input";

// Pengganti <input type="number"> untuk uang; class dan atribut lain diteruskan.
const props = defineProps<{ min?: number; max?: number }>();
const value = defineModel<number | null>({ default: null });

const format = (amount: number | null) =>
  typeof amount === "number"
    ? amount.toLocaleString("id-ID", { maximumFractionDigits: 2 })
    : "";

const input = ref<HTMLInputElement | null>(null);
const text = ref(format(value.value));

watch(value, (amount) => {
  if (parseNumber(text.value) !== amount) text.value = format(amount);
});

function handleInput() {
  text.value = groupInput(input.value!, 2);
  value.value = parseNumber(text.value);
}

function validate() {
  const amount = value.value;
  let message = "";
  if (typeof amount === "number") {
    if (props.min !== undefined && amount < props.min)
      message = `Paling sedikit ${formatRupiah(props.min)}`;
    if (props.max !== undefined && amount > props.max)
      message = `Paling banyak ${formatRupiah(props.max)}`;
  }
  input.value?.setCustomValidity(message);
}
onMounted(validate);
watch([value, () => props.min, () => props.max], () => nextTick(validate));
</script>

<template>
  <input
    ref="input"
    :value="text"
    type="text"
    inputmode="decimal"
    autocomplete="off"
    @input="handleInput" />
</template>
