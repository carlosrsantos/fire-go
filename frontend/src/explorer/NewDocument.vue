<script setup lang="ts">
import type { connection, main } from '../../wailsjs/go/models'
import { defineAsyncComponent } from 'vue'

const draft = defineModel<main.CreateInput>({ required: true })
defineProps<{
  session: connection.SessionView
  busy: boolean
  result?: main.CreateResult
  active: boolean
}>()
const emit = defineEmits<{
  close: []
  validate: []
  format: []
  create: []
  open: []
}>()
const DocumentEditor = defineAsyncComponent(() => import('./DocumentEditor.vue'))
</script>

<template>
  <section class="connection-card explorer-new" aria-label="Novo documento">
    <div class="explorer-section-title">
      <h2>Novo documento</h2>
      <button class="secondary" type="button" :disabled="busy" @click="emit('close')">Voltar ao explorador</button>
    </div>
    <p class="explorer-path">{{ session.projectId }} / {{ session.databaseId }} · {{ draft.collection || 'Escolha a coleção' }}</p>
    <div v-if="result" class="mb-3" role="status" :class="result.code === 'ok' || result.code === 'created' ? 'success' : 'failure'">
      <p>{{ result.message }} <code v-if="result.field">{{ result.field }}</code></p>
      <p v-if="result.id || result.code === 'unknown_result'" class="explorer-path">{{ result.projectId }} / {{ result.databaseId }} / {{ result.path }}</p>
      <button v-if="result.code === 'created' || result.code === 'already_exists' || (result.code === 'unknown_result' && result.id)"
        class="secondary mt-2" type="button" @click="emit('open')">
        {{ result.code === 'created' ? 'Abrir documento criado' : 'Conferir documento' }}
      </button>
    </div>
    <form @submit.prevent="emit('create')">
      <fieldset :disabled="busy || result?.code === 'created'">
        <div class="explorer-new-fields">
          <label>Caminho da coleção
            <input v-model="draft.collection" required spellcheck="false" placeholder="ex. lojas/sp/produtos">
          </label>
          <label>Modo do ID
            <select v-model="draft.idMode">
              <option value="auto">ID automático</option>
              <option value="custom">ID personalizado</option>
            </select>
          </label>
          <label v-if="draft.idMode === 'custom'">ID personalizado
            <input v-model="draft.id" required spellcheck="false" placeholder="ex. produto-01">
          </label>
        </div>
        <DocumentEditor v-if="active" v-model:text="draft.json" :editable="true"
          :locked="busy || result?.code === 'created'" />
        <div class="mt-3 flex flex-wrap gap-2">
          <button class="secondary" type="button" @click="emit('format')">Formatar JSON</button>
          <button class="secondary" type="button" @click="emit('validate')">Validar</button>
          <button type="submit" :disabled="!session.writeEnabled">{{ busy ? 'Aguarde…' : 'Criar documento' }}</button>
        </div>
      </fieldset>
    </form>
  </section>
</template>
