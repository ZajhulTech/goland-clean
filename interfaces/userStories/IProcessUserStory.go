package interfaces

import "clients-api/models/response"

type IProcessUserStory interface {
	SynctoBigQuery() (*response.ProcessResponseDto, string, int)
}
