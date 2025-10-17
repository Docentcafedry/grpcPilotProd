package interceptors

import (
	"context"
	"log"
	"strings"
	"grpc-prod/utils"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func AuthInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	md, ok:= metadata.FromIncomingContext(ctx)

	if info.FullMethod == "/main.Execs/Login" {
		return handler(ctx, req)
	} 

	if !ok {
		log.Println("missing data from request")
		return nil, status.Error(codes.Unauthenticated, "missing data from request")
	}

	authHeader := md["authorization"]

	if len(authHeader) == 0 {
		log.Println("missing data from request")
		return nil, status.Error(codes.Unauthenticated, "missing data from request")
	}


	token := strings.Split(authHeader[0], " ")[1]

	_, err := utils.VerifyToken(token)

	if err != nil {
		log.Printf("Bad credentials: %v", err)
		return nil, status.Errorf(codes.Unauthenticated, "Bad credentials: %v", err)
	}

	return handler(ctx, req)
}