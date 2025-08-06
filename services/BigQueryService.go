package services

import (
	interfaces "clients-api/interfaces/services"
	"context"
	"fmt"
	"log"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

type BigQueryService struct {
	client    *bigquery.Client
	projectID string
	dataset   string
	ctx       context.Context
}

var _ interfaces.IBigQueryService = (*BigQueryService)(nil)

// NewBigQueryService crea una nueva instancia del servicio con dataset fijo
func NewBigQueryService(projectID, dataset, credentialsPath string) (*BigQueryService, error) {

	ctx := context.Background()

	opt := option.WithCredentialsFile(credentialsPath)
	client, err := bigquery.NewClient(ctx, projectID, opt)
	if err != nil {
		return nil, fmt.Errorf("❌ error creando cliente de BigQuery: %w", err)
	}

	log.Printf("✅ Successfully connected to BigQuery project: %s, dataset: %s", projectID, dataset)

	return &BigQueryService{
		client:    client,
		projectID: projectID,
		dataset:   dataset,
		ctx:       ctx,
	}, nil
}

// InsertData inserta datos en una tabla del dataset preconfigurado
func (b *BigQueryService) InsertData(table string, data interface{}) error {
	inserter := b.client.Dataset(b.dataset).Table(table).Inserter()
	if err := inserter.Put(b.ctx, data); err != nil {
		return fmt.Errorf("❌ error al insertar datos en BigQuery: %w", err)
	}
	return nil
}

// ReadData consulta datos desde la tabla configurada, mapeándolos a dst (puntero a slice)
func (b *BigQueryService) ReadData(table, filter string, dst interface{}) error {
	queryStr := fmt.Sprintf("SELECT * FROM `%s.%s.%s`", b.projectID, b.dataset, table)
	if filter != "" {
		queryStr += " " + filter
	}

	q := b.client.Query(queryStr)
	it, err := q.Read(b.ctx)
	if err != nil {
		return fmt.Errorf("❌ error ejecutando query: %w", err)
	}

	for {
		err := it.Next(dst)
		if err != nil {
			if err == iterator.Done {
				break
			}
			return fmt.Errorf("❌ error leyendo fila: %w", err)
		}
	}

	return nil
}
