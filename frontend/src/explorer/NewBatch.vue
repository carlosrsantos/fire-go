<script setup lang="ts">
import type { connection, main } from '../../wailsjs/go/models'
import { defineAsyncComponent } from 'vue'

const draft = defineModel<main.BatchInput>({ required: true })
defineProps<{
  session: connection.SessionView
  busy: boolean
  result?: main.BatchResult
  active: boolean
}>()
const emit = defineEmits<{ close: []; validate: []; format: []; create: [] }>()
const DocumentEditor = defineAsyncComponent(() => import('./DocumentEditor.vue'))
</script>

<template>
  <section class="connection-card explorer-new explorer-batch" aria-label="Novo lote">
    <div class="explorer-section-title">
      <h2>Novo lote</h2>
      <button class="secondary" type="button" :disabled="busy" @click="emit('close')">Voltar ao explorador</button>
    </div>
    <p class="explorer-path">{{ session.projectId }} / {{ session.databaseId }} · {{ draft.collection || 'Escolha a coleção' }}</p>
    <div v-if="result" class="mb-3" role="status" :class="result.code === 'ok' || result.code === 'created' ? 'success' : 'failure'">
      <p>
        <strong v-if="result.item">Item {{ result.item }}<code v-if="result.field" class="batch-field">[{{ result.item - 1 }}]{{ result.field }}</code> · </strong>
        {{ result.message }}
      </p>
      <p v-if="result.conflictId" class="explorer-path">ID em conflito · {{ result.conflictId }}</p>
      <template v-if="result.code === 'created' || result.code === 'unknown_result'">
        <p class="explorer-path">{{ result.projectId }} / {{ result.databaseId }} / {{ result.path }}</p>
        <ol v-if="result.ids?.length" class="batch-ids" aria-label="IDs do lote">
          <li v-for="id in result.ids" :key="id">{{ id }}</li>
        </ol>
      </template>
    </div>
    <form @submit.prevent="emit('create')">
      <fieldset :disabled="busy || result?.code === 'created'">
        <div class="explorer-new-fields">
          <label>Caminho da coleção
            <input v-model="draft.collection" required spellcheck="false" placeholder="ex. lojas/sp/produtos">
          </label>
          <label>Modo dos IDs
            <select v-model="draft.idMode" required>
              <option value="" disabled>Selecione um modo</option>
              <option value="auto">IDs automáticos</option>
              <option value="custom">IDs personalizados</option>
            </select>
          </label>
        </div>
        <p class="explorer-note">De 1 a 100 documentos no mesmo lote.</p>
        <code v-if="draft.idMode === 'auto'" class="batch-example">[{"nome":"Câmera"},{"nome":"Sensor"}]</code>
        <code v-if="draft.idMode === 'custom'" class="batch-example">[{"id":"camera-01","data":{"nome":"Câmera"}}]</code>
        <DocumentEditor v-if="active" v-model:text="draft.json" editable
          aria-label="Array Extended JSON do novo lote" :locked="busy || result?.code === 'created'" />
        <div class="mt-3 flex flex-wrap gap-2">
          <button class="secondary" type="button" @click="emit('format')">Formatar JSON</button>
          <button class="secondary" type="button" @click="emit('validate')">Validar lote</button>
          <button type="submit" :disabled="!session.writeEnabled">{{ busy ? 'Aguarde…' : 'Criar lote' }}</button>
        </div>
      </fieldset>
    </form>
  </section>
</template>
