package main

import (
	"context"
	db "grpc-prod/db"
	"grpc-prod/interceptors"
	pb "grpc-prod/proto/gen"
	"grpc-prod/services"
	"log"
	"net"
	"time"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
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


	limiterConfig := interceptors.RateLimiterConfig{Limit: 4, Window: time.Second * 10}

	rateLimiter := interceptors.NewFixedWindowRateLimiter(limiterConfig)

	execsCollection := mongoClient.Database("db").Collection("execs")
	studentsCollection := mongoClient.Database("db").Collection("students")
	teachersCollection := mongoClient.Database("db").Collection("teachers")

 	teachersService := services.NewTeacherService(teachersCollection, studentsCollection)

	studentsService := services.NewStudentsService(studentsCollection)

	execsService := services.NewExecsService(execsCollection)

	s := grpc.NewServer(grpc.ChainUnaryInterceptor(interceptors.AuthInterceptor, interceptors.RateLimitInterceptor(rateLimiter)))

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