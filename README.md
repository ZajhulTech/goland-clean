# 🎯 Golang Clean Architecture Template

Este repositorio es una plantilla base para desarrollar APIs en **Go (Golang)** utilizando el patrón de **Clean Architecture**, con soporte para:

- Organización modular por capas (domain, usecases, interfaces, infra, etc.)
- Documentación automática con Swagger (OpenAPI)
- Soporte para pruebas unitarias
- Integración con bases de datos y servicios externos
- Contenedorización con Docker
- Configuración para herramientas de calidad de código (SonarQube, Coverage)

---

## 🧠 Arquitectura

```

├── app/                  # 🗂️ Archivos sensibles y credenciales (Firebase, proxies, etc.)
├── infra/                # ⚙️ Infraestructura (DB, JWT, helpers, UnitOfWork)
├── interfaces/           # 📐 Contratos (interfaces) para repositorios, servicios y casos de uso
│   ├── repository/
│   ├── services/
│   └── userStories/
├── models/               # 🧩 DTOs, modelos de base de datos y mappers
├── userStories/          #   Reglas de negocio comunmente como domian/usecases
├── services/             # 🔔 Servicios externos (Firebase, autenticación)
├── web/                  # 🌐 Punto de arranque (main), rutas, handlers y middlewares
│   ├── config/
│   ├── handler/
│   ├── middleware/
│   └── docs/             # 📄 Swagger autogenerado
├── testing/              # ✅ Pruebas unitarias o de integración
├── go.mod / go.sum       # 📦 Dependencias del proyecto
├── Dockerfile            # 🐳 Imagen base de aplicación
├── docker-compose.yml    # 🐙 Servicios (DB, API)
└── sonar-project.properties  # 📊 Configuración de análisis estático (SonarQube)
```
---

## 🚀 Requisitos previos

- Go 1.20 o superior
- Docker y Docker Compose
- Git
- Acceso a Firebase (clave en `app/credentials`)
- Variables de entorno (`.env`)

---

## ⚙️ Configuración de variables de entorno

Ejemplo de `.env`:
```env
JWT_SECRET=secret_key
DB_HOST=localhost
DB_PORT=3306
DB_NAME=multimarca
DB_USER=root
DB_PASSWORD=example
FIREBASE_CREDENTIALS_B64=...
```

---

## 🧪 Generación de documentación Swagger

Usamos `swaggo/swag` para autogenerar la documentación de la API:

```bash
swag init --generalInfo web/main.go   --parseDependency   --parseInternal   --output web/docs
```
Una vez generado, puedes acceder desde:  
📎 `http://localhost:PORT/swagger/index.html`

---

## ▶️ Ejecución local (modo desarrollo)

### Cargando variables de entorno en PowerShell (Windows)
```bash
Get-Content .env | ForEach-Object {
    $name, $value = $_ -split '=', 2
    [System.Environment]::SetEnvironmentVariable($name, $value, 'Process')
}
go run web/main.go
```
### En Unix/Linux

```bash
export $(cat .env | xargs)
go run web/main.go
```

---

## 🧪 Pruebas

Asegúrate de colocar tus archivos `*_test.go` en la carpeta correspondiente (idealmente junto a los repositorios, servicios o user stories).

Ejecutar pruebas:
```bash
go test ./...
```

---

## 📊 Análisis estático (SonarQube)

Si tienes SonarQube configurado local o en CI/CD, el archivo `sonar-project.properties` ya está listo para escanear tu código.

```bash
sonar-scanner
```

---

## ✅ Buenas prácticas implementadas

- Clean Architecture modular
- Inyección manual de dependencias
- Repositorios desacoplados por interfaces
- Documentación con Swagger
- Seguridad JWT
- Soporte para múltiples marcas (extensible)
- Configuración por `.env`
- Preparado para análisis estático y Docker

---

## 🐳 Docker

### Generar imagen

```bash

🔧 Generar imagen
docker build -t gpoherdezrepository/chatbot-lealtad-clientes:master .
```
### Subir imagen al registry 
```bash
docker push gpoherdezrepository/chatbot-lealtad-clientes:master
```
### Levantar el contenedor con Docker Compose

```bash
docker-compose up --build
# o bien con archivo alterno:
docker-compose -f docker-compose-code.yml up --build
```
---


## 🧑‍💻 Autor

Desarrollado por Saúl Dueñas B. 
© 2025

---

## 📝 Licencia

![License](https://img.shields.io/badge/License-MIT-green.svg)
Este proyecto está bajo la licencia MIT. Consulta el archivo `LICENSE` para más detalles.

