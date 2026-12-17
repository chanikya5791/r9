package main

import (
	"context"
	"log"
	"net"
	"os"

	"example.com/shoplite/quote/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type quoteService struct {
	pb.UnimplementedQuoteServiceServer
}

func (quoteService) GetQuote(_ context.Context, request *pb.QuoteRequest) (*pb.QuoteResponse, error) {
	if request.GetQuantity() < 1 || request.GetQuantity() > 100 {
		return nil, status.Error(codes.InvalidArgument, "quantity must be 1 to 100")
	}
	switch request.GetSku() {
	case "sku-1", "sku-2":
		unit := int32(1299)
		if request.GetSku() == "sku-2" {
			unit = 2499
		}
		return &pb.QuoteResponse{Sku: request.GetSku(), Quantity: request.GetQuantity(), UnitPriceCents: unit, TotalCents: unit * request.GetQuantity(), Currency: "USD"}, nil
	default:
		return nil, status.Error(codes.NotFound, "unknown SKU")
	}
}

func main() {
	address := os.Getenv("QUOTE_ADDR")
	if address == "" {
		address = "127.0.0.1:50059"
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}
	server := grpc.NewServer()
	pb.RegisterQuoteServiceServer(server, quoteService{})
	reflection.Register(server)
	log.Print("quote listening on ", address)
	log.Fatal(server.Serve(listener))
}
