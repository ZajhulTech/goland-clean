package userStories

import (
	"bytes"
	"clients-api/infra/helper"
	interfaceDb "clients-api/interfaces/DataBase"
	interfaces "clients-api/interfaces/userStories"
	models "clients-api/models/database/app"
	"clients-api/models/request"
	"clients-api/models/response"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/fogleman/gg"
	"github.com/llgcode/draw2d/draw2dimg"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
	"gorm.io/gorm"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
)

type ClientUserStory struct {
	uow                       interfaceDb.IUnitOfWork
	defaultRegistrationPoints int
	expirationTimeMinutes     int
	pathFont                  string
	ctx                       context.Context
}

var _ interfaces.IClientUserStory = (*ClientUserStory)(nil)

func NewClientUserStory(uow interfaceDb.IUnitOfWork, defaultRegistrationPoints int, expirationTimeMinutes int, pathFont string) *ClientUserStory {
	return &ClientUserStory{
		uow:                       uow,
		defaultRegistrationPoints: defaultRegistrationPoints,
		expirationTimeMinutes:     expirationTimeMinutes,
		pathFont:                  pathFont,
		ctx:                       context.Background(),
	}
}

// 📌 Register User  registra/activa un cliente y crea su tarjeta.
func (u *ClientUserStory) RegisterUser(req request.InscriptionRequestDto) (*response.InscriptionResponseDto, string, *int) {

	var (
		httpResult    int    = http.StatusBadRequest
		messageResult string = "created"
		customerID    int64
		points        int = u.defaultRegistrationPoints
		// expirationTimeMinutes     int = u.expirationTimeMinutes * (-1)
		cardNumber     string
		cardBase64     string
		welcomeMessage string = "¡Bienvenido! Has recibido 10 huellas por registrarte."
	)

	TrimInscriptionRequest(&req)

	// ───── 1. Validaciones “rápidas” ─────
	if httpResult, messageResult = u.validateRequest(&req); httpResult != http.StatusOK {
		return nil, messageResult, &httpResult
	}

	// ───── 2. Validar código de verificación ─────
	if httpResult, messageResult = u.validateVerificationCode(&req); httpResult != http.StatusOK {
		return nil, messageResult, &httpResult
	}

	customerRepo := helper.RepositoryFor[models.Customer](u.uow)
	customerModel, err := customerRepo.FindOneByQuery(u.ctx, "brand_id = ? AND email = ? AND whatsapp_number = ?", req.BrandID, req.Email, req.WhatsappNumber)
	if err != nil {
		httpResult = http.StatusBadGateway
		messageResult = "❌ error al obtener el cliente"
		log.Printf(messageResult+": %v", err)
		return nil, messageResult, &httpResult
	}

	if customerModel != nil && customerModel.CustomerStatusID == 1 {
		httpResult = http.StatusConflict
		return nil, " el cliente esta activo", &httpResult
	}

	err = u.uow.WithTransaction(func(tx interfaceDb.IUnitOfWork) error {
		// cliente inactivo
		if customerModel != nil && customerModel.CustomerStatusID == 2 {
			customerModel.CustomerStatusID = 1 // Se habilita el cliente

			if err := customerRepo.Update(u.ctx, customerModel); err != nil {

				return fmt.Errorf("❌ error al activar el cliente ta: %w", err)
			}

			// Usar repositorio genérico para Card y aplicar update con filtro
			cardRepo := helper.RepositoryFor[models.Card](tx)
			err = cardRepo.UpdateWhere(u.ctx, map[string]interface{}{"customer_id": customerModel.ID}, map[string]interface{}{"is_enabled": false})
			if err := customerRepo.Update(u.ctx, customerModel); err != nil {
				return fmt.Errorf("❌ error al desactivar tarjetas: %w", err)
			}

			customerID = customerModel.ID
			points = 0
			welcomeMessage = "¡Bienvenido!"
		}

		if customerModel == nil {
			BirthDateTime := helper.StringToDatePointer(&req.Birthdate)
			newCustomer := &models.Customer{
				BrandID:          int16(req.BrandID),
				GenderID:         int16(req.GenderID),
				Name:             req.Name,
				LastName:         req.LastName,
				Birthdate:        *BirthDateTime,
				Created:          time.Now(),
				Modified:         time.Now(),
				CustomerStatusID: 1,
				Email:            req.Email,
				WhatsappNumber:   req.WhatsappNumber,
			}
			customerRepo := helper.RepositoryFor[models.Customer](tx)
			if err := customerRepo.Create(u.ctx, newCustomer); err != nil {
				return fmt.Errorf("error al crear cliente: %w", err)
			}
			customerID = newCustomer.ID

		}

		cardNumber = u.GenerateCardNumber()
		cardBase64, err = u.GenerateBarcodeBase64(cardNumber)
		if err != nil {
			return fmt.Errorf("error al generar imagen de tarjeta: %w", err)
		}

		newCard := &models.Card{
			CustomerID:        customerID,
			CardNumber:        cardNumber,
			Level:             1,
			Points:            float64(points),
			ConditionalPoints: float64(points),
			ExpirationDate:    time.Now().AddDate(1, 0, 0),
			Created:           time.Now(),
			IsEnabled:         true,
		}

		cardRepo := helper.RepositoryFor[models.Card](tx)
		err = cardRepo.Create(u.ctx, newCard)
		if err != nil {
			return fmt.Errorf("error al generar imagen de tarjeta: %w", err)
		}
		return nil
	})

	if err != nil {
		httpResult = http.StatusBadGateway
		messageResult = "❌ Error durante el registro del cliente (transacción)"
		log.Printf(err.Error())
		return nil, messageResult, &httpResult
	}

	response := response.InscriptionResponseDto{
		CardNumber:     cardNumber,
		CardBase64:     cardBase64,
		WelcomeMessage: welcomeMessage,
	}
	return &response, messageResult, &httpResult
}

