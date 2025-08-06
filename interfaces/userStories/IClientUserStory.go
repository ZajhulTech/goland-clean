package interfaces

import (
	"clients-api/models/request"
	"clients-api/models/response"
	"time"
)

type IClientUserStory interface {
	RegisterUser(req request.InscriptionRequestDto) (*response.InscriptionResponseDto, string, *int)
	GetCardByFilter(req request.CardQueryRequestDto) (*response.CardQueryResponseDto, string, *int)
	GetTotalCustomerByBrandID(BrandID int, startDate *time.Time, endDate *time.Time) (int64, string, *int)
}
