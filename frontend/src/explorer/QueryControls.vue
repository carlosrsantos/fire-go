<script setup lang="ts">
import { ref } from 'vue'
import type { explorer } from '../../wailsjs/go/models'

defineProps<{ applied: boolean }>()
const draft = defineModel<explorer.QueryOptions>({ required: true })
const emit = defineEmits<{ find: [id: string]; apply: []; clear: [] }>()
const id = ref('')
const operators = ['==', '!=', '>', '>=', '<', '<=']
</script>

<template>
  <form class="explorer-parent-form" @submit.prevent="emit('find', id)">
    <label for="find-id">Buscar documento por ID exato</label>
    <div class="flex gap-2">
      <input id="find-id" v-model="id" placeholder="ID do documento" required>
      <button class="secondary" type="submit">Buscar</button>
    </div>
  </form>
  <details class="explorer-query">
    <summary>Filtro e ordenação{{ applied ? ' aplicados' : '' }}</summary>
    <form class="explorer-query-fields" @submit.prevent="emit('apply')">
      <label>
        Campo do filtro
        <input v-model="draft.filterField" placeholder="Ex. status">
      </label>
      <template v-if="draft.filterField">
        <label>
          Operador
          <select v-model="draft.operator">
            <option v-for="operator in operators" :key="operator">{{ operator }}</option>
          </select>
        </label>
        <label>
          Valor em Extended JSON
          <input v-model="draft.value" placeholder='Ex. "ativo" ou 42' required>
        </label>
      </template>
      <label>
        Campo de ordenação
        <input v-model="draft.sortField" :placeholder="draft.filterField && draft.operator !== '==' ? draft.filterField : 'ID do documento'">
      </label>
      <label>
        Direção
        <select v-model="draft.descending">
          <option :value="false">Crescente</option>
          <option :value="true">Decrescente</option>
        </select>
      </label>
      <p>Separe campos aninhados por pontos. A ordenação inclui documentos que têm o campo informado.</p>
      <div class="flex flex-wrap gap-2">
        <button type="submit">Aplicar</button>
        <button class="secondary" type="button" @click="emit('clear')">Limpar</button>
      </div>
    </form>
  </details>
</template>