// 📌 Obtener un usuario por filtro (Consulta de tarjeta)
func (u *ClientUserStory) GetCardByFilter(req request.CardQueryRequestDto) (*response.CardQueryResponseDto, string, *int) {

	req.WhatsappNumber = strings.TrimSpace(req.WhatsappNumber)
	var (
		httpResult = http.StatusBadRequest

		brandRepo       = helper.RepositoryFor[models.Brand](u.uow)
		customerRepo    = helper.RepositoryFor[models.Customer](u.uow)
		cardRepo        = helper.RepositoryFor[models.Card](u.uow)
		rewardRepo      = helper.RepositoryFor[models.Reward](u.uow)
		transactionRepo = helper.RepositoryFor[models.Transaction](u.uow)

		brandModel    *models.Brand
		customerModel *models.Customer
		cardModel     *models.Card
		err           error
		messageResult string
	)

	// 🧩 Validar existencia de Brand
	filter := map[string]interface{}{"id": int16(req.BrandID)}
	brandModel, err = brandRepo.Find(u.ctx, filter)
	if err != nil {
		httpResult = http.StatusBadGateway
		messageResult = "❌ Error al obtener la marca"
		log.Printf(messageResult+": %v", err)
		return nil, messageResult, &httpResult
	}

	if brandModel == nil {
		httpResult = http.StatusBadRequest
		messageResult = fmt.Sprintf("❌ BrandID %d no válido o no encontrado", req.BrandID)
		return nil, messageResult, &httpResult
	}

	// 👤 Obtener cliente
	customerModel, err = customerRepo.FindOneByQuery(u.ctx, "brand_id = ? AND whatsapp_number = ?", int16(req.BrandID), req.WhatsappNumber)
	if err != nil {
		messageResult = "❌ error al obtener el cliente"
		log.Printf(messageResult+": %v", err)
		return nil, messageResult, &httpResult
	}

	if customerModel == nil {
		httpResult = http.StatusNotFound
		return nil, "❌ Cliente no encontrado", &httpResult
	}
	if customerModel.CustomerStatusID == 2 {
		httpResult = http.StatusConflict
		return nil, "❌ Cliente inactivo", &httpResult
	}

	// 💳 Obtener tarjeta
	cardModel, err = cardRepo.FindOneByQuery(u.ctx, "is_enabled = true AND customer_id = ?", customerModel.ID)
	if err != nil {
		messageResult = "❌ Error al buscar tarjeta"
		log.Printf(messageResult+": %v", err)
		return nil, messageResult, &httpResult
	}

	if cardModel == nil {
		httpResult = http.StatusConflict
		return nil, "❌ No se encontró una tarjeta activa", &httpResult
	}

	// 🎁 Obtener recompensas
	rewardListModels, err := rewardRepo.FindAll(u.ctx, map[string]interface{}{
		"card_id": cardModel.ID,
	})
	if err != nil {
		messageResult = "❌ Error al obtener rewards"
		httpResult = http.StatusBadGateway
		log.Printf(messageResult+": %v", err)
		return nil, messageResult, &httpResult
	}

	var rewards []response.RewardDto
	for _, reward := range rewardListModels {
		rewards = append(rewards, response.RewardDto{
			RewardID:    int(reward.ID),
			Description: reward.Description,
			Name:        reward.Name,
			Redeem:      helper.TimeToFromatString(&reward.Modified),
		})
	}

	// 📊 Obtener transacciones
	now := time.Now()
	startDate := time.Date(now.Year(), time.Month(now.Month()), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0)
	startDateStr := startDate.Format("2006-01-02")
	endDateStr := endDate.Format("2006-01-02")

	transactionList, err := transactionRepo.FindAllWithQuery(
		u.ctx,
		"card_id = ? AND DATE(created) >= DATE(?) AND DATE(created) < DATE(?)",
		[]interface{}{cardModel.ID, startDateStr, endDateStr},
		"created DESC",
	)
	if err != nil {
		httpResult = http.StatusBadGateway
		messageResult = fmt.Sprintf("❌ Error al obtener transacciones para cardID %d", req.BrandID)
		log.Printf(messageResult+": %v", err)
		return nil, messageResult, &httpResult
	}

	var lastTransactions []response.LastTransactionDto
	for _, tx := range transactionList {
		lastTransactions = append(lastTransactions, response.LastTransactionDto{
			StoreName:           tx.StoreName,
			AmountSold:          tx.AmountSold,
			PointsRedeem:        tx.PointsRedeem,
			PointsByTransaction: tx.Points,
			Ticket:              tx.TicketNumber,
		})
	}

	cardBase64, _ := u.GenerateBarcodeBase64(cardModel.CardNumber)

	response := response.CardQueryResponseDto{
		Points:             cardModel.Points,
		CardNumber:         cardModel.CardNumber,
		CardBase64:         cardBase64,
		Birthdate:          helper.TimeToFromatString(&customerModel.Birthdate),
		Email:              customerModel.Email,
		Transactions:       len(lastTransactions),
		Level:              fmt.Sprintf("Nivel %d", cardModel.Level),
		IsNewRewardEnabled: (cardModel.ConditionalPoints > 100),
		Rewards:            rewards,
		LastTransactions:   lastTransactions,
	}
	return &response, "", nil
}

