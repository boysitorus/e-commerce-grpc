package grpcmiddleware

import (
	"context"
	"github.com/boysitorus/e-commerce-grpc/internal/entity"
	"github.com/boysitorus/e-commerce-grpc/internal/utils"
	gocache "github.com/patrickmn/go-cache"
	"google.golang.org/grpc"
	"log"
)

type JwtEntityContextKey string

var JwtEntityContextKeyValue JwtEntityContextKey = "JwtEntity"

type authMiddleware struct {
	cacheService *gocache.Cache
}

func (am *authMiddleware) Middleware(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {

	if info.FullMethod == "/auth.AuthService/Login" || info.FullMethod == "/auth.AuthService/Register" {
		log.Println(info.FullMethod)
		return handler(ctx, req)
	}

	// get token from metadata
	token, err := utils.ParseTokenFromContext(ctx)

	if err != nil {
		return nil, err
	}

	// check blacklist
	_, ok := am.cacheService.Get(token)
	if ok {
		return nil, utils.UnauthenticatedResponse("Invalid Token")
	}

	// parse token menjadi entity JwtClaims
	claims, err := entity.GetClaimsFromToken(token)

	if err != nil {
		return nil, err
	}

	// bind entity into context
	ctx = context.WithValue(ctx, "JwtEntity", claims)

	res, err := handler(ctx, req)

	return res, err

}

func NewAuthMiddleware(cacheService *gocache.Cache) *authMiddleware {
	return &authMiddleware{cacheService: cacheService}
}

func GetCurrentAuth(ctx context.Context) (string, error) {
	claimsFromContext := ctx.Value("JwtEntity")
	currentUser := claimsFromContext.(*entity.JwtClaims)
	return currentUser.Email, nil
}
