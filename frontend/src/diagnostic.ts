import { ref } from 'vue'
import { TestEmulatorRead } from '../wailsjs/go/main/App'

export function useDiagnostic() {
  const loading = ref(false)
  const result = ref<Awaited<ReturnType<typeof TestEmulatorRead>>>()

  async function read() {
    if (loading.value) return
    loading.value = true
    result.value = undefined
    try {
      result.value = await TestEmulatorRead()
    } catch {
      result.value = {
        code: 'unexpected',
        message: 'Falha na comunicação com o aplicativo. Tente novamente.',
        status: ''
      }
    } finally {
      loading.value = false
    }
  }

  return { loading, result, read }
}
