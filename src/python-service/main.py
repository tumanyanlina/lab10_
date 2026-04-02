import asyncio
import signal
import uvicorn
from fastapi import FastAPI

app = FastAPI(title="Python Service", version="1.0")

shutdown_event = asyncio.Event()


def signal_handler(sig, frame):
    """Обработчик сигналов SIGINT и SIGTERM"""
    print(f"\nReceived signal {sig}, starting graceful shutdown...")
    shutdown_event.set()

signal.signal(signal.SIGINT, signal_handler)
signal.signal(signal.SIGTERM, signal_handler)


@app.get("/hello")
async def hello():
    """Простой эндпоинт для проверки работы сервера"""
    return {"message": "Hello from Python"}


@app.on_event("startup")
async def startup_event():
    print("Python server started on http://127.0.0.1:8000")
    print("Press Ctrl+C to stop")


@app.on_event("shutdown")
async def shutdown_event_handler():
    print("Graceful shutdown completed")


if __name__ == "__main__":
    config = uvicorn.Config(
        app,
        host="127.0.0.1",
        port=8000,
        log_level="info"
    )
    server = uvicorn.Server(config)

    loop = asyncio.new_event_loop()
    asyncio.set_event_loop(loop)

    server_task = loop.create_task(server.serve())

    try:
        loop.run_until_complete(shutdown_event.wait())
        print("Shutdown signal received, stopping server...")
    finally:
        server.should_exit = True
        loop.run_until_complete(server_task)
        loop.close()
        print("Server stopped")