// 📌 Obtener el total de usuarios registrados
func (u *ClientUserStory) GetTotalCustomerByBrandID(brandID int, startDate *time.Time, endDate *time.Time) (int64, string, *int) {
	var httpError = http.StatusBadRequest
	var messageError string
	brandRepo := helper.RepositoryFor[models.Brand](u.uow)
	customerRepo := helper.RepositoryFor[models.Customer](u.uow)

	const logFormat = "❌ Error al obtener transactions con brandID %d: %v"

	// 🧩 Validar existencia de Brand
	filter := map[string]interface{}{"id": int16(brandID)}
	brandModel, err := brandRepo.Find(u.ctx, filter)
	if err != nil {
		messageError = "❌ Error al obtener la marca"
		log.Printf(messageError+": %v", err)
		httpError = http.StatusBadGateway
		return 0, messageError, &httpError
	}
	if brandModel == nil {
		httpError = http.StatusNotFound
		return 0, "❌ Marca no encontrada", &httpError
	}

	if !brandModel.IsEnabled {
		httpError = http.StatusUnprocessableEntity
		return 0, fmt.Sprintf("La marca con ID %d no está habilitada", brandID), &httpError
	}

	// Validar fechas
	if startDate != nil && endDate != nil && startDate.After(*endDate) {
		httpError = http.StatusBadRequest
		return 0, "❌ start_date no puede ser mayor que end_date", &httpError
	}

	// Obtener total
	total, err := customerRepo.CountByQuery(u.ctx, func(db *gorm.DB) *gorm.DB {
		q := db.Where("brand_id = ?", brandID)
		if startDate != nil {
			q = q.Where("DATE(created) >= DATE(?)", *startDate)
		}
		if endDate != nil {
			q = q.Where("DATE(created) <= DATE(?)", *endDate)
		}
		return q
	})
	if err != nil {
		httpError = http.StatusBadGateway
		log.Printf("❌ Error al obtener total de clientes para brandID %d: %v", brandID, err)
		return 0, fmt.Sprintf("❌ Error al obtener total de clientes para la marca %d", brandID), &httpError
	}

	httpError = http.StatusOK
	return total, "", &httpError
}

