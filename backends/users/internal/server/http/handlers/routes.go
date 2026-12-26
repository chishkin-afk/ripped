package handlers

import (
	"github.com/chishkin-afk/ripped/backends/users/internal/config"
	"github.com/gin-gonic/gin"
)

const (
	EnvDev   = "dev"
	EnvLocal = "local"
	EnvProd  = "prod"
)

func New(cfg *config.App, srvc service) *gin.Engine {
	r := getRouter(cfg)

	h := handlers{
		service: srvc,
	}

	api := r.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			v1.POST("/register", h.Register())
			v1.POST("/get-code", h.GetCode())
			v1.POST("/verify", h.Verify())
			v1.GET("/me", h.GetSelf())
			v1.PATCH("/user", h.Update())
		}
	}

	return r
}

func getRouter(cfg *config.App) *gin.Engine {
	if cfg.Env != EnvProd {
		return gin.Default()
	}

	router := gin.New()
	router.Use(gin.Recovery())

	return router
}
