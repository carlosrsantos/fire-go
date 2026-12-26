<script setup lang="ts">
import { ref } from 'vue'
import Profiles from './connections/Profiles.vue'
import { useDiagnostic } from './diagnostic'

const page = ref('profiles')

const { loading, result, read } = useDiagnostic()
</script>

<template>
  <header class="flex items-center justify-between">
    <div class="flex items-center gap-2 text-2xl font-bold tracking-tight">
      <img src="../../prototype/firego.svg" width="32" height="36" alt="">FireGo
    </div>
    <nav class="flex gap-2" aria-label="Seções do FireGo">
      <button class="header-tab" type="button" :aria-pressed="page === 'profiles'" @click="page = 'profiles'">Conexões</button>
      <button class="header-tab" type="button" :aria-pressed="page === 'emulator'" @click="page = 'emulator'">Emulador local</button>
    </nav>
  </header>
  <Profiles v-show="page === 'profiles'" />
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
    <p class="mt-5 text-sm text-slate-600">Somente leitura · Sem acesso a bancos reais</p>
  </main>
</template>
