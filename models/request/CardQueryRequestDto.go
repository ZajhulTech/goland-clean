package request

type CardQueryRequestDto struct {
	BrandID        int    `json:"brand_id" validate:"required"`
	WhatsappNumber string `json:"whatsapp_number" validate:"required,phone,min=10,max=20"`
}
