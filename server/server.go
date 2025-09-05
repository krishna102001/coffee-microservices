package main

import (
	"context"
	"log"
	"net"
	"os"
	"time"

	"github.com/joho/godotenv"
	pb "github.com/krishna102001/coffee-microservices/proto"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedCoffeeServiceServer
}

func (s *server) GetMenu(menuRequest *pb.MenuRequest, stream pb.CoffeeService_GetMenuServer) error {
	items := []*pb.Item{&pb.Item{Id: "1", Name: "Black Coffee"}, &pb.Item{Id: "2", Name: "Latte"}, &pb.Item{Id: "3", Name: "Sandwich"}, &pb.Item{Id: "4", Name: "Chowmein"}}

	for i, _ := range items {
		if err := stream.Send(&pb.Menu{Items: items[0 : i+1]}); err != nil {
			log.Panicf("Failed to send the menu request %v", err)
		}
		time.Sleep(5 * time.Second)
	}
	return nil
}

func (s *server) PlaceOrder(ctx context.Context, orderRequest *pb.Order) (*pb.Reciept, error) {
	return &pb.Reciept{
		Id: "kjasbfajkb2",
	}, nil
}

func (s *server) GetOrderStatus(ctx context.Context, recieptId *pb.Reciept) (*pb.OrderStatus, error) {
	return &pb.OrderStatus{
		OrderId: recieptId.Id,
		Status:  "IN PROGRESS",
	}, nil
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Failed to load the env file %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		log.Fatalf("Port is empty")
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to start the server %v", err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterCoffeeServiceServer(grpcServer, &server{})

	log.Printf("Server started at %v", lis.Addr())

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to server the grpc %v ", err)
	}
}
