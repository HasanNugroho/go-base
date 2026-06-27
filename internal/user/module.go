package user

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/yourusername/go-boilerplate/internal/user/handler"
	"github.com/yourusername/go-boilerplate/internal/user/repository"
	"github.com/yourusername/go-boilerplate/internal/user/usecase"
)

// Register wires up the user module and mounts its routes
func Register(rg *gin.RouterGroup, db *pgxpool.Pool, rdb *redis.Client) {
	repo := repository.NewPostgresUserRepository(db)
	uc := usecase.NewUserUsecase(repo)
	h := handler.NewUserHandler(uc)

	users := rg.Group("/users")
	{
		users.POST("", h.Create)
		users.GET("", h.GetAll)
		users.GET("/:id", h.GetByID)
		users.PUT("/:id", h.Update)
		users.DELETE("/:id", h.Delete)
	}
}
