import asyncio
import signal
from contextlib import asynccontextmanager
import uvicorn
from fastapi import FastAPI
from grpc_client import call_grpc, get_token, call_protected

shutdown_event = asyncio.Event()


def signal_handler(sig, frame):
    print(f"\nReceived signal {sig}, starting graceful shutdown...")
    shutdown_event.set()


signal.signal(signal.SIGINT, signal_handler)
signal.signal(signal.SIGTERM, signal_handler)


@asynccontextmanager
async def lifespan(app: FastAPI):
    print("Python server started on http://127.0.0.1:8000")
    print("Press Ctrl+C to stop")
    yield
    print("Graceful shutdown completed")


app = FastAPI(title="Python Service", version="1.0", lifespan=lifespan)


@app.get("/hello")
async def hello():
    return {"message": "Hello from Python"}


@app.get("/grpc/{name}")
async def grpc_hello(name: str):
    try:
        message = call_grpc(name)
        return {"status": "success", "message": message}
    except Exception as e:
        return {"status": "error", "error": str(e)}


@app.get("/get-token/{username}")
async def get_token_endpoint(username: str):
    try:
        token = get_token(username)
        return {"status": "success", "token": token}
    except Exception as e:
        return {"status": "error", "error": str(e)}


@app.get("/call-protected")
async def call_protected_endpoint(token: str):
    try:
        result = call_protected(token)
        return {"status": "success", "data": result}
    except Exception as e:
        return {"status": "error", "error": str(e)}


if __name__ == "__main__":
    config = uvicorn.Config(app, host="127.0.0.1", port=8000, log_level="info")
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