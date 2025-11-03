package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/errors"
	"gin-starter/common/response"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/service"
)

// AuthHandler is a handler for auth
type AuthHandler struct {
	authUseCase service.AuthUseCase
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(
	authUseCase service.AuthUseCase,
) *AuthHandler {
	return &AuthHandler{
		authUseCase: authUseCase,
	}
}

// Login handles user login and returns access and refresh tokens.
func (ah *AuthHandler) Login(c *gin.Context) {
	var request resource.LoginRequest
	if err := c.ShouldBind(&request); err != nil {
		c.JSON(http.StatusBadRequest, errors.Wrap(err, errors.ErrInvalidArgument).Response())
		c.Abort()
		return
	}

	res, err := ah.authUseCase.AuthValidate(c, request.Email, request.Password)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	accessToken, err := ah.authUseCase.GenerateAccessToken(c, res)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	refreshToken, err := ah.authUseCase.GenerateRefreshToken(c, res)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	otpIsNull := false
	if res.OTP.String != "" {
		otpIsNull = true
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.NewLoginResponse(accessToken.Token, refreshToken.Token, otpIsNull)))
}

// RefreshToken issues a new access token given a valid refresh token.
func (ah *AuthHandler) RefreshToken(c *gin.Context) {
	var req resource.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errors.Wrap(err, errors.ErrInvalidArgument).Response())
		c.Abort()
		return
	}

	newAccessToken, err := ah.authUseCase.RefreshAccessToken(c, req.RefreshToken)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.NewRefreshTokenResponse(newAccessToken.Token)))
}
