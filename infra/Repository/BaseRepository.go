package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type BaseRepository[T any] struct {
	db *gorm.DB
}

func NewBaseRepository[T any](db *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{db: db}
}

// FindByID por clave primaria
func (r *BaseRepository[T]) FindByID(ctx context.Context, id any) (*T, error) {
	var entity T
	if err := r.db.WithContext(ctx).First(&entity, id).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

// Find con filtro simple
func (r *BaseRepository[T]) Find(ctx context.Context, filter map[string]interface{}) (*T, error) {
	var entity T
	result := r.db.WithContext(ctx).Where(filter).First(&entity)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &entity, nil
}

func (r *BaseRepository[T]) FindOneByQuery(ctx context.Context, query string, args ...interface{}) (*T, error) {
	var entity T
	result := r.db.WithContext(ctx).Where(query, args...).First(&entity)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &entity, nil
}

func (r *BaseRepository[T]) FindLastByQuery(ctx context.Context, query string, orderBy string, args ...interface{}) (*T, error) {
	var entity T
	result := r.db.WithContext(ctx).
		Where(query, args...).
		Order(orderBy + " DESC").
		First(&entity)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &entity, nil
}

// FindAllWithQuery ejecuta una búsqueda usando una query personalizada
func (r *BaseRepository[T]) FindAllWithQuery(ctx context.Context, query string, args []interface{}, orderBy string) ([]T, error) {
	var list []T

	tx := r.db.WithContext(ctx).Where(query, args...)
	if orderBy != "" {
		tx = tx.Order(orderBy)
	}

	err := tx.Find(&list).Error
	return list, err
}

// FindAll trae todos los registros con filtro opcional
func (r *BaseRepository[T]) FindAll(ctx context.Context, filter map[string]interface{}) ([]T, error) {
	var list []T
	query := r.db.WithContext(ctx)
	if filter != nil {
		query = query.Where(filter)
	}
	if err := query.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// FindPaged trae registros paginados con filtro opcional
func (r *BaseRepository[T]) FindPaged(ctx context.Context, filter map[string]interface{}, page, pageSize int, orderBy string, desc bool) ([]T, int64, error) {
	var list []T
	var total int64

	query := r.db.WithContext(ctx).Model(new(T))
	if filter != nil {
		query = query.Where(filter)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if orderBy != "" {
		if desc {
			query = query.Order(fmt.Sprintf("%s DESC", orderBy))
		} else {
			query = query.Order(fmt.Sprintf("%s ASC", orderBy))
		}
	}

	offset := (page - 1) * pageSize
	err := query.Offset(offset).Limit(pageSize).Find(&list).Error
	return list, total, err
}

func (r *BaseRepository[T]) CountByQuery(ctx context.Context, queryFn func(*gorm.DB) *gorm.DB) (int64, error) {
	var count int64
	db := queryFn(r.db.WithContext(ctx)).Model(new(T))
	if err := db.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// Create una entidad
func (r *BaseRepository[T]) Create(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

// CreateMany varias entidades
func (r *BaseRepository[T]) CreateMany(ctx context.Context, entities []*T) error {
	return r.db.WithContext(ctx).Create(&entities).Error
}

// Update actualiza una entidad
func (r *BaseRepository[T]) Update(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Save(entity).Error
}

func (r *BaseRepository[T]) UpdateWhere(ctx context.Context, filter map[string]interface{}, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).
		Model(new(T)).
		Where(filter).
		Updates(updates).Error
}

// Delete elimina por ID
func (r *BaseRepository[T]) Delete(ctx context.Context, id any) error {
	var entity T
	result := r.db.WithContext(ctx).Delete(&entity, id)
	if result.RowsAffected == 0 {
		return errors.New("registro no encontrado")
	}
	return result.Error
}
