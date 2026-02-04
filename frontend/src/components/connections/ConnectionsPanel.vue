<script setup>
import { ref } from 'vue'
import { useConnectionsStore } from '../../stores/connections'

const connectionsStore = useConnectionsStore()
const activeTab = ref('database')
const showConnectionForm = ref(false)

// Database connection form
const dbForm = ref({
  name: '',
  type: 'postgres',
  host: 'localhost',
  port: 5432,
  database: '',
  username: '',
  password: '',
  sslMode: 'disable'
})

// SSH connection form
const sshForm = ref({
  host: '',
  port: 22,
  username: '',
  password: '',
  privateKey: ''
})

const connectDatabase = async () => {
  const result = await connectionsStore.connectDatabase(dbForm.value)
  if (result.success) {
    showConnectionForm.value = false
    resetDbForm()
  } else {
    alert('Connection failed: ' + result.error)
  }
}

const disconnectDatabase = async (name) => {
  await connectionsStore.disconnectDatabase(name)
}

const connectSSH = async () => {
  const result = await connectionsStore.connectSSH(sshForm.value)
  if (result.success) {
    showConnectionForm.value = false
    resetSshForm()
  } else {
    alert('Connection failed: ' + result.error)
  }
}

const disconnectSSH = async () => {
  await connectionsStore.disconnectSSH()
}

const resetDbForm = () => {
  dbForm.value = {
    name: '',
    type: 'postgres',
    host: 'localhost',
    port: 5432,
    database: '',
    username: '',
    password: '',
    sslMode: 'disable'
  }
}

const resetSshForm = () => {
  sshForm.value = {
    host: '',
    port: 22,
    username: '',
    password: '',
    privateKey: ''
  }
}

const updatePort = () => {
  if (dbForm.value.type === 'postgres') {
    dbForm.value.port = 5432
  } else if (dbForm.value.type === 'mysql') {
    dbForm.value.port = 3306
  }
}
</script>

<template>
  <div class="connections-wrapper">
    <div class="connections-header">
      <h3>Connections</h3>
      <button @click="showConnectionForm = !showConnectionForm" class="btn-secondary">
        {{ showConnectionForm ? 'Cancel' : 'New Connection' }}
      </button>
    </div>

    <div class="connections-tabs">
      <button
        @click="activeTab = 'database'"
        :class="{ active: activeTab === 'database' }"
        class="tab-button"
      >
        Database
      </button>
      <button
        @click="activeTab = 'ssh'"
        :class="{ active: activeTab === 'ssh' }"
        class="tab-button"
      >
        SSH
      </button>
    </div>

    <div class="connections-content">
      <!-- New Connection Form -->
      <div v-if="showConnectionForm" class="connection-form">
        <!-- Database Form -->
        <div v-if="activeTab === 'database'">
          <h4>New Database Connection</h4>
          <div class="form-group">
            <label>Name</label>
            <input v-model="dbForm.name" type="text" placeholder="my-database" />
          </div>
          <div class="form-group">
            <label>Type</label>
            <select v-model="dbForm.type" @change="updatePort">
              <option value="postgres">PostgreSQL</option>
              <option value="mysql">MySQL</option>
              <option value="sqlite">SQLite</option>
            </select>
          </div>
          <div v-if="dbForm.type !== 'sqlite'" class="form-row">
            <div class="form-group">
              <label>Host</label>
              <input v-model="dbForm.host" type="text" placeholder="localhost" />
            </div>
            <div class="form-group">
              <label>Port</label>
              <input v-model.number="dbForm.port" type="number" />
            </div>
          </div>
          <div class="form-group">
            <label>Database</label>
            <input v-model="dbForm.database" type="text" placeholder="database_name" />
          </div>
          <div v-if="dbForm.type !== 'sqlite'" class="form-group">
            <label>Username</label>
            <input v-model="dbForm.username" type="text" placeholder="username" />
          </div>
          <div v-if="dbForm.type !== 'sqlite'" class="form-group">
            <label>Password</label>
            <input v-model="dbForm.password" type="password" placeholder="password" />
          </div>
          <button @click="connectDatabase" class="btn-primary">Connect</button>
        </div>

        <!-- SSH Form -->
        <div v-else-if="activeTab === 'ssh'">
          <h4>New SSH Connection</h4>
          <div class="form-row">
            <div class="form-group">
              <label>Host</label>
              <input v-model="sshForm.host" type="text" placeholder="example.com" />
            </div>
            <div class="form-group">
              <label>Port</label>
              <input v-model.number="sshForm.port" type="number" />
            </div>
          </div>
          <div class="form-group">
            <label>Username</label>
            <input v-model="sshForm.username" type="text" placeholder="username" />
          </div>
          <div class="form-group">
            <label>Password</label>
            <input v-model="sshForm.password" type="password" placeholder="password" />
          </div>
          <button @click="connectSSH" class="btn-primary">Connect</button>
        </div>
      </div>

      <!-- Active Connections List -->
      <div v-else class="connections-list">
        <!-- Database Connections -->
        <div v-if="activeTab === 'database'">
          <div v-if="connectionsStore.databaseConnections.length === 0" class="empty-state">
            <p>No database connections</p>
          </div>
          <div v-else>
            <div
              v-for="conn in connectionsStore.databaseConnections"
              :key="conn.name"
              class="connection-item"
            >
              <div class="connection-info">
                <div class="connection-name">{{ conn.name }}</div>
                <div class="connection-type">{{ conn.type }}</div>
              </div>
              <div class="connection-status">
                <span :class="{ connected: conn.connected, disconnected: !conn.connected }">
                  {{ conn.connected ? '●' : '○' }}
                </span>
                <button @click="disconnectDatabase(conn.name)" class="btn-danger-small">
                  Disconnect
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- SSH Connection -->
        <div v-else-if="activeTab === 'ssh'">
          <div v-if="!connectionsStore.sshConnection" class="empty-state">
            <p>No SSH connection</p>
          </div>
          <div v-else class="connection-item">
            <div class="connection-info">
              <div class="connection-name">
                {{ connectionsStore.sshConnection.username }}@{{ connectionsStore.sshConnection.host }}
              </div>
              <div class="connection-type">Port {{ connectionsStore.sshConnection.port }}</div>
            </div>
            <div class="connection-status">
              <span class="connected">●</span>
              <button @click="disconnectSSH" class="btn-danger-small">
                Disconnect
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.connections-wrapper {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: #252526;
}

