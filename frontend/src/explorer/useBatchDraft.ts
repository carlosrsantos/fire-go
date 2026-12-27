import { ref, watch } from 'vue'
import { CreateBatch, ValidateBatch } from '../../wailsjs/go/main/App'
import { main, type connection } from '../../wailsjs/go/models'
import { formatJSON } from './format'

export function useBatchDraft(
  state: { session?: connection.SessionView; active: boolean; connecting: boolean },
  estimate: (session: connection.SessionView) => void,
  notice: (result: main.BatchResult) => void
) {
  const batchDraft = ref<main.BatchInput>()
  const batchResult = ref<main.BatchResult>()
  const batchBusy = ref(false)
  let validated: { input: main.BatchInput; ids: string[] } | undefined

  watch(
    [() => batchDraft.value?.collection, () => batchDraft.value?.idMode, () => batchDraft.value?.json],
    () => {
      if (batchBusy.value) return
      batchResult.value = undefined
      validated = undefined
    },
    { flush: 'sync' }
  )

  function closeBatch() {
    batchDraft.value = undefined
    batchResult.value = undefined
    batchBusy.value = false
    validated = undefined
  }

  function startBatch(collection: string) {
    const session = state.session
    if (!session?.writeEnabled) return
    closeBatch()
    batchDraft.value = { sessionId: session.id, collection, idMode: '', json: '[]' }
  }

  function failure(input: main.BatchInput, session: connection.SessionView, uncertain: boolean): main.BatchResult {
    const known = validated?.input
    const ids = known && known.sessionId === input.sessionId && known.collection === input.collection &&
      known.idMode === input.idMode && known.json === input.json ? validated?.ids : undefined
    return main.BatchResult.createFrom({
      code: uncertain ? 'unknown_result' : 'unexpected',
      message: uncertain
        ? 'Resultado desconhecido. Confira o destino antes de fazer outra tentativa.'
        : 'Falha na comunicação com o aplicativo. Tente novamente.',
      projectId: session.projectId, databaseId: session.databaseId,
      path: input.collection, count: ids?.length ?? 0, ids
    })
  }

  async function validateBatch(format = false) {
    const current = batchDraft.value
    const session = state.session
    if (!current || !session || batchBusy.value || state.connecting) return
    const input = { ...current }
    batchBusy.value = true
    batchResult.value = undefined
    validated = undefined
    try {
      const result = await ValidateBatch(input)
      if (batchDraft.value !== current) return
      if (result.code === 'ok') {
        if (format) {
          current.json = formatJSON(input.json)
          result.message = 'JSON formatado. ' + result.message
        }
        if (result.ids) validated = { input: { ...current }, ids: result.ids }
      }
      batchResult.value = result
    } catch {
      if (batchDraft.value === current) batchResult.value = failure(input, session, false)
    } finally {
      if (batchDraft.value === current) batchBusy.value = false
    }
  }

  async function submitBatch() {
    const current = batchDraft.value
    const session = state.session
    if (!current || !session?.writeEnabled || current.sessionId !== session.id ||
        state.connecting || batchBusy.value || batchResult.value?.code === 'created') return
    const input = { ...current }
    const fallback = failure(input, session, true)
    batchBusy.value = true
    batchResult.value = undefined
    let result: main.BatchResult
    try {
      result = await CreateBatch(input)
    } catch {
      result = fallback
    }
    if (!result.projectId) {
      result.projectId = session.projectId
      result.databaseId = session.databaseId
    }
    if (result.code === 'unknown_result' && !result.ids) {
      result.message += ' Os IDs do lote estão indisponíveis.'
    }
    if (result.session) estimate(result.session)
    else if (result.code === 'unknown_result') estimate({ ...session, writeEstimateIncomplete: true })
    if (batchDraft.value === current) {
      batchResult.value = result
      batchBusy.value = false
    }
    if (!state.active || state.connecting || batchDraft.value !== current) notice(result)
  }

  return { batchDraft, batchResult, batchBusy, startBatch, closeBatch, validateBatch, submitBatch }
}
