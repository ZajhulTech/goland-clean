package handler

import (
	"clients-api/infra/response"
	interfaces "clients-api/interfaces/userStories"
	"time"

	DataRequest "clients-api/models/request"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()

	validate.RegisterValidation("phone", validatePhone)
}

type ClientHandler struct {
	Base            HandlerBase
	ClientUserStory interfaces.IClientUserStory
}

func NewUserHandler(clienttory interfaces.IClientUserStory) *ClientHandler {
	base := HandlerBase{
		BaseRoute: "/client",
		Protected: false,
	}

	clientHandler := &ClientHandler{
		Base:            base,
		ClientUserStory: clienttory,
	}

	clientHandler.Base.Routes = []Route{
		{Method: "POST", Route: base.BuildRoute("/inscription"), HandlerFunc: clientHandler.Register, Protected: base.Protected},
		{Method: "GET", Route: base.BuildRoute("/target"), HandlerFunc: clientHandler.GetTargetByUser, Protected: base.Protected},
		{Method: "GET", Route: base.BuildRoute("/count"), HandlerFunc: clientHandler.GetTotalCustomers, Protected: base.Protected},
	}

	return clientHandler
}

// Register maneja la inscripción de un nuevo usuario
// @Summary Inscripción de usuario
// @Description Crea un nuevo registro de usuario para programa de lealtad
// @Tags client
// @Accept json
// @Produce json
// @Param app body DataRequest.InscriptionRequestDto true "Datos de inscripción"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.ResponseError
// @Failure 500 {object} response.ResponseError
// @Router /client/inscription [post]
func (h *ClientHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req DataRequest.InscriptionRequestDto

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.GetResponseError(w, "Error al decodificar los datos")
		return
	}

	// Validación con struct tags
	if err := validate.Struct(req); err != nil {
		validationErrors := err.(validator.ValidationErrors)

		response.GetResponseErrorCode(w, FormatValidationErrors(validationErrors), http.StatusBadRequest)
		return
	}

	result, err, errorCode := h.ClientUserStory.RegisterUser(req)
	if err != "" {
		code := http.StatusInternalServerError
		if errorCode != nil {
			code = *errorCode
		}

		response.GetResponseErrorCode(w, "Error al registrar el cliente: "+err, code)
		return
	}

	response.GetResponseCreated(w, result, "cliente registrado con éxito")
}

