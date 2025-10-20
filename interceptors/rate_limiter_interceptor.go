package interceptors

import (
	"context"
	"log"
	"net"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

type RateLimiterConfig struct {
	Limit  int
	Window time.Duration
}

type FixedWindowRateLimiter struct {
	config RateLimiterConfig
	mu sync.Mutex
	counts map[string]int
	windows map[string]time.Time
}


func NewFixedWindowRateLimiter(config RateLimiterConfig) *FixedWindowRateLimiter {
	return &FixedWindowRateLimiter{config: config, counts: make(map[string]int), windows: make(map[string]time.Time)}
}

func (rl *FixedWindowRateLimiter) Allow(indentifier string) bool {
	rl.mu.Lock()

	defer rl.mu.Unlock()

	now := time.Now()

	windowStarts, exist := rl.windows[indentifier]

	if !exist || now.Sub(windowStarts) >= rl.config.Window {
		rl.windows[indentifier] = now
		rl.counts[indentifier] = 1
		return true
	}

	if rl.counts[indentifier] < rl.config.Limit {
		rl.counts[indentifier] += 1
		return true

	}

	log.Printf("Resource exhausted for identifier: %s", indentifier)

	return false
}


func RateLimitInterceptor(limiter *FixedWindowRateLimiter) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Extract identifier (e.g., from metadata, IP address, or authenticated user ID)
		// For simplicity, we'll use a hardcoded "global" identifier here.
		// In a real application, you would get this from the request context.
		p, ok := peer.FromContext(ctx)

		if !ok {
			log.Println("Error while extracting peer from context")
			return nil, status.Error(codes.Internal, "Error while extracting peer from context")
		}

		tcpAddr, ok := p.Addr.(*net.TCPAddr)

		if !ok {
			log.Println("Error while extracting IP-address from perr")
			return nil, status.Error(codes.Internal, "Error while extracting IP-address from perr")
		}

		log.Printf("Received request from: %s", tcpAddr.IP.String())

		if !limiter.Allow(tcpAddr.IP.String()) {
			return nil, status.Errorf(codes.ResourceExhausted, "rate limit exceeded for %s", tcpAddr.IP.String())
		}

		return handler(ctx, req)
	}
}


