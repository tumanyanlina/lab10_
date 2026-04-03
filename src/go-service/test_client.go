package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pb "go-service/proto"
)

func main() {
	// Подключение к gRPC серверу
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("Не удалось подключиться: %v", err)
	}
	defer conn.Close()

	// Создаём клиент
	client := pb.NewGreeterClient(conn)

	// Таймаут на запрос
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Вызываем SayHello
	resp, err := client.SayHello(ctx, &pb.HelloRequest{Name: "Lina"})
	if err != nil {
		log.Fatalf("Ошибка вызова SayHello: %v", err)
	}

	log.Printf("Ответ от gRPC сервера: %s", resp.Message)
}