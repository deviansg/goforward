import { defineStore } from 'pinia'
import { Execute, GetExecutionContext, ResetExecutionContext } from '../../wailsjs/go/main/App'

export const useExecutionStore = defineStore('execution', {
  state: () => ({
    code: '',
    currentResult: null,
    isExecuting: false,
    history: [],
    context: null,
    settings: {
      timeout: 30000,
      autoSave: true,
      theme: 'vs-dark'
    }
  }),

  actions: {
    async executeCode() {
      if (this.isExecuting) return

      this.isExecuting = true
      try {
        const result = await Execute({
          code: this.code,
          context: this.context,
          timeout: this.settings.timeout,
          dbConnections: {}
        })

        this.currentResult = result
        this.history.unshift({
          code: this.code,
          result,
          timestamp: new Date().toISOString()
        })

        // Keep only last 50 history items
        if (this.history.length > 50) {
          this.history = this.history.slice(0, 50)
        }

        // Update context
        if (result.context) {
          this.context = result.context
        }
      } catch (error) {
        this.currentResult = {
          output: '',
          error: error.message || 'Execution failed',
          executorType: 'error',
          duration: 0
        }
      } finally {
        this.isExecuting = false
      }
    },

    async refreshContext() {
      try {
        this.context = await GetExecutionContext()
      } catch (error) {
        console.error('Failed to get context:', error)
      }
    },

    async resetContext() {
      try {
        await ResetExecutionContext()
        this.context = null
        this.currentResult = null
      } catch (error) {
        console.error('Failed to reset context:', error)
      }
    },

    clearHistory() {
      this.history = []
    },

    setCode(code) {
      this.code = code
    },

    updateSettings(settings) {
      this.settings = { ...this.settings, ...settings }
    }
  },

  persist: {
    paths: ['settings', 'code']
  }
})
