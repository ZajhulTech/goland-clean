// @title Loyalty Backend App
// @version 1.0
// @description API para el programa de lealtad.
// @termsOfService http://example.com/terms/

// @contact.name Soporte API
// @contact.url http://example.com/support
// @contact.email soporte@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080/api/v1
// @BasePath
package main

import (
	"clients-api/userStories"
	"clients-api/web/config"
	_ "clients-api/web/docs"
	"clients-api/web/handler"
	baseHandler "clients-api/web/handler"
	"clients-api/web/middleware"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	// Cargar configuración
	log.Println("ℹ️ Start API Loyalty Backend App, versión 1.0.0 ...")

	config.LoadConfig()
	config.InitDBConnections()
	config.RegisterServices()

	// Crear el router
	r := mux.NewRouter()
	mapHandlers(r)

	r.Use(middleware.RecoverMiddleware) //  Global Exception
	log.Println("🛡️ Enabling CORS middleware...")
	// Agregar el middleware CORS
	r.Use(middleware.CORSMiddleware)

	// Rutas para la documentación Swagger
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Ruta predeterminada para la raíz ("/")
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Aquí puedes poner un mensaje de bienvenida o información sobre la API
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"🚀 message": "Welcome to Loyalty Backend App, versión 1.0.0, for documentation visit /swagger/index.html "}`))
	}).Methods("GET")

	// Iniciar el servidor en el puerto 8080
	log.Println("🚀 Server is listening on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", r)) // Usamos net/http.ListenAndServe para iniciar el servidor

}

func RegisterRoutes(r *mux.Router, protectedRouter *mux.Router, routes []baseHandler.Route) {
	for _, route := range routes {
		if route.Protected {
			protectedRouter.HandleFunc(route.Route, route.HandlerFunc).Methods(route.Method, "OPTIONS")
		} else {

			r.HandleFunc(route.Route, route.HandlerFunc).Methods(route.Method, "OPTIONS")
		}
	}
}

// se registran los handlers
func mapHandlers(r *mux.Router) {

	// Subrouter para el prefijo /api/v1
	router := r.PathPrefix("/api/v1").Subrouter()
	protectedRouter := router.NewRoute().Subrouter()

	// Instancia de los handlers
	IClientUserStory := config.GetServiceById("ClientUserStory", &userStories.ClientUserStory{}).(*userStories.ClientUserStory)
	ClientHandler := handler.NewUserHandler(IClientUserStory)

	IProcessUserStory := config.GetServiceById("ProcessUserStory", &userStories.ProcessUserStory{}).(*userStories.ProcessUserStory)
	ProcessHandler := handler.NewProcessHandler(IProcessUserStory)

	log.Println("🧩 Registering app routes...")
	// Registrar las rutas definidas en cada handler
	RegisterRoutes(router, protectedRouter, ClientHandler.Base.Routes)
	RegisterRoutes(router, protectedRouter, ProcessHandler.Base.Routes)

}
