<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { ApiError, createRecord, getRecord, type DataRecord } from '../api'
import LookupField from '../components/LookupField.vue'

const emit = defineEmits<{ saved: [message: string] }>()
const values = reactive({ protocolo: '', funcionario_cpf: '', paciente_cns: '', medico_crm: '', data_emissao_receita: '', observacoes: '' })
let nextItemID = 0
function newItem() { return { id: nextItemID++, lote_numero_lote: '', quantidade_entregue: '' } }
const items = ref([newItem()])
const employee = ref<DataRecord | null>(null)
const employeeLoading = ref(false)
const employeeError = ref('')
const errors = ref<Record<string, string>>({})
const error = ref('')
const saving = ref(false)
const lotFilters = computed(() => ({ funcionario_cpf: values.funcionario_cpf }))
let active = true
let employeeGeneration = 0

async function loadEmployee() {
  const generation = ++employeeGeneration
  employee.value = null; employeeError.value = ''; employeeLoading.value = false
  if (!values.funcionario_cpf) return
  employeeLoading.value = true
  try {
    const record = await getRecord('funcionarios', values.funcionario_cpf)
    if (active && generation === employeeGeneration) employee.value = record
  } catch (e) {
    if (active && generation === employeeGeneration) employeeError.value = e instanceof Error ? e.message : 'Não foi possível consultar a unidade do funcionário.'
  } finally { if (active && generation === employeeGeneration) employeeLoading.value = false }
}
watch(() => values.funcionario_cpf, () => {
  items.value = [newItem()]
  errors.value = {}
  void loadEmployee()
})
onBeforeUnmount(() => { active = false; employeeGeneration++ })

function addItem() {
  if (saving.value || items.value.length >= 100) return
  items.value.push(newItem())
}
function removeItem(index: number) {
  if (saving.value || items.value.length <= 1) return
  items.value.splice(index, 1)
  errors.value = {}
}
function itemError(index: number, key: string) { return errors.value[`itens.${index}.${key}`] }
async function submit() {
  if (saving.value || employeeLoading.value || !employee.value) return
  saving.value = true; error.value = ''; errors.value = {}
  const payload: DataRecord = {
    ...values,
    itens: items.value.map(item => ({ lote_numero_lote: item.lote_numero_lote, quantidade_entregue: item.quantidade_entregue === '' ? null : Number(item.quantidade_entregue) })),
  }
  try {
    const result = await createRecord('dispensacoes', payload)
    if (!active) return
    emit('saved', result.message)
    window.location.hash = `/dispensacoes/registro/${encodeURIComponent(String(result.id))}`
  } catch (e) {
    if (!active) return
    error.value = e instanceof Error ? e.message : 'Não foi possível registrar a dispensação.'
    if (e instanceof ApiError) errors.value = e.fields
    await nextTick()
    document.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
  } finally { if (active) saving.value = false }
}
</script>

