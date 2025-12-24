package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/streadway/amqp"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/lucasdemetrius/user-api/internal/controller"
	"github.com/lucasdemetrius/user-api/internal/entity"
	"github.com/lucasdemetrius/user-api/internal/rabbit"
	"github.com/lucasdemetrius/user-api/internal/repository"
	"github.com/lucasdemetrius/user-api/internal/service"
)

func main() {

	dsn := "root:root@tcp(localhost:3306)/users?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Erro ao conectar no banco:", err)
	}

	err = db.AutoMigrate(&entity.User{})
	if err != nil {
		log.Fatal("Erro ao migrar tabela:", err)
	}

	rabbitConn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal("Erro ao conectar no RabbitMQ:", err)
	}

	rabbitChannel, err := rabbitConn.Channel()
	if err != nil {
		log.Fatal("Erro ao abrir channel RabbitMQ:", err)
	}

	err = rabbitChannel.ExchangeDeclare(
		"user.exchange",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Erro ao criar exchange:", err)
	}

	err = rabbit.DeclareEmailQueue(rabbitChannel)
	if err != nil {
		log.Fatal("Erro ao criar fila:", err)
	}

	publisher := rabbit.NewPublisher(rabbitChannel)

	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository, publisher)
	userController := controller.NewUserController(userService)

	router := gin.Default()
	router.POST("/users", userController.Create)

	log.Println("🚀 API rodando em http://localhost:8080")
	router.Run(":8080")
}
