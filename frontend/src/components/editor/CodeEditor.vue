<script setup>
import { ref, shallowRef } from 'vue'
import { useExecutionStore } from '../../stores/execution'
import MonacoEditor from 'monaco-editor-vue3'

const executionStore = useExecutionStore()

const MONACO_EDITOR_OPTIONS = {
  automaticLayout: true,
  formatOnType: true,
  formatOnPaste: true,
  minimap: { enabled: false },
  fontSize: 14,
  lineNumbers: 'on',
  scrollBeyondLastLine: false,
  wordWrap: 'off',
  tabSize: 4,
  insertSpaces: true,
  theme: 'vs-dark',
}

const code = ref(executionStore.code || `import "fmt"

fmt.Println("Hello, GoForward!")
fmt.Println("It works!")`)

const editorRef = shallowRef()

const handleMount = (editor) => {
  editorRef.value = editor

  // Add keyboard shortcut for execution
  editor.addCommand(editor.KeyMod.CtrlCmd | editor.KeyCode.Enter, () => {
    executeCode()
  })
}

const handleChange = (value) => {
  code.value = value
  executionStore.setCode(value)
}

const executeCode = () => {
  executionStore.setCode(code.value)
  executionStore.executeCode()
}

const clearEditor = () => {
  code.value = ''
  executionStore.setCode('')
}
</script>

<template>
  <div class="editor-wrapper">
    <div class="editor-toolbar">
      <div class="toolbar-left">
        <button @click="executeCode" :disabled="executionStore.isExecuting" class="btn-primary">
          {{ executionStore.isExecuting ? 'Running...' : 'Run (⌘+Enter)' }}
        </button>
        <button @click="clearEditor" class="btn-secondary">Clear</button>
        <span class="info-text">Cmd/Ctrl+Enter to run</span>
      </div>
      <div class="toolbar-right">
        <span v-if="executionStore.context" class="context-info">
          Context Active
        </span>
      </div>
    </div>
    <div class="editor-container">
      <MonacoEditor
        v-model:value="code"
        language="go"
        :options="MONACO_EDITOR_OPTIONS"
        @mount="handleMount"
        @change="handleChange"
        style="height: 100%; width: 100%"
      />
    </div>
  </div>
</template>

<style scoped>
.editor-wrapper {
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 100%;
  background: #1e1e1e;
}

.editor-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  background: #2d2d30;
  border-bottom: 1px solid #3e3e42;
  flex-shrink: 0;
}

.toolbar-left {
  display: flex;
  gap: 8px;
  align-items: center;
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.info-text {
  font-size: 11px;
  color: #858585;
}

.context-info {
  font-size: 12px;
  color: #4ec9b0;
  padding: 4px 8px;
  background: rgba(78, 201, 176, 0.1);
  border-radius: 4px;
}

.editor-container {
  flex: 1;
  width: 100%;
  min-height: 0;
  overflow: hidden;
  position: relative;
}
</style>
