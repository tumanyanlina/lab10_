import pytest
from pathlib import Path
import sys
from fastapi.testclient import TestClient
from main import app

sys.path.insert(0, str(Path(__file__).parent.parent))
client = TestClient(app)


def test_hello():
    """Проверка GET /hello"""
    response = client.get("/hello")
    assert response.status_code == 200
    assert response.json() == {"message": "Hello from Python"}


def test_grpc_hello():
    """Проверка GET /grpc/{name} - вызов Go gRPC"""
    response = client.get("/grpc/TestUser")
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "success"
    assert "Hello from Go gRPC" in data["message"]


def test_get_token():
    """Проверка GET /get-token/{username} - получение JWT токена"""
    response = client.get("/get-token/testuser")
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "success"
    assert "token" in data
    assert len(data["token"]) > 0


def test_call_protected_invalid_token():
    """Проверка GET /call-protected с невалидным токеном"""
    response = client.get("/call-protected", params={"token": "invalid_token"})
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "error"


def test_call_protected_valid_token():
    """Проверка GET /call-protected с валидным токеном"""
    token_response = client.get("/get-token/lina")
    token = token_response.json()["token"]

    response = client.get("/call-protected", params={"token": token})
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "success"
    assert "Welcome to protected area" in data["data"]["message"]
    assert data["data"]["user"] == "lina"