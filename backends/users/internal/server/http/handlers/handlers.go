package handlers

import (
	"context"
	"net/http"

	"github.com/chishkin-afk/ripped/backends/shared/errs"
	"github.com/chishkin-afk/ripped/backends/users/internal/application/dtos"
	"github.com/gin-gonic/gin"
)

type service interface {
	Register(ctx context.Context, req *dtos.Register) (*dtos.Message, error)
	GetCode(ctx context.Context, req *dtos.GetCode) (*dtos.Message, error)
	Verify(ctx context.Context, req *dtos.Verify) (*dtos.Token, error)
	GetSelf(ctx context.Context) (*dtos.User, error)
	Update(ctx context.Context, req *dtos.Update) (*dtos.User, error)
}

type handlers struct {
	service service
}

func (h *handlers) Register() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req dtos.Register
		if err := ctx.BindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, &dtos.Error{
				Err: "invalid format of request",
			})
			return
		}

		resp, err := h.service.Register(ctx.Request.Context(), &req)
		if err != nil {
			httpErr := getHTTPError(err)
			ctx.JSON(httpErr.Code, &dtos.Error{
				Err: httpErr.Msg,
			})
			return
		}

		ctx.JSON(http.StatusCreated, resp)
	}
}

func (h *handlers) GetCode() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req dtos.GetCode
		if err := ctx.BindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, &dtos.Error{
				Err: "invalid format of request",
			})
			return
		}

		resp, err := h.service.GetCode(ctx.Request.Context(), &req)
		if err != nil {
			httpErr := getHTTPError(err)
			ctx.JSON(httpErr.Code, &dtos.Error{
				Err: httpErr.Msg,
			})
			return
		}

		ctx.JSON(http.StatusOK, resp)
	}
}

func (h *handlers) Verify() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req dtos.Verify
		if err := ctx.BindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, &dtos.Error{
				Err: "invalid format of request",
			})
			return
		}

		resp, err := h.service.Verify(ctx.Request.Context(), &req)
		if err != nil {
			httpErr := getHTTPError(err)
			ctx.JSON(httpErr.Code, &dtos.Error{
				Err: httpErr.Msg,
			})
			return
		}

		ctx.JSON(http.StatusOK, resp)
	}
}

func (h *handlers) GetSelf() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		resp, err := h.service.GetSelf(ctx.Request.Context())
		if err != nil {
			httpErr := getHTTPError(err)
			ctx.JSON(httpErr.Code, &dtos.Error{
				Err: httpErr.Msg,
			})
			return
		}

		ctx.JSON(http.StatusOK, resp)
	}
}

func (h *handlers) Update() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req dtos.Update
		if err := ctx.BindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, &dtos.Error{
				Err: "invalid format of request",
			})
			return
		}

		resp, err := h.service.Update(ctx.Request.Context(), &req)
		if err != nil {
			httpErr := getHTTPError(err)
			ctx.JSON(httpErr.Code, &dtos.Error{
				Err: httpErr.Msg,
			})
			return
		}

		ctx.JSON(http.StatusOK, resp)
	}
}

func getHTTPError(err error) errs.HTTPError {
	if httpErr, ok := err.(*errs.HTTPError); ok {
		return *httpErr
	}

	return errs.HTTPError{
		Msg:  "internal server error",
		Code: http.StatusInternalServerError,
	}
}
