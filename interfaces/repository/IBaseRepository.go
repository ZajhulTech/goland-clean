// interfaces/repository/ibase_repository.go

package interfaces

import (
	"context"
)

type IBaseRepository[T any] interface {
	Create(ctx context.Context, entity *T) error
	CreateMany(ctx context.Context, entities []*T) error
	FindByID(ctx context.Context, id any) (*T, error)
	Find(ctx context.Context, filter map[string]interface{}) (*T, error)
	FindAll(ctx context.Context, filter map[string]interface{}) ([]T, error)
	FindPaged(ctx context.Context, filter map[string]interface{}, page, pageSize int, orderBy string, desc bool) ([]T, int64, error)
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id any) error
}
