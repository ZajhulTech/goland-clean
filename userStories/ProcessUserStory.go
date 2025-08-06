package userStories

import (
	helper "clients-api/infra/helper"
	interfaceDb "clients-api/interfaces/DataBase"
	inferfaceServ "clients-api/interfaces/services"
	interfaces "clients-api/interfaces/userStories"
	"context"
	"fmt"
	"log"
	"time"

	// dataLake "clients-api/types/models/datalake"

	models "clients-api/models/database/app"
	modelsProcess "clients-api/models/database/process"
	modelsBQ "clients-api/models/datalake"
	"clients-api/models/response"
	"net/http"

	"cloud.google.com/go/civil"
)

type ProcessUserStory struct {
	uow       interfaceDb.IUnitOfWork
	BQService inferfaceServ.IBigQueryService
	ctx       context.Context
}

var _ interfaces.IProcessUserStory = (*ProcessUserStory)(nil)

func NewProcessUserStory(uow interfaceDb.IUnitOfWork, service inferfaceServ.IBigQueryService) *ProcessUserStory {
	return &ProcessUserStory{
		uow:       uow,
		BQService: service,
		ctx:       context.Background(),
	}

}

func (u *ProcessUserStory) SynctoBigQuery() (*response.ProcessResponseDto, string, int) {
	var (
		err                error
		httpResult         = http.StatusOK
		messageResult      string
		lastIdRegisted     int64 = 0
		lastIdProcessed    int64 = 0
		initProcessedId    int64 = 0
		totalRowsProcessed int64 = 0

		globalRowsProcessed int64 = 0
		globalExecutionTime int64 = 0

		isProcessError       bool   = false
		messageProcessResult string = "OK"

		bigqueryTableRepo       = helper.RepositoryFor[modelsProcess.BigqueryTable](u.uow)
		bigqueryTransactionRepo = helper.RepositoryFor[modelsProcess.BigqueryTransaction](u.uow)

		dataTransfer interface{}
	)

	// startTotal := time.Now() // 👈 mide tiempo total de ejecución

	bigQueryTableList, err := bigqueryTableRepo.FindAll(u.ctx, map[string]interface{}{"is_active": true})
	if err != nil {
		httpResult = http.StatusBadGateway
		messageResult = "Error al obtener tablas pendientes para migrar"
		log.Printf(messageResult+": %v", err)
		return nil, messageResult, httpResult
	}

	for _, tbl := range bigQueryTableList {
		log.Printf("📦 Migrando tabla: %s.%s.%s", tbl.ProjectID, tbl.DatasetID, tbl.TableID)
		executionStart := time.Now()

		transactionModel, err := bigqueryTransactionRepo.FindLastByQuery(u.ctx, "table_ref_id = ? AND last > 0", "id", tbl.ID)
		if err != nil {
			messageResult = "Error al obtener Last Transaction para migrar"
			log.Printf(messageResult+": %v", err)
		}

		lastIdRegisted = 0
		if transactionModel != nil {
			lastIdRegisted = transactionModel.Last
		}

		messageResult, httpResult, dataTransfer, initProcessedId, lastIdProcessed, totalRowsProcessed = u.getDataMapped(tbl.TableID, lastIdRegisted)

		isProcessError = false
		messageProcessResult = messageResult

		if httpResult == http.StatusOK && dataTransfer != nil {
			err = u.BQService.InsertData(tbl.TableID, dataTransfer)
			if err != nil {
				httpResult = http.StatusBadGateway
				messageResult = fmt.Sprintf("⚠️Error al insertar datos en BigQuery para tabla %s: %v", tbl.TableID, err)
				log.Println(messageResult)
				isProcessError = true
				messageProcessResult = messageResult
				initProcessedId = 0
				lastIdProcessed = 0
				totalRowsProcessed = 0
			} else {
				messageProcessResult = fmt.Sprintf("✅ Migración exitosa para tabla: %s.%s.%s", tbl.ProjectID, tbl.DatasetID, tbl.TableID)
				log.Println(messageProcessResult)
			}
		}

		execTime := time.Since(executionStart).Milliseconds()
		globalRowsProcessed += totalRowsProcessed
		globalExecutionTime += execTime

		transactionRecord := modelsProcess.BigqueryTransaction{
			TableRefID:      tbl.ID,
			First:           initProcessedId,
			Last:            lastIdProcessed,
			RowsProcessed:   int32(totalRowsProcessed),
			IsError:         isProcessError,
			ExecutionTimeMs: int32(execTime),
			Message:         messageProcessResult,
		}
		err = bigqueryTransactionRepo.Create(u.ctx, &transactionRecord)
		if err != nil {
			log.Printf("⚠️ Warning: no se pudo guardar registro de transacción: %v", err)
		}
	}

	// 🎯 Construcción del response con datos acumulados
	response := response.ProcessResponseDto{
		RowsProcessed: int(globalRowsProcessed),
		ExecutionTime: int(globalExecutionTime),
	}

	return &response, "OK", http.StatusOK
}