.connections-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  background: #2d2d30;
  border-bottom: 1px solid #3e3e42;
}

.connections-header h3 {
  font-size: 14px;
  font-weight: 600;
  color: #ffffff;
}

.connections-tabs {
  display: flex;
  background: #2d2d30;
  border-bottom: 1px solid #3e3e42;
}

.tab-button {
  flex: 1;
  padding: 10px;
  background: transparent;
  border: none;
  color: #858585;
  cursor: pointer;
  font-size: 13px;
  border-bottom: 2px solid transparent;
}

.tab-button:hover {
  color: #d4d4d4;
}

.tab-button.active {
  color: #ffffff;
  border-bottom-color: #0e639c;
}

.connections-content {
  flex: 1;
  overflow: auto;
  padding: 15px;
}

.connection-form h4 {
  font-size: 14px;
  margin-bottom: 15px;
  color: #ffffff;
}

.form-group {
  margin-bottom: 12px;
}

.form-row {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 10px;
}

.form-group label {
  display: block;
  font-size: 12px;
  color: #858585;
  margin-bottom: 4px;
}

.form-group input,
.form-group select {
  width: 100%;
  padding: 6px 8px;
  background: #3c3c3c;
  border: 1px solid #555;
  color: #d4d4d4;
  border-radius: 4px;
  font-size: 13px;
}

.form-group input:focus,
.form-group select:focus {
  outline: none;
  border-color: #0e639c;
}

.connections-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.connection-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  background: #2d2d30;
  border-radius: 4px;
  border: 1px solid #3e3e42;
}

.connection-info {
  flex: 1;
}

.connection-name {
  font-size: 14px;
  font-weight: 500;
  color: #d4d4d4;
  margin-bottom: 4px;
}

.connection-type {
  font-size: 12px;
  color: #858585;
}

.connection-status {
  display: flex;
  align-items: center;
  gap: 10px;
}

.connected {
  color: #4ec9b0;
}

.disconnected {
  color: #858585;
}

.btn-danger-small {
  padding: 4px 8px;
  background: rgba(244, 71, 71, 0.2);
  color: #f48771;
  border: 1px solid rgba(244, 71, 71, 0.3);
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
}

.btn-danger-small:hover {
  background: rgba(244, 71, 71, 0.3);
}

.empty-state {
  text-align: center;
  color: #858585;
  font-size: 13px;
  padding: 20px;
}
</style>
