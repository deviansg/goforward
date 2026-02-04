import { defineStore } from 'pinia'
import {
  ConnectDatabase,
  DisconnectDatabase,
  ListDatabaseConnections,
  ConnectSSH,
  DisconnectSSH,
  ListSavedConnections
} from '../../wailsjs/go/main/App'

export const useConnectionsStore = defineStore('connections', {
  state: () => ({
    databaseConnections: [],
    sshConnection: null,
    savedConnections: []
  }),

  actions: {
    async connectDatabase(config) {
      try {
        await ConnectDatabase(config)
        await this.refreshDatabaseConnections()
        return { success: true }
      } catch (error) {
        return { success: false, error: error.message }
      }
    },

    async disconnectDatabase(name) {
      try {
        await DisconnectDatabase(name)
        await this.refreshDatabaseConnections()
        return { success: true }
      } catch (error) {
        return { success: false, error: error.message }
      }
    },

    async refreshDatabaseConnections() {
      try {
        this.databaseConnections = await ListDatabaseConnections()
      } catch (error) {
        console.error('Failed to list database connections:', error)
      }
    },

    async connectSSH(config) {
      try {
        await ConnectSSH(config)
        this.sshConnection = {
          host: config.host,
          port: config.port,
          username: config.username,
          connected: true
        }
        return { success: true }
      } catch (error) {
        return { success: false, error: error.message }
      }
    },

    async disconnectSSH() {
      try {
        await DisconnectSSH()
        this.sshConnection = null
        return { success: true }
      } catch (error) {
        return { success: false, error: error.message }
      }
    },

    async loadSavedConnections() {
      try {
        this.savedConnections = await ListSavedConnections()
      } catch (error) {
        console.error('Failed to load saved connections:', error)
      }
    }
  },

  persist: false
})
