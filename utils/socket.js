// Minimal client for the server's socket.io (Engine.IO 3). Current socket.io
// clients can't talk to it, and the ones that can depend on vulnerable packages.
export function connectSocket(origin, handlers) {
  const RECONNECT_MS = 5000
  let socket, pingTimer, reconnectTimer
  let closed = false

  function connect() {
    socket = new WebSocket(`${origin}/socket.io/?EIO=3&transport=websocket`)
    socket.onmessage = ({ data }) => {
      if (typeof data != "string") return
      if (data[0] === "0") {
        const { pingInterval } = JSON.parse(data.slice(1))
        clearInterval(pingTimer)
        pingTimer = setInterval(() => socket.send("2"), pingInterval)
      } else if (data.startsWith("42")) {
        const [event, payload] = JSON.parse(data.slice(2))
        handlers[event]?.(payload)
      }
    }
    socket.onclose = () => {
      clearInterval(pingTimer)
      if (!closed) reconnectTimer = setTimeout(connect, RECONNECT_MS)
    }
  }
  connect()

  return () => {
    closed = true
    clearInterval(pingTimer)
    clearTimeout(reconnectTimer)
    socket.close()
  }
}
