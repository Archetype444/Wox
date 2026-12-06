const { test } = require("node:test")
const assert = require("node:assert/strict")
const { once } = require("node:events")
const fs = require("node:fs")
const path = require("node:path")
const ts = require("typescript")
const { WebSocket } = require("ws")

const compiled = ts.transpileModule(fs.readFileSync(path.join(__dirname, "../src/websocketServer.ts"), "utf8"), {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 }
}).outputText
const loaded = { exports: {} }
new Function("require", "module", "exports", compiled)(require, loaded, loaded.exports)

test("plugin control is loopback-only and native clients still exchange messages", async () => {
  const server = loaded.exports.createPluginWebSocketServer(0)
  await once(server, "listening")
  assert.equal(server.address().address, "127.0.0.1")
  server.on("connection", socket => socket.on("message", data => socket.send(data)))
  const client = new WebSocket(`ws://127.0.0.1:${server.address().port}`)
  try {
    await once(client, "open")
    const message = once(client, "message")
    client.send("native request")
    assert.equal(String((await message)[0]), "native request")
  } finally {
    client.close()
    await new Promise(resolve => server.close(resolve))
  }
})

test("browser-origin connections cannot reach plugin control", async () => {
  const server = loaded.exports.createPluginWebSocketServer(0)
  await once(server, "listening")
  const client = new WebSocket(`ws://127.0.0.1:${server.address().port}`, { origin: "https://example.com" })
  try {
    const [error] = await once(client, "error")
    assert.match(error.message, /Unexpected server response: 401/)
    assert.equal(server.clients.size, 0)
  } finally {
    client.terminate()
    await new Promise(resolve => server.close(resolve))
  }
})
