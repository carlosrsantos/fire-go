<script setup lang="ts">
import { computed, defineAsyncComponent, reactive, ref, watch } from 'vue'
import { CreateDocument, DeleteDocument, FindDocument, GetDocument, ListCollections, ListDocuments, QueryDocuments, UpdateDocument, ValidateNewDocument } from '../../wailsjs/go/main/App'
import { main, type connection, type explorer } from '../../wailsjs/go/models'
import { formatJSON } from './format'
import NewDocument from './NewDocument.vue'
import NewBatch from './NewBatch.vue'
import QueryControls from './QueryControls.vue'
import { useBatchDraft } from './useBatchDraft'
import { environment } from '../connections/environments'

const props = defineProps<{ session?: connection.SessionView; active: boolean; connecting: boolean }>()
const emit = defineEmits<{ estimate: [session: connection.SessionView]; notice: [result: main.CreateResult | main.BatchResult]; connections: [] }>()
const DocumentEditor = defineAsyncComponent(() => import('./DocumentEditor.vue'))

type Branch = { items: explorer.Item[]; cursor: string; loaded: boolean; busy: boolean; error: string }
type TreeRow = { kind: 'collection' | 'parent' | 'branch'; path: string; label: string; depth: number }

const hierarchy = reactive<Record<string, Branch>>(Object.create(null))
const parents = reactive<Record<string, string[]>>(Object.create(null))
const collection = ref('')
const emptyQuery = (): explorer.QueryOptions => ({ filterField: '', operator: '==', value: '', sortField: '', descending: false })
const queryDraft = ref(emptyQuery())
const appliedQuery = ref<explorer.QueryOptions>()
const page = ref<explorer.Item[]>([])
const pageError = ref('')
const pageBusy = ref(false)
const previousCursors = ref<string[]>([''])
const pageIndex = ref(0)
const nextCursor = ref('')
const parentID = ref('')
const parentError = ref('')
const selected = ref('')
const document = ref<main.DocumentView>()
const documentText = ref('')
const documentBusy = ref(false)
const documentError = ref('')
const formatted = ref(false)
const draft = ref<main.CreateInput>()
const draftResult = ref<main.CreateResult>()
const draftBusy = ref(false)
type Mutation = {
  sessionId: string
  projectId: string
  databaseId: string
  path: string
  version: string
  kind: 'update' | 'delete'
  mode: '' | 'partial' | 'replace'
  json: string
}
const mutation = ref<Mutation>()
const mutationBusy = ref(false)
const mutationResult = ref<main.CreateResult>()
const mustReload = computed(() => ['conflict', 'not_found', 'unknown_result', 'invalid_version'].includes(mutationResult.value?.code ?? ''))
const { batchDraft, batchResult, batchBusy, startBatch, closeBatch, validateBatch, submitBatch } =
  useBatchDraft(props, value => emit('estimate', value), value => emit('notice', value))
let pageRequest = 0
let documentRequest = 0
const bridgeError = 'Falha na comunicação com o aplicativo. Tente novamente.'

function clearDocument() {
  documentRequest++
  selected.value = ''
  document.value = undefined
  documentText.value = ''
  documentBusy.value = false
  documentError.value = ''
  formatted.value = false
}

function reset() {
  closeDraft()
  closeBatch()
  closeMutation()
  queryDraft.value = emptyQuery()
  appliedQuery.value = undefined
  Object.keys(hierarchy).forEach(key => delete hierarchy[key])
  Object.keys(parents).forEach(key => delete parents[key])
  collection.value = ''
  page.value = []
  pageError.value = ''
  pageBusy.value = false
  previousCursors.value = ['']
  nextCursor.value = ''
  pageIndex.value = 0
  pageRequest++
  parentID.value = ''
  parentError.value = ''
  clearDocument()
}

watch(() => props.session?.id, reset, { flush: 'sync' })
watch([() => props.session?.id, () => props.active, () => props.connecting], () => {
  if (props.active && !props.connecting && props.session && !hierarchy['']) {
    void loadBranch('')
  }
}, { immediate: true })

function count(result: main.ExplorerResult) {
  if (result.session) emit('estimate', result.session)
}

