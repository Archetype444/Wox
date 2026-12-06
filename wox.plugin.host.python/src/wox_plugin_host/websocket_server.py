import websockets


def create_plugin_websocket_server(handler, port: int):
    """Keep plugin control on loopback and reject browser-origin connections."""
    return websockets.serve(handler, "127.0.0.1", port, origins=[None])
