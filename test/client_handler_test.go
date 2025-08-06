package handlers_test

import (
	"bytes"
	"clients-api/models/request"
	userStories "clients-api/userStories"
	"clients-api/web/config"
	handlers "clients-api/web/handler"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	registerPath string = "/register"
	requestBody  string = "request body: %s"
)

// 🔧 Inicializa el handler con servicios configurados
func prepareHandler() handlers.ClientHandler {
	config.LoadConfig()
	config.InitDBConnections()
	config.RegisterServices()
	clientUserStory := config.GetServiceById("ClientUserStory", &userStories.ClientUserStory{}).(*userStories.ClientUserStory)
	return handlers.ClientHandler{ClientUserStory: clientUserStory}
}

// 🔧 Crea una petición HTTP con el payload dado y retorna el cuerpo original
func makeRequest(method, path string, body any) (*http.Request, *httptest.ResponseRecorder, []byte) {
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	return req, rec, jsonBody
}

func TestRegisterFailCodeNotValidOrNotVerified(t *testing.T) {
	handler := prepareHandler()
	reqBody := request.InscriptionRequestDto{
		BrandID:          1,
		Name:             "Jesus",
		LastName:         "Martínez",
		GenderID:         1,
		Email:            "jesus@example.com",
		Birthdate:        "1990-01-01",
		WhatsappNumber:   "+521234567892",
		VerificationCode: "987654", // Código inválido
	}
	req, rec, jsonBody := makeRequest(http.MethodPost, registerPath, reqBody)
	handler.Register(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	t.Logf(requestBody, string(jsonBody))
	t.Logf(requestBody, rec.Body.String())
}

func TestRegisterSuccess(t *testing.T) {
	handler := prepareHandler()
	reqBody := request.InscriptionRequestDto{
		BrandID:          1,
		Name:             "Jesus",
		LastName:         "Martínez",
		GenderID:         1,
		Email:            "jesus@example.com",
		Birthdate:        "1990-01-01",
		WhatsappNumber:   "+521234567892",
		VerificationCode: "123456", // Código válido
	}
	req, rec, jsonBody := makeRequest(http.MethodPost, registerPath, reqBody)
	handler.Register(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	t.Logf(requestBody, string(jsonBody))
	t.Logf(requestBody, rec.Body.String())
}

func TestRegisterInvalidData(t *testing.T) {
	handler := prepareHandler()
	payload := request.InscriptionRequestDto{
		Name:             "Je", // Demasiado corto
		LastName:         "Martínez",
		GenderID:         1,
		Email:            "jesus@example.com",
		Birthdate:        "1990-01-01",
		WhatsappNumber:   "+521234567892",
		BrandID:          1,
		VerificationCode: "123456",
	}
	req, rec, jsonBody := makeRequest(http.MethodPost, registerPath, payload)
	handler.Register(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	t.Logf(requestBody, string(jsonBody))
	t.Logf(requestBody, rec.Body.String())
}
