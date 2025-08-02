package grpcmiddleware

import (
	"context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
	"runtime/debug"
)

func ErrorMiddleware(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Println("Recovered in f", r)
			debug.PrintStack()
			err = status.Errorf(codes.Internal, "Internal Server Error: %v", r)
		}
	}()

	res, err := handler(ctx, req)

	if err != nil {
		log.Println("Error in handler", err)

		if st, ok := status.FromError(err); ok {
			if st.Code() == codes.Unauthenticated {
				return nil, err
			}
		}

		return nil, status.Errorf(codes.Internal, "Internal Server Error: %v", err)
	}
	return res, err
}
