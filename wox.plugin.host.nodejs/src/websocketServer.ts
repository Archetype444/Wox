import { WebSocketServer } from "ws"
import type { IncomingMessage } from "http"

// Only Wox's local native client may reach plugin control; web pages send Origin.
export function createPluginWebSocketServer(port: number): WebSocketServer {
  return new WebSocketServer({
    host: "127.0.0.1",
    port,
    verifyClient: (info: { req: IncomingMessage }) => info.req.headers.origin === undefined
  })
}
