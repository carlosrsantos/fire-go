<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  CancelConnection, ChooseCredential, Connect, DiscardCredential, Disconnect,
  ListProfiles, RemoveProfile, SaveProfile, SetProductionWrite, TestProfile
} from '../../wailsjs/go/main/App'
import type { connection, main } from '../../wailsjs/go/models'

import { environment, environments } from './environments'

const session = defineModel<connection.SessionView>('session')
const emit = defineEmits<{ action: [value: string] }>()
const emptyProfile = (): main.ProfileInput => ({
  id: '', name: '', projectId: '', databaseId: '(default)', environment: 'unclassified',
  readOnly: false, credentialToken: ''
})

const profiles = ref<main.ProfileView[]>([])
const form = ref<main.ProfileInput>()
const busy = ref('')
const feedback = ref('')
const failed = ref(false)
const projectConfirmed = ref(false)
const deleting = ref<main.ProfileView>()
const approving = ref<connection.SessionView>()

function showResult(result: main.ProfileResult) {
  const next = result.session
  const current = session.value
  if (next && current?.id === next.id) {
    next.reads = Math.max(current.reads, next.reads)
    next.writes = Math.max(current.writes, next.writes)
    next.deletes = Math.max(current.deletes, next.deletes)
    next.writeEstimateIncomplete ||= current.writeEstimateIncomplete
  }
  session.value = next
  failed.value = result.code !== 'ok'
  feedback.value = result.message
  return !failed.value
}

async function run(action: string, job: () => Promise<void>) {
  if (busy.value) return
  busy.value = action
  emit('action', action)
  feedback.value = ''
  failed.value = false
  try {
    await job()
  } catch {
    failed.value = true
    feedback.value = 'Falha na comunicação com o aplicativo. Tente novamente.'
  } finally {
    busy.value = ''
    emit('action', '')
  }
}

async function reload() {
  const result = await ListProfiles()
  if (showResult(result)) profiles.value = result.profiles ?? []
}

onMounted(() => void run('load', reload))

function edit(profile?: main.ProfileView) {
  form.value = profile ? { ...profile, credentialToken: '' } : emptyProfile()
  projectConfirmed.value = Boolean(profile)
  feedback.value = ''
}

async function cancelForm() {
  if (form.value?.credentialToken) await DiscardCredential(form.value.credentialToken)
  form.value = undefined
}

async function selectCredential() {
  const current = form.value
  if (!current) return
  await run('pick', async () => {
    const result = await ChooseCredential()
    if (showResult(result) && result.selection) {
      current.projectId = result.selection.projectId
      current.credentialToken = result.selection.token
      projectConfirmed.value = false
    }
  })
}

async function save() {
  const current = form.value
  if (!current || !projectConfirmed.value) return
  await run('save', async () => {
    if (showResult(await SaveProfile(current))) {
      form.value = undefined
      await reload()
      if (!failed.value) feedback.value = 'Perfil salvo.'
    }
  })
}

async function test() {
  const current = form.value
  if (!current || !projectConfirmed.value) return
  await run('test', async () => {
    showResult(await TestProfile(current))
  })
}

async function connect(profile?: main.ProfileView) {
  if (!profile && (!form.value || !projectConfirmed.value)) return
  const input = profile ? emptyProfile() : form.value!
  await run('connect', async () => {
    if (showResult(await Connect(profile?.id ?? '', input))) {
      form.value = undefined
      feedback.value = 'Conexão ativa.'
    }
  })
}

async function remove() {
  const profile = deleting.value
  if (!profile) return
  deleting.value = undefined
  await run('remove', async () => {
    if (showResult(await RemoveProfile(profile.id))) {
      await reload()
      if (!failed.value) feedback.value = 'Perfil removido.'
    }
  })
}

async function disconnect() {
  const active = session.value
  if (!active) return
  await run('disconnect', async () => {
    if (showResult(await Disconnect(active.id))) feedback.value = 'Conexão encerrada.'
  })
}

async function changeWrite(active: connection.SessionView, enable: boolean) {
  approving.value = undefined
  await run('authorize', async () => {
    showResult(await SetProductionWrite(active.id, active.projectId, active.databaseId, enable))
  })
}
</script>

