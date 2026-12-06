import importlib.util
from pathlib import Path
import unittest

import websockets


spec = importlib.util.spec_from_file_location(
    "websocket_server", Path(__file__).parents[1] / "src/wox_plugin_host/websocket_server.py"
)
transport = importlib.util.module_from_spec(spec)
spec.loader.exec_module(transport)


class WebsocketSecurityTests(unittest.IsolatedAsyncioTestCase):
    async def test_loopback_native_connection(self):
        async def echo(connection):
            await connection.send(await connection.recv())

        async with transport.create_plugin_websocket_server(echo, 0) as server:
            self.assertTrue(all(sock.getsockname()[0] == "127.0.0.1" for sock in server.sockets))
            port = server.sockets[0].getsockname()[1]
            async with websockets.connect(f"ws://127.0.0.1:{port}") as client:
                await client.send("native request")
                self.assertEqual(await client.recv(), "native request")

    async def test_browser_origin_rejected(self):
        async def unused(connection):
            self.fail("browser reached the plugin handler")

        async with transport.create_plugin_websocket_server(unused, 0) as server:
            port = server.sockets[0].getsockname()[1]
            with self.assertRaises(websockets.exceptions.InvalidStatus) as caught:
                async with websockets.connect(f"ws://127.0.0.1:{port}", origin="https://example.com"):
                    self.fail("browser connected")
            self.assertEqual(caught.exception.response.status_code, 403)


if __name__ == "__main__":
    unittest.main()
