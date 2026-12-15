package main

import (
	"awesomeProject/internal/domain/repository/basketrepo"
	"awesomeProject/internal/domain/repository/userrepo"
	"awesomeProject/internal/infra/http/handler"
	"awesomeProject/internal/infra/repository/basketsql"
	"awesomeProject/internal/infra/repository/usersql"
	"github.com/labstack/echo/v4"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"os"
)

func main() {
	if os.Getenv("BASKET_JWT_SECRET") == "" {
		panic("Set BASKET_JWT_SECRET to a local signing key")
	}
	if os.Getenv("BASKET_DATABASE_DSN") == "" {
		panic("Set BASKET_DATABASE_DSN to a PostgreSQL connection string")
	}
	dsn := os.Getenv("BASKET_DATABASE_DSN")
	db, err := gorm.Open(postgres.Open(dsn), new(gorm.Config))
	if err != nil {
		log.Fatalf("failed to connect database %v", err)
	}

	if err := db.AutoMigrate(new(basketsql.BasketDTO), new(usersql.UserDTO)); err != nil {
		log.Fatalf("failed to run migrations %v", err)
	}
	app := echo.New()

	var repo basketrepo.Repository = basketsql.New(db)
	var repoUser userrepo.Repository = usersql.New(db)

	hUser := handler.NewUser(repoUser)
	hUser.Register(app.Group("user/"))

	h := handler.NewBasket(repo)
	h.Register(app.Group("basket/"))

	if err := app.Start("127.0.0.1:8888"); err != nil {
		log.Fatalf("server failed to start %v", err)
	}

}