<template>
  <div class="page-heading"><div><p class="eyebrow">Nova dispensação</p><h1>Registrar entrega de suprimentos</h1><p class="subtitle">Informe os responsáveis e os itens entregues ao paciente. Os campos com * são obrigatórios.</p></div></div>
  <form class="panel record-form" @submit.prevent="submit">
    <div v-if="error" class="notice-error" role="alert">{{ error }}</div>
    <fieldset :disabled="saving">
      <div class="form-grid">
        <div class="form-field">
          <label for="protocolo">Protocolo *</label>
          <input id="protocolo" v-model="values.protocolo" required maxlength="50" :aria-invalid="!!errors.protocolo || undefined" aria-describedby="protocolo-hint" />
          <p id="protocolo-hint" class="field-hint">Use um identificador único para esta entrega.</p>
          <p v-if="errors.protocolo" class="field-error">{{ errors.protocolo }}</p>
        </div>
        <div class="form-field">
          <label for="data_emissao_receita">Data de emissão da receita *</label>
          <input id="data_emissao_receita" v-model="values.data_emissao_receita" type="date" required :aria-invalid="!!errors.data_emissao_receita || undefined" />
          <p v-if="errors.data_emissao_receita" class="field-error">{{ errors.data_emissao_receita }}</p>
        </div>
        <div class="form-field">
          <label for="funcionario_cpf">Funcionário responsável *</label>
          <LookupField id="funcionario_cpf" v-model="values.funcionario_cpf" resource="funcionarios" label="Funcionário responsável" :invalid="!!errors.funcionario_cpf" />
          <p v-if="errors.funcionario_cpf" class="field-error">{{ errors.funcionario_cpf }}</p>
          <p v-if="employeeLoading" class="field-hint" role="status">Consultando a unidade do funcionário…</p>
          <p v-else-if="employee" class="field-hint">Unidade: {{ employee.ubs_nome }} · Código {{ employee.ubs_codigo }}. Ao trocar o funcionário, selecione os lotes novamente.</p>
          <div v-if="employeeError" class="field-error" role="alert">{{ employeeError }} <button type="button" class="text-link" @click="loadEmployee">Tentar novamente</button></div>
        </div>
        <div class="form-field">
          <label for="paciente_cns">Paciente *</label>
          <LookupField id="paciente_cns" v-model="values.paciente_cns" resource="pacientes" label="Paciente" :invalid="!!errors.paciente_cns" />
          <p v-if="errors.paciente_cns" class="field-error">{{ errors.paciente_cns }}</p>
        </div>
        <div class="form-field">
          <label for="medico_crm">Médico prescritor *</label>
          <LookupField id="medico_crm" v-model="values.medico_crm" resource="medicos" label="Médico prescritor" :invalid="!!errors.medico_crm" />
          <p v-if="errors.medico_crm" class="field-error">{{ errors.medico_crm }}</p>
        </div>
        <div class="form-field full-width">
          <label for="observacoes">Observações</label>
          <textarea id="observacoes" v-model="values.observacoes" rows="3" maxlength="65535" :aria-invalid="!!errors.observacoes || undefined" />
          <p v-if="errors.observacoes" class="field-error">{{ errors.observacoes }}</p>
        </div>
      </div>
      <section class="mt-9" aria-label="Itens da entrega">
        <div class="section-heading"><h2>Itens da entrega</h2><button type="button" class="text-link" :disabled="!employee || items.length >= 100" @click="addItem">+ Adicionar lote</button></div>
        <p v-if="errors.itens" class="field-error" role="alert">{{ errors.itens }}</p>
        <p v-if="!employee" class="field-hint">Selecione o funcionário para consultar os lotes da sua UBS.</p>
        <template v-else>
          <div v-for="(item, index) in items" :key="item.id" class="panel mt-6">
            <div class="section-heading"><h2>Item {{ index + 1 }}</h2><button type="button" class="text-link" :disabled="items.length === 1" :aria-label="`Remover item ${index + 1}`" @click="removeItem(index)">Remover</button></div>
            <div class="form-grid">
              <div class="form-field">
                <label :for="`lote-${item.id}`">Suprimento / lote *</label>
                <LookupField :id="`lote-${item.id}`" v-model="item.lote_numero_lote" resource="lotes" label="Suprimento ou lote" :filters="lotFilters" :invalid="!!itemError(index, 'lote_numero_lote')" empty-message="Nenhum lote com saldo encontrado nesta UBS para a pesquisa informada." />
                <p v-if="itemError(index, 'lote_numero_lote')" class="field-error">{{ itemError(index, 'lote_numero_lote') }}</p>
              </div>
              <div class="form-field">
                <label :for="`quantidade-${item.id}`">Quantidade entregue *</label>
                <input :id="`quantidade-${item.id}`" v-model="item.quantidade_entregue" type="number" required min="1" max="2147483647" step="1" :aria-invalid="!!itemError(index, 'quantidade_entregue') || undefined" />
                <p v-if="itemError(index, 'quantidade_entregue')" class="field-error">{{ itemError(index, 'quantidade_entregue') }}</p>
              </div>
            </div>
          </div>
        </template>
        <p class="field-hint">Confira o saldo e a validade indicados em cada lote. A data e a hora da entrega são registradas automaticamente. A confirmação dará baixa nas quantidades informadas.</p>
      </section>
    </fieldset>
    <div class="form-actions"><a href="#/dispensacoes" class="btn-secondary" :aria-disabled="saving || undefined" @click="saving && $event.preventDefault()">Cancelar</a><button type="submit" class="btn-primary" :disabled="saving || employeeLoading || !employee">{{ saving ? 'Registrando…' : 'Confirmar dispensação' }}</button></div>
  </form>
</template>
