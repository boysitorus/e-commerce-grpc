package utils

import (
	"context"
	"google.golang.org/grpc/metadata"
	"strings"
)

func ParseTokenFromContext(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", UnauthenticatedResponse()
	}

	bearerToken, ok := md["authorization"]
	if !ok {
		return "", UnauthenticatedResponse()
	}

	if len(bearerToken) == 0 {
		return "", UnauthenticatedResponse("Unauthenticated")
	}

	tokenSplit := strings.Split(bearerToken[0], " ")
	if len(tokenSplit) != 2 {
		return "", UnauthenticatedResponse("Invalid Token")
	}

	if tokenSplit[0] != "Bearer" {
		return "", UnauthenticatedResponse("Invalid Token")
	}

	jwtToken := tokenSplit[1]

	return jwtToken, nil
}
