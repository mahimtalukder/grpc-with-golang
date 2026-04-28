package main

import (
	"log"
	"time"

	pb "github.com/mahimtalukder/grpc-with-golang/proto"
)

func (s *helloServer) SayHelloServerStreaming(req *pb.NamesList, stream pb.GreetService_SayHelloServerStreamingServer) error {
	log.Printf("got request with names: %v", req.Names)
	for _, name := range req.Names{
		res := &pb.HelloResponse{
			Message: "Assalamualikum "+ name,
		}
		if err := stream.Send(res); err != nil {
			return err
		}
		time.Sleep(2 * time.Second)
	}
	return nil
}