// Helpers Validaciones

func TrimInscriptionRequest(req *request.InscriptionRequestDto) {
	req.Name = strings.TrimSpace(req.Name)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.TrimSpace(req.Email)
	req.WhatsappNumber = strings.TrimSpace(req.WhatsappNumber)
	req.VerificationCode = strings.TrimSpace(req.VerificationCode)
}

// validateRequest agrupa todas las validaciones de dominio previas.
func (u *ClientUserStory) validateRequest(req *request.InscriptionRequestDto) (int, string) {

	var httpResult int = http.StatusOK
	var messageResult string = ""
	/*
		if !validateAdultAge(req.Birthdate) {
			*httpErr = http.StatusUnprocessableEntity
			return fmt.Errorf("❌ El usuario debe ser mayor de 18 años para inscribirse")
		}
	*/

	// 🧩 Validar existencia de Brand
	brandModel := &models.Brand{}
	genderModel := &models.Gender{}
	customerModel := &models.Customer{}
	brandRepo := helper.RepositoryFor[models.Brand](u.uow)
	genderRepo := helper.RepositoryFor[models.Gender](u.uow)
	customerRepo := helper.RepositoryFor[models.Customer](u.uow)

	filter := map[string]interface{}{"id": int16(req.BrandID)}
	brandModel, err := brandRepo.Find(u.ctx, filter)
	if err != nil {
		httpResult = http.StatusBadGateway
		messageResult = "❌ Error al obtener la marca"
		log.Printf(messageResult+": %v", err)
		return httpResult, messageResult
	}

	if brandModel == nil {
		httpResult = http.StatusBadRequest
		messageResult = fmt.Sprintf("❌ BrandID %d no es válido", req.BrandID)
		return httpResult, messageResult
	}

	filter = map[string]interface{}{"id": int16(req.GenderID)}
	genderModel, err = genderRepo.Find(u.ctx, filter)
	if genderModel == nil {
		httpResult = http.StatusBadRequest
		messageResult = fmt.Sprintf("❌ el GenderID %d no es válido", req.GenderID)
		return httpResult, messageResult
	}

	customerModel, err = customerRepo.FindOneByQuery(u.ctx, "brand_id = ? AND whatsapp_number = ?", req.BrandID, req.WhatsappNumber)
	if err != nil {
		httpResult = http.StatusBadGateway
		messageResult = "❌ Error al verificar teléfono"
		log.Printf(messageResult+": %v", err)
		return httpResult, messageResult
	}

	if customerModel != nil {
		httpResult = http.StatusConflict
		messageResult = "❌ el número de teléfono ya se encuentra registrado"
		return httpResult, messageResult
	}

	return httpResult, messageResult
}

// validateVerificationCode centraliza la lógica del código.
func (u *ClientUserStory) validateVerificationCode(req *request.InscriptionRequestDto) (int, string) {
	var httpResult int = http.StatusOK
	var messageResult string = ""

	VerificationCodeRepo := helper.RepositoryFor[models.VerificationCode](u.uow)

	vc, err := VerificationCodeRepo.FindOneByQuery(u.ctx, "email = ? AND brand_id = ?", req.Email, int16(req.BrandID))
	if err != nil {
		httpResult = http.StatusBadGateway
		messageResult = "❌ Error al validar el código de verificación"
		log.Printf(messageResult+": %v", err)
		return httpResult, messageResult
	}
	if vc == nil {
		httpResult = http.StatusBadRequest
		messageResult = "❌ no se encontró código de verificación"
		return httpResult, messageResult
	}
	if vc.Code != req.VerificationCode {
		httpResult = http.StatusBadRequest
		messageResult = "❌ código de verificación incorrecto"
		return httpResult, messageResult
	}
	if !vc.IsVerified {
		httpResult = http.StatusBadRequest
		messageResult = "❌ el código de verificación no ha sido verificado"
		return httpResult, messageResult
	}
	return httpResult, messageResult
}

func validateAdultAge(birthStr string) bool {

	birthDate, err := time.Parse("2006-01-02", birthStr)
	if err != nil {
		return false
	}

	today := time.Now()
	age := today.Year() - birthDate.Year()
	if today.YearDay() < birthDate.YearDay() {
		age--
	}

	return age >= 18
}

