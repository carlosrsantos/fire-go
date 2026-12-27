<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref, watch } from 'vue'
import * as monaco from 'monaco-editor/editor/editor.api.js'
import 'monaco-editor/language/json/monaco.contribution.js'
import EditorWorker from 'monaco-editor/editor/editor.worker.js?worker'
import JsonWorker from 'monaco-editor/language/json/json.worker.js?worker'

const props = defineProps<{ text: string; editable?: boolean; locked?: boolean; ariaLabel?: string }>()
const emit = defineEmits<{ 'update:text': [value: string] }>()
const host = ref<HTMLDivElement>()
let editor: monaco.editor.IStandaloneCodeEditor | undefined
let model: monaco.editor.ITextModel | undefined

self.MonacoEnvironment = {
  getWorker(_moduleId, label) {
    return label === 'json' ? new JsonWorker() : new EditorWorker()
  }
}

onMounted(() => {
  if (!host.value) return
  model = monaco.editor.createModel(props.text, 'json')
  editor = monaco.editor.create(host.value, {
    model, readOnly: !props.editable || props.locked, domReadOnly: !props.editable || props.locked, automaticLayout: true,
    ariaLabel: props.ariaLabel ?? (props.editable ? 'Novo documento em FireGo Extended JSON' : 'Documento FireGo Extended JSON em modo de leitura'),
    minimap: { enabled: false }, wordWrap: 'on',
    scrollBeyondLastLine: false, padding: { top: 12, bottom: 12 }, fontSize: 14,
    contextmenu: false
  })
  editor.onDidChangeModelContent(() => {
    const text = model?.getValue()
    if (props.editable && text !== undefined && text !== props.text) emit('update:text', text)
  })
})
watch(() => props.text, value => {
  if (model?.getValue() !== value) model?.setValue(value)
})
watch(() => !props.editable || !!props.locked, readOnly => {
  editor?.updateOptions({ readOnly, domReadOnly: readOnly })
})
onBeforeUnmount(() => {
  editor?.dispose()
  model?.dispose()
})
</script>

<template>
  <div ref="host" class="document-editor"></div>
</template>
