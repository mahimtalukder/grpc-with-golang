package main

import (
	"context"

	pb "github.com/mahimtalukder/grpc-with-golang/proto"
)

func (s *helloServer) SayHello(ctx context.Context, req *pb.NoParam) (*pb.HelloResponse, error){
	return &pb.HelloResponse{
		Message: "Assalamualikum",
	}, nil
}