// HELPERS de creación de tarjeta
func (u *ClientUserStory) GenerateCardNumber() string {
	now := time.Now()

	// Parte de tiempo formateada
	timestamp := now.Format("060102150405") // yyMMddHHmmss

	// Agregar centésimas simuladas (los dos primeros dígitos de nanosegundos / 10 millones)
	centiseconds := now.Nanosecond() / 10_000_000
	timeWithCentis := fmt.Sprintf("%s%02d", timestamp, centiseconds)

	// Agregar 2 dígitos aleatorios
	randomDigits := rand.Intn(100) // de 0 a 99
	cardNumber := fmt.Sprintf("%s%02d", timeWithCentis, randomDigits)

	return cardNumber
}

func (u *ClientUserStory) GenerateCardImageBase64(cardNumber string) (string, error) {
	const width = 400
	const height = 200

	dc := gg.NewContext(width, height)
	dc.SetRGB(1, 1, 1) // Fondo blanco
	dc.Clear()

	dc.SetRGB(0, 0, 0) // Texto negro

	// Ruta genérica a fuente. Modifícala según tu sistema operativo.
	// "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"

	err := dc.LoadFontFace(u.pathFont, 36)
	if err != nil {
		return "", fmt.Errorf("no se pudo cargar la fuente: %w", err)
	}

	// Escribe el número centrado
	dc.DrawStringAnchored(cardNumber, width/2, height/2, 0.5, 0.5)

	var buf bytes.Buffer
	err = png.Encode(&buf, dc.Image())
	if err != nil {
		return "", fmt.Errorf("no se pudo codificar imagen PNG: %w", err)
	}

	base64Str := base64.StdEncoding.EncodeToString(buf.Bytes())
	return "data:image/png;base64," + base64Str, nil
}

func (u *ClientUserStory) GenerateBarcodeBase64(serial string) (string, error) {
	img, err := createBarcodeImage(serial)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	err = png.Encode(&buf, img)
	if err != nil {
		return "", err
	}

	base64Str := base64.StdEncoding.EncodeToString(buf.Bytes())
	return ("data:image/png;base64," + base64Str), nil
}

// Función común que genera la imagen
func createBarcodeImage(serial string) (image.Image, error) {
	bar, err := code128.Encode(serial)
	if err != nil {
		return nil, err
	}

	scaledBar, err := barcode.Scale(bar, 400, 100)
	if err != nil {
		return nil, err
	}

	width := scaledBar.Bounds().Dx()
	height := scaledBar.Bounds().Dy() + 40
	canvasW := width + 40
	canvasH := height + 40

	dest := image.NewRGBA(image.Rect(0, 0, canvasW, canvasH))

	// Fondo blanco
	draw.Draw(dest, dest.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	// Borde redondeado
	gc := draw2dimg.NewGraphicContext(dest)
	drawRoundedRect(gc, 5, 5, float64(canvasW-10), float64(canvasH-10), 20, color.RGBA{255, 130, 0, 255})

	// Dibujar código de barras
	offset := image.Pt(20, 20)
	draw.Draw(dest, image.Rect(offset.X, offset.Y, offset.X+width, offset.Y+scaledBar.Bounds().Dy()), scaledBar, image.Point{}, draw.Over)

	// Agregar texto debajo del código
	addLabel(dest, offset.X+(width/2)-len(serial)*3, offset.Y+scaledBar.Bounds().Dy()+15, serial)

	return dest, nil
}

// Agrega un texto debajo del código de barras
func addLabel(img *image.RGBA, x, y int, label string) {
	col := color.Black
	point := fixed.Point26_6{
		X: fixed.I(x),
		Y: fixed.I(y),
	}

	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(col),
		Face: basicfont.Face7x13,
		Dot:  point,
	}

	d.DrawString(label)
}

// Dibuja un borde redondeado usando draw2d
func drawRoundedRect(gc *draw2dimg.GraphicContext, x, y, w, h float64, radius float64, borderColor color.Color) {
	gc.SetLineWidth(3)
	gc.SetStrokeColor(borderColor)

	// Path redondeado
	gc.BeginPath()
	gc.MoveTo(x+radius, y)
	gc.LineTo(x+w-radius, y)
	gc.QuadCurveTo(x+w, y, x+w, y+radius)
	gc.LineTo(x+w, y+h-radius)
	gc.QuadCurveTo(x+w, y+h, x+w-radius, y+h)
	gc.LineTo(x+radius, y+h)
	gc.QuadCurveTo(x, y+h, x, y+h-radius)
	gc.LineTo(x, y+radius)
	gc.QuadCurveTo(x, y, x+radius, y)
	gc.Close()
	gc.Stroke()
}
