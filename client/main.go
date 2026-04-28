package main

import (
	"log"

	pb "github.com/mahimtalukder/grpc-with-golang/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	port = ":8080"
)

func main() {
	conn, err := grpc.NewClient("localhost"+port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewGreetServiceClient(conn)
	names := &pb.NamesList{
		Names: []string{"Akaid", "Oishi", "Mahim"},
	}

	//unary call
	//callSayHello(client)

	//Server Streaming
	//callSayHelloServerStream(client, names)

	//client Streaming
	//callSayHelloClientStream(client, names)

	//Bidirectional streaming
	callSayHelloBidirectionalStreaming(client, names)
}