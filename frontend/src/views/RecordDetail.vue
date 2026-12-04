<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { deleteRecord, getRecord, type DataRecord } from '../api'
import { display, type Resource } from '../resources'
const props = defineProps<{ resource: Resource; id: string }>()
const emit = defineEmits<{ deleted: [message: string] }>()
const record = ref<DataRecord | null>(null)
const loading = ref(false)
const error = ref('')
const deleting = ref(false)
const items = computed(() => Array.isArray(record.value?.itens) ? record.value.itens as DataRecord[] : [])
const relatedLabels: Record<string,string> = { ubs_codigo:'ubs_nome', suprimento_codigo:'suprimento_nome', fornecedor_cnpj:'fornecedor_nome' }
let generation = 0
async function load() {
  const current = ++generation; loading.value = true; error.value = ''; record.value = null
  try { const data = await getRecord(props.resource.path, props.id); if (current === generation) record.value = data }
  catch (e) { if (current === generation) error.value = e instanceof Error ? e.message : 'Não foi possível consultar o registro.' }
  finally { if (current === generation) loading.value = false }
}
async function remove() {
  if (deleting.value || !record.value || props.resource.readOnly) return
  if (!window.confirm(`Excluir ${props.resource.singular} ${props.id}? Esta ação não pode ser desfeita.`)) return
  const current = generation
  deleting.value = true; error.value = ''
  try {
    const result = await deleteRecord(props.resource.path, props.id)
    if (current !== generation) return
    emit('deleted', result.message)
    window.location.hash = `/${props.resource.path}`
  } catch (e) { if (current === generation) error.value = e instanceof Error ? e.message : 'Não foi possível excluir o cadastro.' }
  finally { if (current === generation) deleting.value = false }
}
watch(() => [props.resource.path, props.id], load, { immediate: true })
onBeforeUnmount(() => { generation++ })
</script>
<template>
  <div class="page-heading"><div><p class="eyebrow">Detalhes do cadastro</p><h1>{{ record?.nome || record?.razao_social || record?.numero_lote || record?.protocolo || resource.singular }}</h1><p class="subtitle">{{ resource.title }} · {{ id }}</p></div><a :href="`#/${resource.path}`" class="btn-secondary">← Voltar à listagem</a></div>
  <div v-if="error" class="notice-error" role="alert">{{ error }} <button class="text-link" @click="load">Tentar novamente</button></div><p v-if="loading" class="panel empty-state" role="status">Carregando detalhes…</p>
  <template v-if="record"><div class="panel detail-panel"><div class="section-heading"><h2>Informações {{ resource.readOnly ? 'da entrega' : 'do registro' }}</h2><div v-if="!resource.readOnly" class="flex flex-wrap gap-3"><a :href="`#/${resource.path}/editar/${encodeURIComponent(id)}`" class="text-link" :aria-disabled="deleting || undefined" @click="deleting && $event.preventDefault()">Editar</a><button type="button" class="text-link" :disabled="deleting" @click="remove">{{ deleting ? 'Excluindo…' : 'Excluir' }}</button></div></div><dl class="detail-grid"><template v-for="f in resource.fields.filter(f => f.type !== 'password')" :key="f.key"><div><dt>{{ f.label }}</dt><dd><a v-if="f.resource" :href="`#/${f.resource}/registro/${encodeURIComponent(String(record[f.key]))}`" class="text-link">{{ display(record[relatedLabels[f.key]!] || record[f.key]) }}</a><span v-else>{{ display(record[f.key], f.key) }}</span></dd></div></template><div v-if="resource.path === 'pacientes'"><dt>Idade atual</dt><dd>{{ record.idade }} anos</dd></div><div v-if="resource.path === 'lotes'"><dt>Situação da validade</dt><dd><span class="badge" :class="Number(record.dias_vencimento) < 0 ? 'badge-danger' : 'badge-success'">{{ display(record.dias_vencimento, 'dias_vencimento') }}</span></dd></div></dl></div>
    <div v-if="resource.readOnly" class="panel mt-6"><div class="section-heading"><h2>Itens entregues</h2></div><div class="table-scroll"><table><thead><tr><th>Suprimento</th><th>Lote</th><th>Formato</th><th>Quantidade entregue</th></tr></thead><tbody><tr v-for="item in items" :key="String(item.lote_numero_lote)"><td>{{ item.suprimento_nome }}</td><td><a :href="`#/lotes/registro/${encodeURIComponent(String(item.lote_numero_lote))}`" class="text-link">{{ item.lote_numero_lote }}</a></td><td>{{ item.formato }}</td><td>{{ item.quantidade_entregue }}</td></tr></tbody></table><p v-if="!items.length" class="empty-state">Nenhum item registrado nesta entrega.</p></div></div>
  </template>
</template>
