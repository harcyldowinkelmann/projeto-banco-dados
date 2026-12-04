<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { getOptions, type Option } from '../api'
const props = defineProps<{ resource: string; modelValue: string; id: string; label: string; invalid?: boolean; filters?: Record<string, string>; emptyMessage?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const options = ref<Option[]>([])
const query = ref('')
const loading = ref(false)
const more = ref(false)
const error = ref('')
let generation = 0
let timer: ReturnType<typeof setTimeout> | undefined
async function load() {
  const current = ++generation
  loading.value = true; error.value = ''
  try { const result = await getOptions(props.resource, query.value, props.filters); if (current !== generation) return; options.value = result.data; more.value = result.more }
  catch (e) { if (current === generation) error.value = e instanceof Error ? e.message : 'Não foi possível carregar as opções.' }
  finally { if (current === generation) loading.value = false }
}
watch(query, () => { generation++; clearTimeout(timer); timer = setTimeout(load, 300) })
watch(() => [props.resource, JSON.stringify(props.filters)], () => { clearTimeout(timer); options.value = []; query.value = ''; void load() }, { immediate: true })
onBeforeUnmount(() => { generation++; clearTimeout(timer) })
</script>
<template>
  <div class="lookup">
    <input v-model="query" type="search" :aria-label="`Pesquisar ${label.toLowerCase()}`" placeholder="Filtrar por nome ou identificador" maxlength="150" @input="emit('update:modelValue', '')" />
    <select :id="id" :value="modelValue" required :aria-invalid="invalid || undefined" @change="emit('update:modelValue', ($event.target as HTMLSelectElement).value)"><option value="">{{ loading ? 'Carregando opções…' : 'Selecione um registro' }}</option><option v-if="modelValue && !options.some(option => String(option.value) === modelValue)" :value="modelValue">{{ modelValue }}</option><option v-for="option in options" :key="String(option.value)" :value="String(option.value)">{{ option.label }}</option></select>
    <p v-if="more" class="field-hint">Há mais registros. Refine a pesquisa para encontrar o desejado.</p>
    <p v-if="!loading && !error && !options.length" class="field-hint">{{ emptyMessage || 'Nenhum registro encontrado. Cadastre-o no módulo correspondente.' }}</p>
    <div v-if="error" class="field-error">{{ error }} <button type="button" class="text-link" @click="load">Tentar novamente</button></div>
  </div>
</template>
