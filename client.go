package main

import (
	"context"
	"fmt"
	"log"

	"servergo/invoicer"

	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Could not connect: %v", err)
	}
	defer conn.Close()

	client := invoicer.NewAuthServiceClient(conn)

	// Register
	res, _ := client.Register(context.Background(), &invoicer.RegisterRequest{
		Email:    "user@example.com",
		Password: "1234",
	})
	fmt.Println(res.Message)

	// Login
	login, _ := client.Login(context.Background(), &invoicer.LoginRequest{
		Email:    "user@example.com",
		Password: "1234",
	})
	fmt.Println(login.Message)
}