async function loadBranch(path: string, more = false) {
  const id = props.session?.id
  if (!id || props.connecting) return
  if (!more) hierarchy[path] = { items: [], cursor: '', loaded: false, busy: false, error: '' }
  const branch = hierarchy[path]
  if (!branch || branch.busy) return
  branch.busy = true
  branch.error = ''
  try {
    const result = await ListCollections(id, path, more ? branch.cursor : '')
    count(result)
    if (props.session?.id !== id || hierarchy[path] !== branch) return
    if (!result.page || result.code !== 'ok') {
      branch.error = result.message
      return
    }
    branch.items.push(...result.page.items)
    branch.cursor = result.page.cursor
    branch.loaded = true
  } catch {
    branch.error = bridgeError
  } finally {
    branch.busy = false
  }
}

const tree = computed(() => {
  const rows: TreeRow[] = []
  function visit(path: string, depth: number) {
    const branch = hierarchy[path]
    if (!branch) return
    for (const item of branch.items) {
      rows.push({ kind: 'collection', path: item.path, label: item.id, depth })
      for (const parent of parents[item.path] ?? []) {
        rows.push({ kind: 'parent', path: parent, label: parent.split('/').at(-1) ?? '', depth: depth + 1 })
        visit(parent, depth + 2)
      }
    }
    rows.push({ kind: 'branch', path, label: '', depth })
  }
  visit('', 0)
  return rows
})

const breadcrumbs = computed(() => {
  const parts = (selected.value || collection.value).split('/').filter(Boolean)
  return parts.map((label, index) => ({ label, path: parts.slice(0, index + 1).join('/'), document: index % 2 === 1 }))
})

async function loadPage(index: number) {
  const id = props.session?.id
  const path = collection.value
  if (!id || !path || props.connecting) return
  const request = ++pageRequest
  const cursor = previousCursors.value[index] ?? ''
  pageIndex.value = index
  pageError.value = ''
  nextCursor.value = ''
  page.value = []
  pageBusy.value = true
  clearDocument()
  try {
    const result = appliedQuery.value
      ? await QueryDocuments(id, path, cursor, appliedQuery.value)
      : await ListDocuments(id, path, cursor)
    count(result)
    if (request !== pageRequest || props.session?.id !== id) return
    if (!result.page || result.code !== 'ok') {
      pageError.value = result.message
      return
    }
    page.value = result.page.items
    nextCursor.value = result.page.cursor
  } catch {
    if (request === pageRequest) pageError.value = bridgeError
  } finally {
    if (request === pageRequest) pageBusy.value = false
  }
}

function refreshPage() {
  previousCursors.value = ['']
  void loadPage(0)
}

function selectCollection(path: string) {
  if (collection.value !== path) {
    queryDraft.value = emptyQuery()
    appliedQuery.value = undefined
  }
  collection.value = path
  parentID.value = ''
  parentError.value = ''
  refreshPage()
}

function applyQuery() {
  const query = { ...queryDraft.value }
  if (!query.filterField) query.value = ''
  appliedQuery.value = query
  refreshPage()
}

function clearQuery() {
  queryDraft.value = emptyQuery()
  appliedQuery.value = undefined
  refreshPage()
}

function nextPage() {
  if (!nextCursor.value || pageBusy.value) return
  previousCursors.value = [...previousCursors.value.slice(0, pageIndex.value + 1), nextCursor.value]
  void loadPage(pageIndex.value + 1)
}

async function openDocument(path: string, exactID?: string) {
  const id = props.session?.id
  if (!id || props.connecting) return
  clearDocument()
  const request = documentRequest
  selected.value = path
  documentBusy.value = true
  try {
    const result = exactID === undefined ? await GetDocument(id, path) : await FindDocument(id, collection.value, exactID)
    count(result)
    if (request !== documentRequest || props.session?.id !== id) return
    document.value = result.document
    if (!result.document || result.code !== 'ok') {
      if (exactID !== undefined && result.code === 'invalid_path') selected.value = ''
      documentError.value = result.message
      return
    }
    documentText.value = formatJSON(result.document.json)
  } catch {
    if (request === documentRequest) documentError.value = bridgeError
  } finally {
    if (request === documentRequest) documentBusy.value = false
  }
}