<template>
  <main class="connections">
    <div class="mb-5 flex flex-wrap items-center justify-between gap-3">
      <h1 class="text-3xl font-semibold tracking-tight">Conexões</h1>
      <button v-if="!form" type="button" :disabled="!!busy || !!deleting || !!approving" @click="edit()">Novo perfil</button>
    </div>

    <section class="connection-card" aria-label="Sessão">
      <div v-if="busy === 'connect'" class="flex flex-wrap items-center justify-between gap-3">
        <strong>Conectando…</strong>
        <button class="secondary" type="button" @click="CancelConnection()">Cancelar conexão</button>
      </div>
      <div v-else-if="session">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <strong class="break-all">{{ session.projectId }} / {{ session.databaseId }}</strong>
            <div class="mt-2 flex flex-wrap gap-2 text-sm">
              <span class="rounded-full px-3 py-1" :class="environment(session.environment).color">{{ session.emulator ? 'Emulador local' : environment(session.environment).label }}</span>
              <span class="rounded-full bg-slate-100 px-3 py-1 text-slate-700">{{ session.writeEnabled ? 'Escrita habilitada' : 'Somente leitura' }}</span>
            </div>
          </div>
          <button class="secondary" type="button" :disabled="!!busy || !!deleting || !!approving" @click="disconnect">Desconectar</button>
        </div>
        <p class="mt-3 text-sm text-slate-600">Estimativa da sessão · {{ session.reads }} leitura(s) · {{ session.writes }} escrita(s) · {{ session.deletes }} exclusão(ões)</p>
        <button v-if="session.canAuthorize && session.writeEnabled" class="secondary mt-3" type="button" :disabled="!!busy || !!deleting" @click="changeWrite(session, false)">Voltar para somente leitura</button>
        <button v-else-if="session.canAuthorize && !approving" class="secondary mt-3" type="button" :disabled="!!busy || !!deleting" @click="approving = session">Habilitar escrita em produção</button>
        <div v-if="approving" class="mt-3 rounded-lg bg-red-50 p-4" role="group" aria-label="Confirmar escrita em produção">
          <p>Habilitar a escrita nesta sessão em <strong>{{ approving.projectId }} / {{ approving.databaseId }}</strong>?</p>
          <div class="mt-3 flex gap-2">
            <button class="secondary" type="button" @click="approving = undefined">Cancelar</button>
            <button type="button" @click="changeWrite(approving, true)">Confirmar escrita</button>
          </div>
        </div>
      </div>
      <strong v-else>Desconectado</strong>
    </section>

    <p v-if="feedback" class="my-3 text-sm" :class="failed ? 'failure' : 'success'" role="status">{{ feedback }}</p>

    <form v-if="form" class="connection-card mt-4" @submit.prevent="save">
      <h2 class="mb-4 text-lg font-semibold">{{ form.id ? 'Editar perfil' : 'Novo perfil' }}</h2>
      <fieldset :disabled="!!busy || !!approving">
        <div class="grid gap-4 sm:grid-cols-2">
          <label>Nome <input v-model="form.name" required maxlength="100" placeholder="Ex. Desenvolvimento"></label>
          <label>Banco de dados <input v-model="form.databaseId" placeholder="(default)"></label>
          <label>Ambiente
            <select v-model="form.environment">
              <option v-for="(item, key) in environments" :key="key" :value="key">{{ item.label }}</option>
            </select>
          </label>
          <div>
            <div class="text-sm font-medium">Credencial de conta de serviço</div>
            <button class="secondary mt-1" type="button" @click="selectCredential">Selecionar JSON</button>
          </div>
        </div>
        <label v-if="form.projectId && !form.credentialToken" class="mt-4 block text-sm">Projeto confirmado · <strong>{{ form.projectId }}</strong></label>
        <label v-if="form.credentialToken" class="mt-4 flex items-center gap-2 text-sm">
          <input v-model="projectConfirmed" type="checkbox"> Confirmo o projeto <strong>{{ form.projectId }}</strong>
        </label>
        <label class="mt-4 flex items-center gap-2 text-sm"><input v-model="form.readOnly" type="checkbox"> Sempre somente leitura</label>
        <p class="my-3 text-sm text-slate-600">{{ form.id && form.id === session?.profileId ? 'Salvar a alteração encerra a sessão deste perfil.' : 'Testar ou conectar faz uma leitura no banco escolhido.' }}</p>
        <div class="flex flex-wrap gap-2">
          <button class="secondary" type="button" @click="run('cancel', cancelForm)">Cancelar</button>
          <button class="secondary" type="button" :disabled="!projectConfirmed || !form.name.trim()" @click="test">{{ busy === 'test' ? 'Testando…' : 'Testar acesso' }}</button>
          <button v-if="!form.id" class="secondary" type="button" :disabled="!projectConfirmed || !form.name.trim()" @click="connect()">Conectar sem salvar</button>
          <button type="submit" :disabled="!projectConfirmed || !form.name.trim()">Salvar perfil</button>
        </div>
      </fieldset>
    </form>

    <section v-else class="connection-card mt-4" aria-label="Perfis salvos">
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-lg font-semibold">Perfis salvos</h2>
        <button class="secondary" type="button" :disabled="!!busy || !!deleting || !!approving" @click="run('load', reload)">Atualizar</button>
      </div>
      <p v-if="profiles.length === 0" class="mt-3 text-sm text-slate-600">Nenhum perfil salvo.</p>
      <ul v-else class="mt-2 divide-y divide-slate-200">
        <li v-for="profile in profiles" :key="profile.id" class="py-3">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="min-w-0">
              <strong class="block break-words">{{ profile.name }}</strong>
              <span class="break-all text-sm text-slate-600">{{ profile.projectId }} / {{ profile.databaseId }} · {{ environment(profile.environment).label }}</span>
            </div>
            <div class="flex flex-wrap gap-2">
              <button class="secondary" type="button" :disabled="!!busy || !!deleting || !!approving" @click="edit(profile)">Editar</button>
              <button class="secondary" type="button" :disabled="!!busy || !!deleting || !!approving" @click="deleting = profile">Remover</button>
              <button type="button" :disabled="!!busy || !!deleting || !!approving" @click="connect(profile)">{{ session?.profileId === profile.id ? 'Reconectar' : 'Conectar' }}</button>
            </div>
          </div>
          <div v-if="deleting?.id === profile.id" class="mt-3 rounded-lg bg-slate-100 p-3" role="group" aria-label="Confirmar remoção do perfil">
            <p>Remover <strong>{{ profile.name }}</strong>? O arquivo de credenciais será preservado. {{ session?.profileId === profile.id ? 'A sessão ativa será encerrada.' : '' }}</p>
            <div class="mt-3 flex gap-2">
              <button class="secondary" type="button" @click="deleting = undefined">Cancelar</button>
              <button type="button" @click="remove">Confirmar remoção</button>
            </div>
          </div>
        </li>
      </ul>
    </section>
  </main>
</template>
