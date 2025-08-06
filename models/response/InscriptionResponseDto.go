package response

type InscriptionResponseDto struct {
	CardNumber     string `json:"card_number"`
	CardBase64     string `json:"card_base64"`
	WelcomeMessage string `json:"welcome_message"`
}
