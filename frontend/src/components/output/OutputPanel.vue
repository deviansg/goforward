<script setup>
import { computed } from 'vue'
import { useExecutionStore } from '../../stores/execution'

const executionStore = useExecutionStore()

const result = computed(() => executionStore.currentResult)

const formatDuration = (ms) => {
  if (ms < 1000) return `${ms}ms`
  return `${(ms / 1000).toFixed(2)}s`
}

const outputLines = computed(() => {
  if (!result.value || !result.value.output) return []
  return result.value.output.split('\n')
})

const errorLines = computed(() => {
  if (!result.value || !result.value.error) return []
  return result.value.error.split('\n')
})
</script>

<template>
  <div class="output-wrapper">
    <div class="output-header">
      <div class="header-left">
        <h3>Output</h3>
        <span v-if="result" class="executor-badge" :class="result.executorType">
          {{ result.executorType }}
        </span>
      </div>
      <div class="header-right">
        <span v-if="result && result.duration" class="duration">
          {{ formatDuration(result.duration) }}
        </span>
      </div>
    </div>

    <div class="output-content">
      <div v-if="!result" class="empty-state">
        <p>Run your Go code to see output here</p>
      </div>

      <div v-else class="result-container">
        <div v-if="result.error" class="error-section">
          <div class="section-label">Error:</div>
          <pre class="error-output">{{ result.error }}</pre>
        </div>

        <div v-if="result.output" class="output-section">
          <div class="section-label">Output:</div>
          <pre class="stdout-output">{{ result.output }}</pre>
        </div>

        <div v-if="!result.error && !result.output" class="empty-result">
          <p>Execution completed with no output</p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.output-wrapper {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: #1e1e1e;
}

.output-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  background: #2d2d30;
  border-bottom: 1px solid #3e3e42;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.header-left h3 {
  font-size: 14px;
  font-weight: 600;
  color: #ffffff;
}

.executor-badge {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 4px;
  font-weight: 500;
  text-transform: uppercase;
}

.executor-badge.yaegi {
  background: rgba(78, 201, 176, 0.2);
  color: #4ec9b0;
}

.executor-badge.gorun {
  background: rgba(86, 156, 214, 0.2);
  color: #569cd6;
}

.executor-badge.error {
  background: rgba(244, 71, 71, 0.2);
  color: #f44747;
}

.duration {
  font-size: 12px;
  color: #858585;
}

.output-content {
  flex: 1;
  overflow: auto;
  padding: 15px;
}

.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #858585;
  font-size: 14px;
}

.result-container {
  font-family: 'Monaco', 'Menlo', 'Consolas', monospace;
  font-size: 13px;
}

.section-label {
  font-size: 12px;
  color: #858585;
  margin-bottom: 8px;
  text-transform: uppercase;
  font-weight: 600;
}

.error-section {
  margin-bottom: 20px;
}

.error-output {
  background: rgba(244, 71, 71, 0.1);
  border-left: 3px solid #f44747;
  padding: 12px;
  color: #f48771;
  white-space: pre-wrap;
  word-break: break-word;
  margin: 0;
}

.output-section {
  margin-bottom: 20px;
}

.stdout-output {
  background: #252526;
  border-left: 3px solid #4ec9b0;
  padding: 12px;
  color: #d4d4d4;
  white-space: pre-wrap;
  word-break: break-word;
  margin: 0;
}

.empty-result {
  color: #858585;
  font-size: 14px;
  font-style: italic;
}
</style>