func (u *ProcessUserStory) getDataMapped(code string, lastIdProcessed int64) (message string, status int, data interface{}, IdInitProcessed int64, IdEndProcessed int64, totalRows int64) {
	switch code {
	case "CHILIM_Mobile_Usuarios":
		return u.mapUsuarios(lastIdProcessed)
	case "CHILIM_Mobile_Compras":
		return u.mapCompras(lastIdProcessed)
	case "CHILIM_Mobile_Detalle_Compras":
		return u.mapDetalleCompras(lastIdProcessed)
	case "CHILIM_Mobile_Recompensas":
		return u.mapRecompensas(lastIdProcessed)
	default:
		message := fmt.Sprintf("❌ Código de tabla no implementado: %s", code)
		log.Println(message)
		return message, http.StatusNotImplemented, nil, 0, 0, 0
	}
}

// helper
func (u *ProcessUserStory) mapUsuarios(lastIdProcessed int64) (string, int, interface{}, int64, int64, int64) {
	repo := helper.RepositoryFor[models.VwConsolidatedUser](u.uow)
	query := "id > ?"
	args := []interface{}{lastIdProcessed}
	orderBy := "id ASC"

	users, err := repo.FindAllWithQuery(u.ctx, query, args, orderBy)
	if err != nil {
		msg := fmt.Sprintf("❌ Error al obtener usuarios para migrar: %v", err)
		log.Println(msg)
		return msg, http.StatusInternalServerError, nil, 0, 0, 0
	}

	if len(users) == 0 {
		msg := "✅ No hay nuevos usuarios para migrar"
		log.Println(msg)
		return msg, http.StatusNoContent, nil, 0, 0, 0
	}

	var usuariosBQ []modelsBQ.Usuario
	for _, user := range users {
		usuariosBQ = append(usuariosBQ, modelsBQ.Usuario{
			CodigoUsuario:   user.CodigoUsuario,
			Correo:          user.Correo,
			Nombre:          user.Nombre,
			Apellidos:       user.Apellidos,
			Genero:          user.Genero,
			FechaNacimiento: getCivilDate(user.FechaNacimiento),
			FechaCreacion:   getCivilDateTime(user.FechaCreacion),
			Celular:         user.Celular,
		})
	}

	return "OK", http.StatusOK, usuariosBQ, users[0].ID, users[len(users)-1].ID, int64(len(users))
}

func (u *ProcessUserStory) mapCompras(lastIdProcessed int64) (string, int, interface{}, int64, int64, int64) {
	repo := helper.RepositoryFor[models.VwTransactionSummary](u.uow)
	query := "id > ?"
	args := []interface{}{lastIdProcessed}
	orderBy := "id ASC"

	pagos, err := repo.FindAllWithQuery(u.ctx, query, args, orderBy)
	if err != nil {
		msg := fmt.Sprintf("❌ Error al obtener compras para migrar: %v", err)
		log.Println(msg)
		return msg, http.StatusInternalServerError, nil, 0, 0, 0
	}

	if len(pagos) == 0 {
		msg := "✅ No hay nuevas compras para migrar"
		log.Println(msg)
		return msg, http.StatusNoContent, nil, 0, 0, 0
	}

	var comprasBQ []modelsBQ.Compra
	for _, pay := range pagos {
		comprasBQ = append(comprasBQ, modelsBQ.Compra{
			CodigoUsuario:    pay.CodigoUsuario,
			Monto:            pay.Monto,
			HuellasPorCompra: int64(pay.HuellasPorCompra),
			HuellasRedimidas: int64(pay.HuellasRedimidas),
			Tienda:           pay.Tienda,
			FechaCompra:      getCivilDateTime(pay.FechaCompra),
			FechaCreacion:    getCivilDateTime(pay.FechaCreacion),
			Ticket:           pay.Ticket,
			Cantidad:         int64(pay.Cantidad),
		})
	}

	return "OK", http.StatusOK, comprasBQ, pagos[0].ID, pagos[len(pagos)-1].ID, int64(len(pagos))
}

