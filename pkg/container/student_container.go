package container

import (
	"fmt"
	"log"

	"bms.com/pkg/config"
	"bms.com/pkg/handler"
	"bms.com/pkg/middlewares"
	"bms.com/pkg/repository"
	"bms.com/pkg/service"
)

type AppContainer struct {
	StudentHandler *handler.StudentHandler
	FileHandler    *handler.FileHandler
}

func NewAppContainer(cfg *config.Config) *AppContainer {

	secrets, err := middlewares.FetchSecretsFromVault(cfg)
	if err != nil {
		log.Fatalf("Failed to get secrets: %v", err)
	}

	db, err := secrets.DBSecret.ConfigreDB()
	if err != nil {
		fmt.Println("DB Connection Error: ", err)
	} else {
		fmt.Println("DB Connected Succfully")
	}

	minio, err := secrets.MinIOSecret.ConfigureMinIO()
	if err != nil {
		fmt.Println("Failed to connect to MinIO: %v", err)
	} else {
		fmt.Println("Miniio Configured Succfully")
	}

	// Dependency Injection Wiring
	studentRepo := repository.NewStudentRepository(db)
	studentService := service.NewStudentService(studentRepo)
	studentHandler := handler.NewStudentHandler(studentService)
	fileHandler := handler.NewFileHandler(studentService, minio)

	return &AppContainer{
		StudentHandler: studentHandler,
		FileHandler:    fileHandler,
	}
}
