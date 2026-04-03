import grpc
import hello_pb2
import hello_pb2_grpc
import requests

def call_grpc(name: str) -> str:
    with grpc.insecure_channel('localhost:50051') as channel:
        stub = hello_pb2_grpc.GreeterStub(channel)
        response = stub.SayHello(hello_pb2.HelloRequest(name=name))
        return response.message

def get_token(username: str) -> str:
    response = requests.post("http://localhost:8080/token", json={"username": username})
    response.raise_for_status()
    return response.json()["token"]

def call_protected(token: str) -> dict:
    headers = {"Authorization": f"Bearer {token}"}
    response = requests.get("http://localhost:8080/protected", headers=headers)
    response.raise_for_status()
    return response.json()

if __name__ == "__main__":
    token = get_token("lina")
    print(f"Получен токен: {token[:50]}...")
    result = call_protected(token)
    print(f"Защищённый эндпоинт: {result}")