package interceptors

import (
	"context"
	"grpc-prod/utils"
	"log"
	"strings"

	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)


func AuthInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	if info.FullMethod == "/main.Execs/Login" || info.FullMethod == "/main.Execs/CreateExec" || info.FullMethod == "/main.Execs/ForgotPassword" || info.FullMethod == "/main.Execs/RefreshToken" {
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


	expirationTokenTime := claims["expirationTime"].(string)


	currentTime := time.Now()

	parsedExpireTokenTime, err := time.Parse("2006-01-02 15:04:05", expirationTokenTime)
	if err != nil {
		log.Println("Error parsing time:", err)
		return nil, status.Errorf(codes.Internal, "Error parsing time: %v", err)
	}

	if currentTime.After(parsedExpireTokenTime) {
		log.Println("JWT token expiration time expired!")
		return nil, status.Error(codes.Unauthenticated,"JWT token expiration time expired!" )
	}


	newCtx := context.WithValue(ctx, "jwt_context", claims)

	return handler(newCtx, req)
}