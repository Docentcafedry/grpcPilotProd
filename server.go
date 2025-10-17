package main

import (
	"context"
	db "grpc-prod/db"
	pb "grpc-prod/proto/gen"
	"grpc-prod/services"
	"grpc-prod/interceptors"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"github.com/joho/godotenv"
)




func main() {
	errEnv := godotenv.Load()
	if errEnv != nil {
		log.Fatalf("Error occured while loading .env file")
	}

	mongoClient := db.ConnectToMongoDB("mongodb://localhost:27017")

	defer mongoClient.Disconnect(context.TODO())
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal("Error while creating listener", err)
	}

	teachersCollection := mongoClient.Database("db").Collection("teachers")
 	teachersService := services.NewTeacherService(teachersCollection)

	studentsCollection := mongoClient.Database("db").Collection("students")
	studentsService := services.NewStudentsService(studentsCollection)

	execsCollection := mongoClient.Database("db").Collection("execs")
	execsService := services.NewExecsService(execsCollection)

	s := grpc.NewServer(grpc.UnaryInterceptor(interceptors.AuthInterceptor))

	pb.RegisterTeachersServer(s, teachersService)
	pb.RegisterStudentsServer(s, studentsService)
	pb.RegisterExecsServer(s, execsService)


	reflection.Register(s)

	log.Print("Server is running on port 50051")

	err = s.Serve(lis)

	if err != nil {
		log.Fatal("Error while starting server", err)
	}
}