function closeMutation() {
  mutation.value = undefined
  mutationResult.value = undefined
  mutationBusy.value = false
}

function startMutation(kind: Mutation['kind']) {
  const session = props.session
  const current = document.value
  if (!session?.writeEnabled || !current?.version || (kind === 'update' && !current.json)) return
  mutation.value = {
    sessionId: session.id, projectId: session.projectId, databaseId: session.databaseId,
    path: current.path, version: current.version, kind, mode: '', json: documentText.value
  }
}

function reloadMutation() {
  const current = mutation.value
  if (!current || mutationBusy.value) return
  closeMutation()
  void openDocument(current.path)
}

async function submitMutation() {
  const current = mutation.value
  const session = props.session
  if (!current || !session?.writeEnabled || session.id !== current.sessionId || !props.active || props.connecting ||
    mutationBusy.value || mustReload.value || (current.kind === 'update' && !current.mode)) return
  mutationBusy.value = true
  mutationResult.value = undefined
  const { sessionId, projectId, databaseId, path, version } = current
  let result: main.CreateResult
  try {
    result = current.kind === 'delete' ? await DeleteDocument({ sessionId, path, version, confirmed: true })
      : await UpdateDocument({ sessionId, path, version, mode: current.mode, json: current.json })
  } catch {
    result = main.CreateResult.createFrom({
      code: 'unknown_result', projectId, databaseId, path,
      message: 'Não foi possível confirmar o resultado. Releia o documento antes de tentar novamente.'
    })
  }
  result.projectId ||= projectId
  result.databaseId ||= databaseId
  if (result.session) emit('estimate', result.session)
  else if (result.code === 'unknown_result') emit('estimate', { ...session, writeEstimateIncomplete: true })

  if (mutation.value !== current || props.session?.id !== sessionId) {
    emit('notice', result)
    return
  }
  mutationBusy.value = false
  if (result.code === 'updated' || result.code === 'deleted') {
    closeMutation()
    clearDocument()
    if (result.code === 'updated') {
      selected.value = path
      documentError.value = 'Releia o documento para ver a versão atual.'
    } else {
      page.value = page.value.filter(item => item.path !== path)
    }
    emit('notice', result)
  } else {
    mutationResult.value = result
    if (!props.active || props.connecting) emit('notice', result)
  }
}

function showChildren(path: string) {
  const parentCollection = path.slice(0, path.lastIndexOf('/'))
  const branchParents = parents[parentCollection] ?? (parents[parentCollection] = [])
  if (!branchParents.includes(path)) branchParents.push(path)
  if (!hierarchy[path]) void loadBranch(path)
}

function openKnownParent() {
  parentError.value = ''
  const id = parentID.value
  if (!id || id === '.' || id === '..' || id.includes('/')) {
    parentError.value = 'Informe um ID de documento sem barras.'
    return
  }
  showChildren(collection.value + '/' + id)
  parentID.value = ''
}

function closeDraft() {
  draft.value = undefined
  draftResult.value = undefined
  draftBusy.value = false
}

function startDraft() {
  const activeSession = props.session
  if (!activeSession?.writeEnabled) return
  draft.value = { sessionId: activeSession.id, collection: collection.value, idMode: 'auto', id: '', json: '{}' }
}

async function validateDraft(format = false) {
  const current = draft.value
  const activeSession = props.session
  if (!current || !activeSession || draftBusy.value) return
  draftBusy.value = true
  draftResult.value = undefined
  try {
    const result = await ValidateNewDocument({ ...current })
    if (draft.value !== current) return
    if (format && result.code === 'ok') {
      current.json = formatJSON(current.json)
      result.message = 'JSON formatado.'
    }
    draftResult.value = result
  } catch {
    if (draft.value === current) draftResult.value = { code: 'unexpected', message: bridgeError, path: current.collection,
      projectId: activeSession.projectId, databaseId: activeSession.databaseId }
  } finally {
    if (draft.value === current) draftBusy.value = false
  }
}

