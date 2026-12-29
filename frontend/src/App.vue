<script setup lang="ts">
import { computed, ref } from 'vue'
import { ConnectEmulator, ConnectEmulatorForWriting } from '../wailsjs/go/main/App'
import type { connection, main } from '../wailsjs/go/models'
import Explorer from './explorer/Explorer.vue'
import Profiles from './connections/Profiles.vue'
import { useDiagnostic } from './diagnostic'

const page = ref('profiles')
const session = ref<connection.SessionView>()
const profileAction = ref('')
const localBusy = ref(false)
const localError = ref('')
const writeNotice = ref<main.CreateResult | main.BatchResult>()
const connecting = computed(() => profileAction.value === 'connect' || localBusy.value)

function updateEstimate(next: connection.SessionView) {
  const current = session.value
  if (current?.id === next.id) {
    session.value = {
      ...current,
      reads: Math.max(current.reads, next.reads),
      writes: Math.max(current.writes, next.writes),
      deletes: Math.max(current.deletes, next.deletes),
      writeEstimateIncomplete: current.writeEstimateIncomplete || next.writeEstimateIncomplete
    }
  }
}

async function connectLocal(write: boolean) {
  if (profileAction.value || localBusy.value) return
  localBusy.value = true
  localError.value = ''
  try {
    const response = await (write ? ConnectEmulatorForWriting() : ConnectEmulator())
    session.value = response.session
    if (response.code === 'ok') page.value = 'explorer'
    else localError.value = response.message
  } catch {
    localError.value = 'Falha na comunicação com o aplicativo. Tente novamente.'
  } finally {
    localBusy.value = false
  }
}

const { loading, result, read } = useDiagnostic()
</script>

<template>
  <header class="flex items-center justify-between">
    <div class="flex items-center gap-2 text-2xl font-bold tracking-tight">
      <img src="../../prototype/firego.svg" width="32" height="36" alt="">FireGo
    </div>
    <nav class="flex gap-2" aria-label="Seções do FireGo">
      <button class="header-tab" type="button" :aria-pressed="page === 'profiles'" @click="page = 'profiles'">Conexões</button>
      <button class="header-tab" type="button" :aria-pressed="page === 'explorer'" @click="page = 'explorer'">Explorador</button>
      <button class="header-tab" type="button" :aria-pressed="page === 'emulator'" @click="page = 'emulator'">Emulador local</button>
    </nav>
  </header>
  <div v-if="writeNotice" class="write-notice connection-card" role="status">
    <div>
      <p>{{ writeNotice.message }}</p>
      <p class="explorer-path">{{ writeNotice.projectId }} / {{ writeNotice.databaseId }} / {{ writeNotice.path }}</p>
      <ol v-if="'ids' in writeNotice && writeNotice.ids?.length" class="batch-ids" aria-label="IDs do lote anterior">
        <li v-for="id in writeNotice.ids" :key="id">{{ id }}</li>
      </ol>
    </div>
    <button class="secondary" type="button" @click="writeNotice = undefined">Dispensar</button>
  </div>
  <Profiles v-show="page === 'profiles'" v-model:session="session" :inert="localBusy" @action="profileAction = $event" />
  <Explorer v-show="page === 'explorer'" :active="page === 'explorer'" :session="session" :connecting="connecting"
    @estimate="updateEstimate" @notice="writeNotice = $event" @connections="page = 'profiles'" />
  <main v-show="page === 'emulator'">
    <h1 class="text-3xl font-semibold tracking-tight">Diagnóstico de conexão</h1>
    <p class="mt-2 mb-6 text-slate-600">Verifique a leitura de um documento no Firestore Emulator.</p>
    <section class="rounded-2xl border border-slate-200 bg-white shadow-sm">
      <dl class="grid grid-cols-2 gap-5 p-6">
        <div><dt>Projeto</dt><dd>demo-firego</dd></div>
        <div><dt>Banco de dados</dt><dd>(default)</dd></div>
        <div><dt>Endereço</dt><dd>127.0.0.1:8080</dd></div>
        <div><dt>Documento</dt><dd>diagnostico/conexao</dd></div>
      </dl>
      <div class="actions flex flex-wrap items-center gap-4 border-t border-slate-200 p-6">
        <div role="status" aria-live="polite" class="feedback" :class="result?.code === 'ok' ? 'success' : result ? 'failure' : ''">
          <span v-if="loading">Lendo documento…</span>
          <template v-else-if="result">
            {{ result.message }}
            <code v-if="result.code === 'ok'">status = {{ result.status }}</code>
          </template>
          <span v-else>Nenhuma leitura realizada.</span>
        </div>
        <button type="button" :disabled="loading" @click="read">
          {{ loading ? 'Lendo…' : !result ? 'Testar leitura' : result.code === 'ok' ? 'Testar novamente' : 'Tentar novamente' }}
        </button>
      </div>
    </section>
    <div class="mt-5 flex flex-wrap items-center gap-3">
      <button type="button" :disabled="!!profileAction || localBusy" @click="connectLocal(false)">{{ localBusy ? 'Conectando…' : 'Conectar ao emulador local' }}</button>
      <button class="secondary" type="button" :disabled="!!profileAction || localBusy" @click="connectLocal(true)">Conectar ao emulador para testar escrita</button>
    </div>
    <p v-if="localError" class="mt-3 text-sm failure" role="status">{{ localError }}</p>
  </main>
</template>