func (u *ProcessUserStory) mapDetalleCompras(lastIdProcessed int64) (string, int, interface{}, int64, int64, int64) {
	repo := helper.RepositoryFor[models.VwPaymentDetail](u.uow)
	query := "id > ?"
	args := []interface{}{lastIdProcessed}
	orderBy := "id ASC"

	detalles, err := repo.FindAllWithQuery(u.ctx, query, args, orderBy)
	if err != nil {
		msg := fmt.Sprintf("❌ Error al obtener detalles de compra para migrar: %v", err)
		log.Println(msg)
		return msg, http.StatusInternalServerError, nil, 0, 0, 0
	}

	if len(detalles) == 0 {
		msg := "✅ No hay nuevos detalles de compra para migrar"
		log.Println(msg)
		return msg, http.StatusNoContent, nil, 0, 0, 0
	}

	var detallesBQ []modelsBQ.DetalleCompra
	for _, det := range detalles {
		detallesBQ = append(detallesBQ, modelsBQ.DetalleCompra{
			Ticket:         det.Ticket,
			CodigoProducto: det.CodigoProducto,
			CantidadCompra: int64(det.CantidadCompra),
			ImporteCompra:  det.ImporteCompra,
			FechaCompra:    getCivilDateTime(det.FechaCompra),
		})
	}

	return "OK", http.StatusOK, detallesBQ, detalles[0].ID, detalles[len(detalles)-1].ID, int64(len(detalles))
}

func (u *ProcessUserStory) mapRecompensas(lastIdProcessed int64) (string, int, interface{}, int64, int64, int64) {
	repo := helper.RepositoryFor[models.VwRewardRedeemed](u.uow)
	query := "id > ?"
	args := []interface{}{lastIdProcessed}
	orderBy := "id ASC"

	rewards, err := repo.FindAllWithQuery(u.ctx, query, args, orderBy)
	if err != nil {
		msg := fmt.Sprintf("❌ Error al obtener recompensas para migrar: %v", err)
		log.Println(msg)
		return msg, http.StatusInternalServerError, nil, 0, 0, 0
	}

	if len(rewards) == 0 {
		msg := "✅ No hay nuevas recompensas para migrar"
		log.Println(msg)
		return msg, http.StatusNoContent, nil, 0, 0, 0
	}

	var recompensasBQ []modelsBQ.Recompensa
	for _, r := range rewards {
		recompensasBQ = append(recompensasBQ, modelsBQ.Recompensa{
			CodigoUsuario:  r.CodigoUsuario,
			Recompensa:     r.Recompensa,
			FechaRedencion: getCivilDateTime(r.FechaRedencion),
		})
	}

	return "OK", http.StatusOK, recompensasBQ, rewards[0].ID, rewards[len(rewards)-1].ID, int64(len(rewards))
}

// functions to convert time to civil.DateTime and civil.Date
func getCivilDateTime(t *time.Time) civil.DateTime {
	if t == nil || t.IsZero() {
		return civil.DateTime{} // Zero value que BigQuery interpreta como NULL
	}

	return civil.DateTime{
		Date: civil.DateOf(*t),
		Time: civil.TimeOf(*t),
	}
}

func getCivilDate(now *time.Time) civil.Date {
	if now == nil || now.IsZero() {
		return civil.Date{} // Zero value que BigQuery interpreta como NULL
	}

	return civil.DateOf(*now)
}
