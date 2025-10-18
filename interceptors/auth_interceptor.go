package interceptors

import (
	"context"
	"grpc-prod/utils"
	"log"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)


func AuthInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	if info.FullMethod == "/main.Execs/Login" || info.FullMethod == "/main.Execs/CreateExec" || info.FullMethod == "/main.Execs/ForgotPassword" {
		return handler(ctx, req)
	} 
	md, ok:= metadata.FromIncomingContext(ctx)

	if !ok {
		log.Println("missing data from request")
		return nil, status.Error(codes.Unauthenticated, "missing data from request")
	}

	authHeader := md["authorization"]

	if len(authHeader) == 0 {
		log.Println("missing data from request")
		return nil, status.Error(codes.Unauthenticated, "missing data from request")
	}


	token := strings.TrimSuffix(authHeader[0], " ")

	verifiedToken, err := utils.VerifyToken(token)

	if err != nil {
		log.Printf("Bad credentials: %v", err)
		return nil, status.Errorf(codes.Unauthenticated, "Bad credentials: %v", err)
	}
	claims := verifiedToken.Claims.(jwt.MapClaims)


	newCtx := context.WithValue(ctx, "jwt_context", claims)

	return handler(newCtx, req)
}