// interfaces/bigquery/ibigquery_service.go

package interfaces

type IBigQueryService interface {
	InsertData(table string, data interface{}) error
	ReadData(table string, filter string, dst interface{}) error
}
