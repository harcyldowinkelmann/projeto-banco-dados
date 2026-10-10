<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, reactive, ref } from 'vue'
import { ApiError, createRecord, type DataRecord } from '../api'
import type { Resource } from '../resources'
import LookupField from '../components/LookupField.vue'
const props = defineProps<{ resource: Resource }>()
const emit = defineEmits<{ saved: [message: string] }>()
const values = reactive<Record<string, string>>(Object.fromEntries(props.resource.fields.map(f => [f.key, ''])))
const errors = ref<Record<string, string>>({})
const error = ref('')
const saving = ref(false)
let active = true
onBeforeUnmount(() => { active = false })
const visibleFields = computed(() => props.resource.fields.filter(f => !(['principio_ativo','dosagem'].includes(f.key) && values.tipo === 'Material')))
async function submit() {
  if (saving.value) return
  saving.value = true; error.value = ''; errors.value = {}
  const payload: DataRecord = {}
  for (const f of props.resource.fields) {
    const value = values[f.key] || ''
    payload[f.key] = f.type === 'multiple' ? value.split(/\r?\n/).map(v => v.trim()).filter(Boolean) : f.type === 'number' || (f.type === 'lookup' && f.key !== 'fornecedor_cnpj') ? (value === '' ? null : Number(value)) : value
    if (values.tipo === 'Material' && ['principio_ativo','dosagem'].includes(f.key)) payload[f.key] = null
  }
  try { const result = await createRecord(props.resource.path, payload); if (!active) return; emit('saved', result.message); window.location.hash = `/${props.resource.path}/registro/${encodeURIComponent(String(result.id))}` }
  catch (e) { if (!active) return; error.value = e instanceof Error ? e.message : 'Não foi possível salvar o cadastro.'; if (e instanceof ApiError) errors.value = e.fields; await nextTick(); document.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus() }
  finally { if (active) saving.value = false }
}
</script>
<template>
  <div class="page-heading"><div><p class="eyebrow">Novo cadastro</p><h1>Cadastrar {{ resource.singular }}</h1><p class="subtitle">Preencha os dados abaixo. Os campos com * são obrigatórios.</p></div></div>
  <form class="panel record-form" @submit.prevent="submit"><div v-if="error" class="notice-error" role="alert">{{ error }}</div><fieldset :disabled="saving"><div class="form-grid">
      <div v-for="f in visibleFields" :key="f.key" :class="['form-field', f.type === 'multiple' ? 'full-width' : '']"><label :for="f.key">{{ f.label }} <span v-if="f.required" aria-hidden="true">*</span></label>
        <LookupField v-if="f.type === 'lookup'" v-model="values[f.key]!" :id="f.key" :resource="f.resource!" :label="f.label" :invalid="!!errors[f.key]" />
        <select v-else-if="f.type === 'select'" :id="f.key" v-model="values[f.key]" :required="f.required" :aria-invalid="!!errors[f.key] || undefined"><option value="">Selecione uma opção</option><option v-for="choice in f.choices" :key="choice">{{ choice }}</option></select>
        <textarea v-else-if="f.type === 'multiple'" :id="f.key" v-model="values[f.key]" rows="3" :aria-invalid="!!errors[f.key] || undefined" :aria-describedby="`${f.key}-hint`" />
        <input v-else :id="f.key" v-model="values[f.key]" :type="f.type || 'text'" :required="f.required" :maxlength="f.max" :min="f.type === 'number' ? (f.key === 'quantidade' ? 0 : 1) : undefined" :step="f.type === 'number' ? 1 : undefined" :minlength="f.type === 'password' ? 8 : undefined" :autocomplete="f.type === 'password' ? 'new-password' : undefined" :aria-invalid="!!errors[f.key] || undefined" :aria-describedby="errors[f.key] ? `${f.key}-error` : f.hint ? `${f.key}-hint` : undefined" />
        <p v-if="f.hint" :id="`${f.key}-hint`" class="field-hint">{{ f.hint }}</p><p v-if="errors[f.key]" :id="`${f.key}-error`" class="field-error">{{ errors[f.key] }}</p>
      </div>
    </div></fieldset><div class="form-actions"><a :href="`#/${resource.path}`" class="btn-secondary" :aria-disabled="saving || undefined" @click="saving && $event.preventDefault()">Cancelar</a><button type="submit" class="btn-primary" :disabled="saving">{{ saving ? 'Salvando…' : 'Salvar cadastro' }}</button></div>
  </form>
</template>
