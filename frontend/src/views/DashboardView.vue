<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { fetchOverview, listRecords, type DataRecord, type Overview } from '../api'
import { display, resources } from '../resources'
import PortalIcon from '../components/PortalIcon.vue'
const overview = ref<Overview | null>(null)
const deliveries = ref<DataRecord[]>([])
const loading = ref(false)
const error = ref('')
const moduleQuery = ref('')
let active = true
async function load() {
  loading.value = true; error.value = ''
  try { const [summary, records] = await Promise.all([fetchOverview(), listRecords('dispensacoes')]); if (active) { overview.value = summary; deliveries.value = records.data.sort((a,b) => String(b.data_hora).localeCompare(String(a.data_hora))).slice(0,4) } }
  catch (e) { if (active) error.value = e instanceof Error ? e.message : 'Não foi possível consultar os dados.' }
  finally { if (active) loading.value = false }
}
onMounted(load)
onBeforeUnmount(() => { active = false })
</script>
<template>
  <div class="home-columns"><div>
    <form class="search-bar" role="search" @submit.prevent><PortalIcon name="search" class="size-5 text-slate-500" /><label for="module-search" class="sr-only">Encontrar um módulo</label><input id="module-search" v-model="moduleQuery" type="search" placeholder="O que você deseja consultar?"/><span class="search-caption">Módulos</span></form>
    <div class="welcome"><p class="eyebrow">Informação e cuidado</p><h1>Uma rede de saúde.<br/>Informações conectadas.</h1><p>Consulte os cadastros, acompanhe os lotes e encontre as informações necessárias para o atendimento.</p></div>
    <section aria-label="Módulos do sistema"><div class="section-heading"><h2>Explore os módulos</h2></div><div class="module-grid"><a v-for="r in resources.filter(r => r.title.toLocaleLowerCase('pt-BR').includes(moduleQuery.toLocaleLowerCase('pt-BR')))" :key="r.path" :href="`#/${r.path}`" class="module-link"><span class="module-icon"><PortalIcon :name="r.icon"/></span><span><strong>{{ r.title }}</strong><small>{{ r.readOnly ? (r.canCreate ? 'Registrar e consultar entregas' : 'Consultar histórico de entregas') : `Consultar e cadastrar ${r.singular}` }}</small></span><span aria-hidden="true" class="module-arrow">→</span></a></div><p v-if="!resources.some(r => r.title.toLocaleLowerCase('pt-BR').includes(moduleQuery.toLocaleLowerCase('pt-BR')))" class="empty-state">Nenhum módulo encontrado.</p></section>
    <section class="mt-9"><div class="section-heading"><h2>Entregas registradas</h2><a href="#/dispensacoes" class="text-link">Ver histórico →</a></div><div v-if="error" class="notice-error" role="alert">{{ error }} <button class="text-link" @click="load">Tentar novamente</button></div><p v-else-if="loading" role="status" class="empty-state">Consultando a rede…</p><div v-else class="delivery-list"><a v-for="record in deliveries" :key="String(record.protocolo)" :href="`#/dispensacoes/registro/${encodeURIComponent(String(record.protocolo))}`"><span class="delivery-date">{{ display(record.data_hora, 'data_hora') }}</span><strong>{{ record.paciente_nome }}</strong><span>{{ record.protocolo }} · {{ record.ubs_nome }}</span><span aria-hidden="true">→</span></a><p v-if="!deliveries.length" class="empty-state">Nenhuma entrega registrada.</p></div></section>
  </div><aside class="context-column"><section><div class="section-heading"><h2>A rede em números</h2></div><dl class="network-stats"><div><dt>Unidades de saúde</dt><dd>{{ overview?.ubs ?? '—' }}</dd></div><div><dt>Suprimentos</dt><dd>{{ overview?.supplies ?? '—' }}</dd></div><div><dt>Lotes cadastrados</dt><dd>{{ overview?.lots ?? '—' }}</dd></div><div><dt>Dispensações</dt><dd>{{ overview?.dispensations ?? '—' }}</dd></div></dl></section><section class="feature-card"><PortalIcon name="box"/><p class="eyebrow">Atenção ao estoque</p><h2>Acompanhe a validade dos lotes</h2><p>Confira o saldo e os dias restantes para o vencimento em cada unidade.</p><a href="#/lotes">Consultar lotes →</a></section><section><div class="section-heading"><h2>Acesso rápido</h2></div><a class="quick-link" href="#/pacientes/novo">Cadastrar paciente →</a><a class="quick-link" href="#/suprimentos/novo">Cadastrar suprimento →</a><a class="quick-link" href="#/lotes/novo">Cadastrar lote →</a></section></aside></div>
</template>
