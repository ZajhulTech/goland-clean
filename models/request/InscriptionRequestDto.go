package request

type InscriptionRequestDto struct {
	BrandID          int    `json:"brand_id" validate:"required"`
	GenderID         int    `json:"gender_id" validate:"required"` // 1 = Femenino 2 = Masculino 3 = Sin especificar
	Name             string `json:"name" validate:"required,min=4,max=50"`
	LastName         string `json:"last_name" validate:"required,min=4,max=50"`
	Birthdate        string `json:"birthdate" validate:"required,datetime=2006-01-02"` // Formato ISO , El usuario debe ser mayor de 18 años para inscribirse. HTTP 422
	Email            string `json:"email" validate:"required,email,min=6,max=30"`
	WhatsappNumber   string `json:"whatsapp_number" validate:"required,phone"`
	VerificationCode string `json:"verification_code" validate:"required,len=6"`
}
