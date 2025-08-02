package handler

import (
	"context"
	"github.com/boysitorus/e-commerce-grpc/internal/service"
	"github.com/boysitorus/e-commerce-grpc/internal/utils"
	"github.com/boysitorus/e-commerce-grpc/pb/auth"
)

type authHandler struct {
	auth.UnimplementedAuthServiceServer
	authService service.IAuthService
}

func (sh *authHandler) ChangePassword(ctx context.Context, req *auth.ChangePasswordRequest) (*auth.ChangePasswordResponse, error) {
	validationError, err := utils.CheckValidation(req)
	if err != nil {
		return nil, err
	}
	if validationError != nil {
		return &auth.ChangePasswordResponse{
			Base: utils.ValidationErrorResponse(validationError),
		}, nil
	}

	// change password process
	res, err := sh.authService.ChangePassword(ctx, req)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (sh *authHandler) Register(ctx context.Context, req *auth.RegisterRequest) (*auth.RegisterResponse, error) {
	validationError, err := utils.CheckValidation(req)
	if err != nil {
		return nil, err
	}
	if validationError != nil {
		return &auth.RegisterResponse{
			Base: utils.ValidationErrorResponse(validationError),
		}, nil
	}

	// register process
	res, err := sh.authService.Register(ctx, req)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (sh *authHandler) Login(ctx context.Context, req *auth.LoginRequest) (*auth.LoginResponse, error) {
	validationError, err := utils.CheckValidation(req)
	if err != nil {
		return nil, err
	}
	if validationError != nil {
		return &auth.LoginResponse{
			Base:        utils.ValidationErrorResponse(validationError),
			AccessToken: "",
		}, nil
	}

	// login process
	res, err := sh.authService.Login(ctx, req)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (sh *authHandler) Logout(ctx context.Context, req *auth.LogoutRequest) (*auth.LogoutResponse, error) {
	validationError, err := utils.CheckValidation(req)
	if err != nil {
		return nil, err
	}
	if validationError != nil {
		return &auth.LogoutResponse{
			Base: utils.ValidationErrorResponse(validationError),
		}, nil
	}

	// logout process
	res, err := sh.authService.Logout(ctx, req)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func NewAuthHandler(authService service.IAuthService) *authHandler {
	return &authHandler{
		authService: authService,
	}
}
