package handler

import (
	"clients-api/infra/response"
	interfaces "clients-api/interfaces/userStories"
	"net/http"
)

type ProcessHandler struct {
	Base             HandlerBase
	ProcessUserStory interfaces.IProcessUserStory
}

func NewProcessHandler(processStory interfaces.IProcessUserStory) *ProcessHandler {
	base := HandlerBase{
		BaseRoute: "/process",
		Protected: false,
	}

	processHandler := &ProcessHandler{
		Base:             base,
		ProcessUserStory: processStory,
	}

	processHandler.Base.Routes = []Route{

		{Method: "GET", Route: base.BuildRoute("/sync-to-bigquery"), HandlerFunc: processHandler.SynctoBigQuery, Protected: base.Protected},
	}

	return processHandler
}

// Sincronizar información con bigquery
// @Summary  Sincronizar información con bigquery
// @Description
// @Tags process
// @Accept json
// @Produce json
// @Success 200 {object} response.Response
// @Failure 400 {object} response.ResponseError
// @Failure 500 {object} response.ResponseError
// @Router /process/sync-to-bigquery [get]
func (h *ProcessHandler) SynctoBigQuery(w http.ResponseWriter, r *http.Request) {

	responseData, errorMsg, httpResult := h.ProcessUserStory.SynctoBigQuery()
	if httpResult != http.StatusOK {
		response.GetResponseErrorCode(w, "Error en ejecución: "+errorMsg, httpResult)
		return
	}

	response.GetResponseCreated(w, responseData, "completed")
}