// GetTargetByUser consulta los datos de tarjeta de un usuario
// @Summary Consulta tarjeta del usuario
// @Description Consulta los datos de tarjeta asociados a un correo y número de teléfono
// @Tags client
// @Accept json
// @Produce json
// @Param brand_id query int true "ID de la marca"
// @Param whatsapp_number query string true "Número de WhatsApp"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.ResponseError
// @Failure 500 {object} response.ResponseError
// @Router /client/target [get]
func (h *ClientHandler) GetTargetByUser(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	brandIDStr := query.Get("brand_id")
	whatsapp := query.Get("whatsapp_number")

	if brandIDStr == "" || whatsapp == "" {
		response.GetResponseErrorCode(w, "Parámetros requeridos: brand_id y whatsapp_number", http.StatusBadRequest)
		return
	}

	brandID, err := strconv.Atoi(brandIDStr)
	if err != nil {
		response.GetResponseErrorCode(w, "brand_id debe ser un número entero", http.StatusBadRequest)
		return
	}

	req := DataRequest.CardQueryRequestDto{
		BrandID:        brandID,
		WhatsappNumber: whatsapp,
	}

	// ✅ Validación con las reglas definidas en el struct
	if err := validate.Struct(req); err != nil {
		response.GetResponseErrorCode(w, "Datos inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	result, errMsg, errorCode := h.ClientUserStory.GetCardByFilter(req)
	if errMsg != "" {
		code := http.StatusInternalServerError
		if errorCode != nil {
			code = *errorCode
		}
		response.GetResponseErrorCode(w, errMsg, code)
		return
	}

	response.GetResponseOk(w, result, "Consulta realizada con éxito")
}

// GetTotalCustomers maneja la consulta de número total de clientes
// @Summary Total de clientes por marca
// @Description Obtiene el total de clientes inscritos en un rango de fechas opcional
// @Tags client
// @Accept json
// @Produce json
// @Param brand_id query int true "ID de la marca"
// @Param start_date query string false "Fecha de inicio en formato YYYY-MM-DD"
// @Param end_date query string false "Fecha de fin en formato YYYY-MM-DD"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.ResponseError
// @Failure 500 {object} response.ResponseError
// @Router /client/count [get]
func (h *ClientHandler) GetTotalCustomers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	brandIDStr := query.Get("brand_id")
	brandID, err := strconv.Atoi(brandIDStr)
	if err != nil {
		response.GetResponseErrorCode(w, "❌ brand_id debe ser un número entero", http.StatusBadRequest)
		return
	}

	const layout = "2006-01-02"
	var startDatePtr, endDatePtr *time.Time

	if start := query.Get("start_date"); start != "" {
		startDate, err := time.Parse(layout, start)
		if err != nil {
			response.GetResponseErrorCode(w, "Formato inválido para 'start_date', se espera YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		startDatePtr = &startDate
	}

	if end := query.Get("end_date"); end != "" {
		endDate, err := time.Parse(layout, end)
		if err != nil {
			response.GetResponseErrorCode(w, "Formato inválido para 'end_date', se espera YYYY-MM-DD", http.StatusBadRequest)
			return
		}
		endDatePtr = &endDate
	}

	result, errMsg, httpCode := h.ClientUserStory.GetTotalCustomerByBrandID(brandID, startDatePtr, endDatePtr)
	if errMsg != "" {
		code := http.StatusInternalServerError
		if httpCode != nil {
			code = *httpCode
		}
		response.GetResponseErrorCode(w, errMsg, code)
		return
	}

	response.GetResponseOk(w, result, "Consulta realizada con éxito")
}

// Helpers
func FormatValidationErrors(err error) string {
	var sb strings.Builder

	for _, err := range err.(validator.ValidationErrors) {
		field := err.Field()
		switch field {
		case "BrandID":
			sb.WriteString("El campo 'brand_id' es requerido. ")
		case "GenderID":
			sb.WriteString("El campo 'gender_id' es requerido. ")
		case "Name":
			sb.WriteString("El campo 'name' debe tener entre 4 y 50 caracteres. ")
		case "LastName":
			sb.WriteString("El campo 'last_name' debe tener entre 5 y 50 caracteres. ")
		case "Birthdate":
			if err.Tag() == "datetime" {
				sb.WriteString("El campo 'birthdate' debe tener formato YYYY-MM-DD. ")
			} else {
				sb.WriteString("El campo 'birthdate' es inválido. ")
			}
		case "Email":
			sb.WriteString("El campo 'email' debe tener un formato válido y entre 6 y 30 caracteres. ")
		case "WhatsappNumber":
			sb.WriteString("El campo 'whatsapp_number' debe tener entre 10 y 20 caracteres. ")
		case "VerificationCode":
			sb.WriteString("El campo 'verification_code' debe tener exactamente 6 caracteres. ")
		default:
			sb.WriteString(fmt.Sprintf("El campo %s es inválido. ", field))
		}
	}
	return sb.String()
}

func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	re := regexp.MustCompile(`^\+?[1-9]\d{9,14}$`)
	return re.MatchString(phone)
}

/*

// Validación simple de email
func checkEmail(email string) bool {
	const emailRegex = `^[a-zA-Z0-9._%%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	re := regexp.MustCompile(emailRegex)
	return re.MatchString(email)
}

func formatValidationErrors(errors validator.ValidationErrors) string {
	var message string
	for _, e := range errors {
		message += fmt.Sprintf("Campo '%s' inválido (%s); ", e.Field(), e.Tag())
	}
	return message
}

*/
