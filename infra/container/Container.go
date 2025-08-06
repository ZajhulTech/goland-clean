package container

import (
	"errors"
	"sync"
)

// Container es el contenedor de dependencias
type Container struct {
	services map[string]interface{}
	mu       sync.Mutex
}

// NewContainer crea un nuevo contenedor
func NewContainer() *Container {
	return &Container{
		services: make(map[string]interface{}),
	}
}

// Register registra una dependencia en el contenedor
func (c *Container) Register(name string, service interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.services[name] = service
}

// Get obtiene una dependencia del contenedor
func (c *Container) Get(name string) (interface{}, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	service, found := c.services[name]
	if !found {
		return nil, errors.New("dependency not found")
	}
	return service, nil
}
