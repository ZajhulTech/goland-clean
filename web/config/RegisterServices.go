package config

import (
	uowi "clients-api/infra/DataBase"
	"clients-api/infra/container"
	services "clients-api/services"

	"clients-api/userStories"
	"log"
	"reflect"
)

var DiContainer = container.NewContainer()

// Función que encapsula la lógica de inyección de dependencias
func RegisterServices() {

	// Accede a la conexión por clave
	db := App.DB["App"]
	AppUow := uowi.NewUnitOfWork(db)

	pathfont := App.FontPath

	BQServive, _ := services.NewBigQueryService(App.BigQueryconfig.ProjectID, App.BigQueryconfig.Dataset, App.BigQueryconfig.CredentialsPath)

	// Clients
	DiContainer.Register("ClientUserStory", userStories.NewClientUserStory(AppUow, App.DefaultRegistrationPoints, App.ExpirationTimeMinutes, pathfont))
	// Process
	DiContainer.Register("ProcessUserStory", userStories.NewProcessUserStory(AppUow, BQServive))
}

func GetServiceById(tag string, objType interface{}) interface{} {
	// Obtener el servicio desde el contenedor por su tag
	Iservice, err := DiContainer.Get(tag)
	if err != nil {
		log.Fatal("Error getting service:", err)
	}

	// Utilizamos reflection para hacer la aserción de tipo
	serviceType := reflect.TypeOf(objType)
	serviceValue := reflect.ValueOf(Iservice)

	// Si el tipo del servicio es diferente al tipo esperado, lanzar un error
	if serviceValue.Type().ConvertibleTo(serviceType) {
		return serviceValue.Convert(serviceType).Interface()
	} else {
		log.Fatalf("Service %s is not of type %v", tag, serviceType)
		return nil
	}
}
