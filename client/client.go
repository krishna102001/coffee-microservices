package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	pb "github.com/krishna102001/coffee-microservices/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:8080", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect the grpc server")
	}
	defer conn.Close()

	client := pb.NewCoffeeServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	defer cancel()

	menuStream, err := client.GetMenu(ctx, &pb.MenuRequest{})
	if err != nil {
		log.Fatalf("Failed to get the menus")
	}
	done := make(chan bool)

	go func() {
		for {
			resp, err := menuStream.Recv()
			if err == io.EOF {
				done <- true
				return
			}
			if err != nil {
				log.Fatalf("Error while recieving msg %v", err)
			}
			log.Printf("Recieved Item %s", resp)
		}
	}()
	<-done

	recipt, _ := client.PlaceOrder(ctx, &pb.Order{Items: []*pb.Item{&pb.Item{Id: "1", Name: "Black Coffee"}}})
	fmt.Printf("Order is Placed and Reciept Id is  %s", recipt)

	orderStatus, _ := client.GetOrderStatus(ctx, &pb.Reciept{Id: "cxhbsfds"})
	fmt.Printf("Order status is %s", orderStatus)
}
