import {defineStore} from 'pinia'

export const useWebsocketStore = defineStore('websocket', {
  state: () => ({
    connection: null as WebSocket | null,
    connected: false,
    reconnectTimer: null as number | null
  }),
  getters: {
    isConnected(state) {
      return state.connection
    },
  },
  actions: {
    connect() {
      if (this.connection) return

      this.connection = new WebSocket("ws://localhost:8080/ws")
      this.connection.onopen = function() {
        console.log('connected to websocket')
      }
      this.connection.onmessage = function(event) {
        console.log('got message')
      }
      this.connection.onclose = function(event) {
        console.log('connection to websocket closed', {
          code: event.code,
          reason: event.reason,
          wasClean: event.wasClean
        })
      }
      this.connection.onerror = function(error) {
        console.err('websocket error:', error)
      }

      this.testMessage()
    },

    testMessage() {
      this.send({"type": "hi"})
    },

    send(obj) {
      if (!this.connection || this.connection.readyState !== WebSocket.OPEN) {
        console.warn("WS not ready")
        return
      }
      this.connection.send(JSON.stringify(obj))
    }
  }
})
