package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"sync"

	"encoding/csv"
	"servergo/invoicer"

	"google.golang.org/grpc"
)

type server struct {
	invoicer.UnimplementedAuthServiceServer
	mu    sync.Mutex
	users map[string]string
}

const path string = "Pathto/data.csv"

func (s *server) Register(ctx context.Context, req *invoicer.RegisterRequest) (*invoicer.RegisterResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[req.Email]; exists {
		return &invoicer.RegisterResponse{Message: "User already exists"}, nil
	}
	file, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	w := csv.NewWriter(file)
	w.Write([]string{req.Email, req.Password})
	w.Flush()
	defer file.Close()
	s.users[req.Email] = req.Password
	return &invoicer.RegisterResponse{Message: "Registration successful!"}, nil
}

func (s *server) Login(ctx context.Context, req *invoicer.LoginRequest) (*invoicer.LoginResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	pass, ok := s.users[req.Email]
	if !ok {
		return &invoicer.LoginResponse{Message: "User not found"}, nil
	}
	if pass != req.Password {
		return &invoicer.LoginResponse{Message: "Incorrect password"}, nil
	}

	return &invoicer.LoginResponse{Message: fmt.Sprintf("Welcome, %s!", req.Email)}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	invoicer.RegisterAuthServiceServer(s, &server{users: make(map[string]string)})

	log.Println("AuthService running on port 50051...")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
