<script setup>
import { ref, onMounted } from 'vue'
import { Splitpanes, Pane } from 'splitpanes'
import 'splitpanes/dist/splitpanes.css'
import CodeEditor from './components/editor/CodeEditor.vue'
import OutputPanel from './components/output/OutputPanel.vue'
import ConnectionsPanel from './components/connections/ConnectionsPanel.vue'
import { useExecutionStore } from './stores/execution'
import { useConnectionsStore } from './stores/connections'

const executionStore = useExecutionStore()
const connectionsStore = useConnectionsStore()
const showConnections = ref(false)

onMounted(() => {
  executionStore.refreshContext()
  connectionsStore.refreshDatabaseConnections()
  connectionsStore.loadSavedConnections()
})
</script>

<template>
  <div id="app">
    <div class="header">
      <h1>GoForward</h1>
      <div class="header-actions">
        <button @click="showConnections = !showConnections" class="btn-secondary">
          {{ showConnections ? 'Hide Connections' : 'Show Connections' }}
        </button>
        <button @click="executionStore.resetContext()" class="btn-secondary">
          Reset Context
        </button>
      </div>
    </div>

    <div class="main-content">
      <Splitpanes horizontal>
        <Pane :size="showConnections ? 70 : 100">
          <Splitpanes>
            <Pane :size="60">
              <CodeEditor />
            </Pane>
            <Pane :size="40">
              <OutputPanel />
            </Pane>
          </Splitpanes>
        </Pane>
        <Pane v-if="showConnections" :size="30">
          <ConnectionsPanel />
        </Pane>
      </Splitpanes>
    </div>
  </div>
</template>

<style>
html, body {
  margin: 0;
  padding: 0;
  width: 100%;
  height: 100%;
  overflow: hidden;
}

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

#app {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
  height: 100vh;
  width: 100vw;
  display: flex;
  flex-direction: column;
  background: #1e1e1e;
  color: #d4d4d4;
  overflow: hidden;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 20px;
  background: #2d2d30;
  border-bottom: 1px solid #3e3e42;
  flex-shrink: 0;
}

.header h1 {
  font-size: 20px;
  font-weight: 600;
  color: #ffffff;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.main-content {
  flex: 1;
  width: 100%;
  min-height: 0;
  overflow: hidden;
  position: relative;
}

.btn-primary {
  padding: 8px 16px;
  background: #0e639c;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
}

.btn-primary:hover {
  background: #1177bb;
}

.btn-primary:disabled {
  background: #3e3e42;
  cursor: not-allowed;
}

.btn-secondary {
  padding: 8px 16px;
  background: #3e3e42;
  color: #d4d4d4;
  border: 1px solid #555;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.btn-secondary:hover {
  background: #505050;
}

.splitpanes {
  background: #1e1e1e;
  height: 100%;
  width: 100%;
}

.splitpanes__pane {
  background: #1e1e1e;
  overflow: hidden;
}

.splitpanes__splitter {
  background: #2d2d30;
  position: relative;
  z-index: 1;
}

.splitpanes__splitter:hover {
  background: #3e3e42;
}

.splitpanes--vertical > .splitpanes__splitter {
  width: 4px;
  cursor: col-resize;
}

.splitpanes--horizontal > .splitpanes__splitter {
  height: 4px;
  cursor: row-resize;
}
</style>