async function submitDraft() {
  const current = draft.value
  const activeSession = props.session
  if (!current || !activeSession?.writeEnabled || current.sessionId !== activeSession.id ||
    props.connecting || draftBusy.value) return
  const input = { ...current }
  draftBusy.value = true
  draftResult.value = undefined
  let result: main.CreateResult
  try {
    result = await CreateDocument(input)
  } catch {
    const id = input.idMode === 'custom' ? input.id : undefined
    result = {
      code: 'unknown_result',
      message: 'Resultado desconhecido. Confira o destino antes de fazer outra tentativa.',
      projectId: activeSession.projectId, databaseId: activeSession.databaseId,
      path: id ? input.collection + '/' + id : input.collection, id
    }
  }
  if (!result.projectId) {
    result.projectId = activeSession.projectId
    result.databaseId = activeSession.databaseId
  }
  if (result.session) emit('estimate', result.session)
  else if (result.code === 'unknown_result') emit('estimate', { ...activeSession, writeEstimateIncomplete: true })
  if (draft.value === current) {
    draftResult.value = result
    draftBusy.value = false
  }
  if (!props.active || props.connecting || draft.value !== current) emit('notice', result)
}

function openCreated() {
  const result = draftResult.value
  const destination = draft.value?.collection
  if (!result?.id || !destination || props.session?.id !== draft.value?.sessionId) return
  // Usar o destino da operação, inclusive se o caminho do rascunho foi alterado após um erro.
  const path = result.path
  const collectionPath = path.slice(0, path.lastIndexOf('/'))
  if (result.code === 'created') {
    emit('notice', result)
    const parentSeparator = collectionPath.lastIndexOf('/')
    const parentPath = parentSeparator < 0 ? '' : collectionPath.slice(0, parentSeparator)
    if (!hierarchy[parentPath]?.items.some(item => item.path === collectionPath)) {
      if (!parentPath || hierarchy[parentPath]) void loadBranch(parentPath)
      else showChildren(parentPath)
    }
  }
  closeDraft()
  if (collection.value !== collectionPath) selectCollection(collectionPath)
  void openDocument(path)
}

function formatCurrent() {
  documentText.value = formatJSON(documentText.value)
  formatted.value = true
}

function goCrumb(path: string, isDoc: boolean) {
  if (!isDoc) {
    selectCollection(path)
    return
  }
  const parentCollection = path.slice(0, path.lastIndexOf('/'))
  if (parentCollection !== collection.value) selectCollection(parentCollection)
  void openDocument(path)
}
</script>

