package main

import (
	"context"
	"log"
	"time"

	pb "github.com/mahimtalukder/grpc-with-golang/proto"
)

func callSayHello(client pb.GreetServiceClient){
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	res, err := client.SayHello(ctx, &pb.NoParam{})
	if err != nil {
		log.Fatalf("could not greet. %v", err)
	}
	log.Printf("%s", res.Message)
}