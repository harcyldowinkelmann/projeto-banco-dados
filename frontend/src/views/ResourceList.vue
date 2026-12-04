<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { listRecords, type Page } from '../api'
import { display, type Resource } from '../resources'
import PortalIcon from '../components/PortalIcon.vue'
const props = defineProps<{ resource: Resource }>()
const result = ref<Page | null>(null)
const query = ref('')
const page = ref(1)
const loading = ref(false)
const error = ref('')
let generation = 0
async function load() {
  const current = ++generation; loading.value = true; error.value = ''
  try { const data = await listRecords(props.resource.path, query.value, page.value); if (current === generation) result.value = data }
  catch (e) { if (current === generation) { result.value = null; error.value = e instanceof Error ? e.message : 'Não foi possível carregar os registros.' } }
  finally { if (current === generation) loading.value = false }
}
function search() { page.value = 1; void load() }
function changePage(next: number) { page.value = next; void load() }
watch(() => props.resource.path, () => { query.value = ''; page.value = 1; result.value = null; void load() }, { immediate: true })
onBeforeUnmount(() => { generation++ })
</script>
<template>
  <div class="page-heading"><div><p class="eyebrow">{{ resource.readOnly ? 'Histórico' : 'Cadastros da rede' }}</p><h1>{{ resource.title }}</h1><p class="subtitle">{{ resource.description }}</p></div><a v-if="!resource.readOnly || resource.canCreate" :href="`#/${resource.path}/novo`" class="btn-primary">+ {{ resource.canCreate ? 'Registrar' : 'Cadastrar' }} {{ resource.singular }}</a></div>
  <form class="search-bar" role="search" @submit.prevent="search"><label class="sr-only" for="records-query">Pesquisar {{ resource.title.toLowerCase() }}</label><PortalIcon name="search" class="size-5 text-slate-500" /><input id="records-query" v-model="query" type="search" maxlength="150" placeholder="Pesquise por nome ou identificador" /><button class="btn-primary" :disabled="loading">Pesquisar</button></form>
  <div v-if="error" class="notice-error" role="alert">{{ error }} <button class="text-link" @click="load">Tentar novamente</button></div>
  <div class="panel" :aria-busy="loading"><div class="section-heading"><h2>Registros {{ resource.readOnly ? 'de entrega' : 'cadastrados' }}</h2><span>{{ result?.total ?? '—' }} registro(s)</span></div><p v-if="loading" role="status" class="empty-state">Carregando registros…</p>
    <template v-else-if="result"><p v-if="!result.data.length" class="empty-state">{{ query ? 'Nenhum registro corresponde à pesquisa.' : 'Ainda não há registros cadastrados.' }}</p>
      <div v-else class="table-scroll"><table><thead><tr><th v-for="column in resource.columns" :key="column.key" scope="col">{{ column.label }}</th><th scope="col"><span class="sr-only">Detalhes</span></th></tr></thead><tbody><tr v-for="record in result.data" :key="String(record[resource.key])"><td v-for="column in resource.columns" :key="column.key"><span :class="column.key === 'dias_vencimento' ? ['badge', Number(record[column.key]) < 0 ? 'badge-danger' : Number(record[column.key]) <= 30 ? 'badge-warning' : 'badge-success'] : ''">{{ display(record[column.key], column.key) }}</span></td><td><a :href="`#/${resource.path}/registro/${encodeURIComponent(String(record[resource.key]))}`" class="text-link" :aria-label="`Ver detalhes de ${record.nome || record.razao_social || record[resource.key]}`">Ver detalhes →</a></td></tr></tbody></table></div>
      <nav v-if="result.total > result.limit" class="pagination" aria-label="Paginação"><button class="btn-secondary" :disabled="page <= 1" @click="changePage(page - 1)">Anterior</button><span>Página {{ page }} de {{ Math.ceil(result.total / result.limit) }}</span><button class="btn-secondary" :disabled="page * result.limit >= result.total" @click="changePage(page + 1)">Próxima</button></nav>
    </template>
  </div>
</template>
