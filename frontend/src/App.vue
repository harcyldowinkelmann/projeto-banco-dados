<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { resources } from './resources'
import PortalIcon from './components/PortalIcon.vue'
import DashboardView from './views/DashboardView.vue'
import ResourceList from './views/ResourceList.vue'
import RecordForm from './views/RecordForm.vue'
import RecordDetail from './views/RecordDetail.vue'
import DispensationForm from './views/DispensationForm.vue'
const hash = ref(window.location.hash)
const menuOpen = ref(false)
const success = ref('')
const route = computed(() => {
  const parts = hash.value.replace(/^#\/?/, '').split('/').filter(Boolean)
  if (!parts.length) return { action: 'home', resource: undefined, id: '' }
  const resource = resources.find(r => r.path === parts[0])
  if (!resource) return { action: 'missing', resource: undefined, id: '' }
  if (parts.length === 1) return { action: 'list', resource, id: '' }
  if (parts.length === 2 && parts[1] === 'novo' && (!resource.readOnly || resource.canCreate)) return { action: 'create', resource, id: '' }
  if (parts.length === 3 && parts[1] === 'editar' && !resource.readOnly) {
    try { return { action: 'edit', resource, id: decodeURIComponent(parts[2]!) } } catch { /* endereço inválido */ }
  }
  if (parts.length === 3 && parts[1] === 'registro') {
    try { return { action: 'detail', resource, id: decodeURIComponent(parts[2]!) } } catch { /* endereço inválido */ }
  }
  return { action: 'missing', resource, id: '' }
})
function navigate() {
  hash.value = window.location.hash; menuOpen.value = false
  document.title = `${route.value.resource?.title || 'Início'} · Saúde Pública Municipal`
}
onMounted(() => { window.addEventListener('hashchange', navigate); navigate() })
onBeforeUnmount(() => window.removeEventListener('hashchange', navigate))
</script>
<template>
  <a href="#main-content" class="skip-link" @click.prevent="($refs.main as HTMLElement)?.focus()">Ir para o conteúdo</a>
  <div class="portal">
    <header class="masthead"><a href="#/" class="brand"><span class="brand-symbol"><PortalIcon name="cross" /></span><span><span class="brand-kicker">Rede municipal · UBS</span><strong>Saúde Pública Municipal</strong><span class="brand-subtitle">Gestão de suprimentos e assistência à saúde</span></span></a><div class="masthead-decoration" aria-hidden="true"><PortalIcon name="capsule"/><PortalIcon name="heart"/><PortalIcon name="doctor"/></div></header>
    <div class="utility-bar"><span>Portal de gestão da rede de saúde</span><a href="#/">Início</a><button class="mobile-menu" type="button" :aria-expanded="menuOpen" aria-controls="portal-menu" @click="menuOpen = !menuOpen">{{ menuOpen ? 'Fechar menu' : 'Abrir menu' }}</button></div>
    <div class="portal-body">
      <aside :class="['sidebar', { 'sidebar-open': menuOpen }]"><nav id="portal-menu" aria-label="Menu principal"><h2 class="sidebar-title">Saúde Pública Municipal</h2><a href="#/" :class="['nav-link', { active: route.action === 'home' }]" :aria-current="route.action === 'home' ? 'page' : undefined"><PortalIcon name="home"/>Visão geral</a><h2 class="sidebar-title mt-7">Cadastros e consultas</h2><a v-for="r in resources" :key="r.path" :href="`#/${r.path}`" :class="['nav-link', { active: route.resource?.path === r.path }]" :aria-current="route.resource?.path === r.path ? 'page' : undefined"><PortalIcon :name="r.icon"/>{{ r.title }}</a></nav><div class="sidebar-note"><strong>Informação a serviço do cuidado</strong><p>Cadastros organizados para acompanhar os suprimentos da rede.</p></div></aside>
      <main id="main-content" ref="main" tabindex="-1" class="main-content">
        <nav v-if="route.action !== 'home'" class="breadcrumbs" aria-label="Caminho de navegação"><a href="#/">Início</a><span aria-hidden="true">/</span><a v-if="route.resource && route.action !== 'list'" :href="`#/${route.resource.path}`">{{ route.resource.title }}</a><span v-else>{{ route.resource?.title || 'Página não encontrada' }}</span><template v-if="route.action === 'create' || route.action === 'edit' || route.action === 'detail'"><span aria-hidden="true">/</span><span>{{ route.action === 'create' ? (route.resource?.path === 'dispensacoes' ? 'Nova dispensação' : 'Novo cadastro') : route.action === 'edit' ? 'Editar cadastro' : 'Detalhes' }}</span></template></nav>
        <div v-if="success" class="notice-success" role="status"><span>{{ success }}</span><button type="button" aria-label="Fechar mensagem" @click="success = ''">×</button></div>
        <DashboardView v-if="route.action === 'home'" />
        <ResourceList v-else-if="route.action === 'list' && route.resource" :resource="route.resource" />
        <DispensationForm v-else-if="route.action === 'create' && route.resource?.path === 'dispensacoes'" @saved="success = $event" />
        <RecordForm v-else-if="(route.action === 'create' || route.action === 'edit') && route.resource" :key="`${route.action}/${route.resource.path}/${route.id}`" :resource="route.resource" :id="route.action === 'edit' ? route.id : undefined" @saved="success = $event" />
        <RecordDetail v-else-if="route.action === 'detail' && route.resource" :key="`${route.resource.path}/${route.id}`" :resource="route.resource" :id="route.id" @deleted="success = $event" />
        <section v-else class="panel empty-state"><h1>Página não encontrada</h1><p>Escolha um módulo no menu para continuar.</p><a href="#/" class="text-link">Voltar ao início</a></section>
      </main>
    </div>
    <footer class="portal-footer"><strong>Saúde Pública Municipal</strong><p>Controle de suprimentos em Unidades Básicas de Saúde</p><span>Projeto acadêmico · Sistemas de Informação · UFGD</span></footer>
  </div>
</template>