<template>
  <main class="explorer-view">
    <div class="explorer-heading">
      <div>
        <h1 class="text-3xl font-semibold tracking-tight">Explorador</h1>
        <p v-if="session && !connecting" class="mt-1 text-sm text-slate-600">
          {{ session.projectId }} / {{ session.databaseId }} · {{ session.emulator ? 'Emulador local' : environment(session.environment).label }} · {{ session.writeEnabled ? 'Escrita habilitada' : 'Somente leitura' }}
        </p>
      </div>
      <p v-if="session && !connecting" class="text-sm text-slate-600" aria-live="polite">
        Estimativa da sessão · {{ session.reads }} {{ session.reads === 1 ? 'leitura' : 'leituras' }} · {{ session.writes }} {{ session.writes === 1 ? 'escrita' : 'escritas' }} · {{ session.deletes }} {{ session.deletes === 1 ? 'exclusão' : 'exclusões' }}
      </p>
    </div>
    <p v-if="session?.writeEstimateIncomplete" class="explorer-note failure" role="status">A estimativa de escritas e exclusões pode estar incompleta.</p>
    <div v-if="connecting" class="connection-card" role="status">Conectando…</div>
    <div v-else-if="!session" class="connection-card flex flex-wrap items-center justify-between gap-3">
      <p>Conecte a um perfil para navegar pelos documentos.</p>
      <button type="button" @click="emit('connections')">Abrir conexões</button>
    </div>
    <NewBatch v-else-if="batchDraft" v-model="batchDraft" :session="session" :busy="batchBusy"
      :result="batchResult" :active="active" @close="closeBatch" @validate="validateBatch()"
      @format="validateBatch(true)" @create="submitBatch" />
    <NewDocument v-else-if="draft" v-model="draft" :session="session" :busy="draftBusy"
      :result="draftResult" :active="active" @close="closeDraft" @validate="validateDraft()"
      @format="validateDraft(true)" @create="submitDraft" @open="openCreated" />
    <section v-else-if="mutation" class="connection-card">
      <form @submit.prevent="submitMutation">
        <h2>{{ mutation.kind === 'update' ? 'Editar documento' : 'Confirmar exclusão' }}</h2>
        <p class="explorer-path">{{ mutation.projectId }} / {{ mutation.databaseId }} / {{ mutation.path }}</p>
        <template v-if="mutation.kind === 'update'">
          <label class="mutation-mode">
            Modo de edição
            <select v-model="mutation.mode" :disabled="mutationBusy || mustReload" required>
              <option value="" disabled>Selecione um modo</option>
              <option value="partial">Atualização parcial</option>
              <option value="replace">Substituição completa</option>
            </select>
          </label>
          <p v-if="mutation.mode === 'partial'" class="explorer-note">Os campos omitidos serão preservados, inclusive em mapas.</p>
          <p v-if="mutation.mode === 'replace'" class="explorer-note failure">Todos os campos omitidos serão removidos.</p>
          <DocumentEditor v-if="active" v-model:text="mutation.json" editable :locked="mutationBusy || mustReload"
            aria-label="Editar documento em FireGo Extended JSON" />
        </template>
        <p v-else class="explorer-note">O documento selecionado será excluído. As subcoleções serão preservadas.</p>
        <p v-if="mutationResult" class="explorer-note failure" role="status">{{ mutationResult.message }}</p>
        <div class="mt-3 flex flex-wrap gap-2">
          <button v-if="mustReload" class="secondary" type="button" @click="reloadMutation">Descartar e reler documento</button>
          <button v-else type="submit" :disabled="mutationBusy || !session.writeEnabled || (mutation.kind === 'update' && !mutation.mode)">
            {{ mutation.kind === 'update' ? 'Salvar alterações' : 'Confirmar exclusão' }}
          </button>
          <button v-if="!mustReload" class="secondary" type="button" :disabled="mutationBusy" @click="closeMutation">Cancelar</button>
          <p v-if="mutationBusy" class="explorer-note" role="status">Aguardando o Firestore…</p>
        </div>
      </form>
    </section>
    <template v-else>
      <nav class="explorer-crumbs" aria-label="Caminho no Firestore">
        <button class="secondary" type="button" @click="collection = ''; pageRequest++; clearDocument()">Raiz</button>
        <button v-if="session.writeEnabled" type="button" @click="startDraft">Novo documento</button>
        <button v-if="session.writeEnabled" type="button" @click="startBatch(collection)">Novo lote</button>
        <template v-for="crumb in breadcrumbs" :key="crumb.path">
          <span aria-hidden="true">/</span>
          <button class="secondary" type="button" :title="crumb.path" @click="goCrumb(crumb.path, crumb.document)">{{ crumb.label }}</button>
        </template>
      </nav>
      <div class="explorer-grid">
        <section class="connection-card explorer-tree">
          <div class="explorer-section-title">
            <h2>Coleções</h2>
            <button class="secondary" type="button" :disabled="hierarchy['']?.busy" @click="loadBranch('')">Atualizar</button>
          </div>
          <ul class="explorer-rows">
            <li v-for="row in tree" :key="row.kind + ':' + row.path" :style="{ paddingLeft: (row.depth * 12) + 'px' }">
              <button v-if="row.kind === 'collection'" class="explorer-row" type="button" :aria-current="row.path === collection ? 'true' : undefined" :title="row.path" @click="selectCollection(row.path)">
                {{ row.label }}
              </button>
              <div v-else-if="row.kind === 'parent'" class="explorer-parent">
                <span :title="row.path">{{ row.label }}</span>
                <button class="secondary" type="button" :disabled="hierarchy[row.path]?.busy" :aria-label="'Atualizar subcoleções de ' + row.label" @click="loadBranch(row.path)">↻</button>
              </div>
              <template v-else>
                <p v-if="hierarchy[row.path].busy" class="explorer-note">Carregando coleções…</p>
                <p v-if="hierarchy[row.path].error" class="explorer-note failure" role="status">{{ hierarchy[row.path].error }}</p>
                <p v-else-if="hierarchy[row.path].loaded && !hierarchy[row.path].items.length" class="explorer-note">Sem coleções.</p>
                <button v-if="hierarchy[row.path].cursor" class="secondary" type="button" :disabled="hierarchy[row.path].busy" @click="loadBranch(row.path, true)">Carregar mais</button>
              </template>
            </li>
          </ul>
        </section>
        <section class="connection-card explorer-documents">
          <div class="explorer-section-title">
            <h2>Documentos</h2>
            <button v-if="collection" class="secondary" type="button" @click="refreshPage">Atualizar</button>
          </div>
          <p v-if="!collection" class="explorer-note">Selecione uma coleção.</p>
          <template v-else>
            <QueryControls :key="collection" v-model="queryDraft" :applied="!!appliedQuery"
              @find="id => openDocument(collection + '/' + id, id)" @apply="applyQuery" @clear="clearQuery" />
            <form class="explorer-parent-form" @submit.prevent="openKnownParent">
              <label for="parent-id">Abrir subcoleções por ID</label>
              <div class="flex gap-2">
                <input id="parent-id" v-model="parentID" placeholder="ID do pai">
                <button class="secondary" type="submit">Abrir</button>
              </div>
              <p v-if="parentError" class="explorer-note failure" role="status">{{ parentError }}</p>
            </form>
            <div class="explorer-pagination">
              <button class="secondary" type="button" :disabled="pageBusy || pageIndex === 0" @click="loadPage(pageIndex - 1)">Anterior</button>
              <span>Página {{ pageIndex + 1 }}</span>
              <button class="secondary" type="button" :disabled="pageBusy || !nextCursor" @click="nextPage">Próxima</button>
            </div>
            <p v-if="pageBusy" class="explorer-note" role="status">Carregando documentos…</p>
            <p v-else-if="pageError" class="explorer-note failure" role="status">{{ pageError }}</p>
            <p v-else-if="!page.length" class="explorer-note">{{ pageIndex ? 'Fim dos resultados.' : appliedQuery ? 'Nenhum documento corresponde à consulta.' : 'Nenhum documento nesta coleção.' }}</p>
            <ul v-else class="explorer-rows">
              <li v-for="item in page" :key="item.path">
                <button class="explorer-row" type="button" :title="item.path" :aria-current="item.path === selected ? 'true' : undefined" @click="openDocument(item.path)">{{ item.id }}</button>
              </li>
            </ul>
          </template>
        </section>
        <section class="connection-card explorer-content">
          <div class="explorer-section-title">
            <h2>FireGo Extended JSON</h2>
            <button v-if="selected" class="secondary" type="button" @click="openDocument(selected)">Reler documento</button>
          </div>
          <p v-if="!selected" class="explorer-note" :class="{ failure: documentError }" role="status">
            {{ documentError || 'Abra um documento para ver seu conteúdo.' }}
          </p>
          <template v-else>
            <p class="explorer-path">{{ selected }}</p>
            <div class="mb-3 flex flex-wrap gap-2">
              <button class="secondary" type="button" @click="showChildren(selected)">Subcoleções</button>
              <button v-if="document?.json" class="secondary" type="button" @click="formatCurrent">Formatar JSON</button>
              <button v-if="session.writeEnabled && document?.json" class="secondary" type="button" @click="startMutation('update')">Editar</button>
              <button v-if="session.writeEnabled && document?.version" class="secondary" type="button" @click="startMutation('delete')">Excluir</button>
            </div>
            <p v-if="formatted" class="explorer-note success" role="status">JSON formatado.</p>
            <p v-if="documentBusy" class="explorer-note" role="status">Lendo documento…</p>
            <p v-else-if="documentError" class="explorer-note failure" role="status">{{ documentError }}</p>
            <DocumentEditor v-else-if="document && active" :key="document.path" :text="documentText" />
          </template>
        </section>
      </div>
    </template>
  </main>
</template>
