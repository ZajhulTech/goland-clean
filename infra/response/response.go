// response.go
package response

import (
	"encoding/json"
	"net/http"
)

// Response representa la respuesta estándar de la API.
// @Description Estructura usada para describir la respuesta estándar de la API.
type Response struct {
	IsError bool        `json:"is_error"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ResponseError representa un error en la respuesta de la API.
// @Description Estructura usada para describir un error en la respuesta de la API.
type ResponseError struct {
	IsError bool   `json:"is_error"`
	Message string `json:"message"`
}

// GetResponseOk crea una respuesta de éxito y escribe el encabezado de la respuesta.
func GetResponseOk(w http.ResponseWriter, data interface{}, message string) {
	resp := Response{
		IsError: false,
		Message: message,
		Data:    data,
	}
	writeResponse(w, http.StatusOK, resp)
}

// GetResponseCreated crea una respuesta de éxito y escribe el encabezado de la respuesta.
func GetResponseCreated(w http.ResponseWriter, data interface{}, message string) {
	resp := Response{
		IsError: false,
		Message: message,
		Data:    data,
	}
	writeResponse(w, http.StatusCreated, resp)
}

// GetResponseError crea una respuesta de error y escribe el encabezado de la respuesta.
func GetResponseError(w http.ResponseWriter, message string) {
	resp := ResponseError{
		IsError: true,
		Message: message,
	}
	writeResponseError(w, http.StatusBadRequest, resp)
}

// GetResponseErrorCode crea una respuesta de error y escribe el encabezado de la respuesta.
func GetResponseErrorCode(w http.ResponseWriter, message string, errorCode int) {
	resp := ResponseError{
		IsError: true,
		Message: message,
	}
	writeResponseError(w, errorCode, resp)
}

func writeResponse(w http.ResponseWriter, Code int, resp Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(Code)
	json.NewEncoder(w).Encode(resp)
}

func writeResponseError(w http.ResponseWriter, Code int, resp ResponseError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(Code)
	json.NewEncoder(w).Encode(resp)
}
