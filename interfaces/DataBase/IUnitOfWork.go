package interfaces

import (
	"sync"

	"gorm.io/gorm"
)

type IUnitOfWork interface {
	Begin() error
	Commit() error
	Rollback() error
	DB() *gorm.DB
	WithTransaction(fn func(tx IUnitOfWork) error) error
	RepoCache() *sync.Map
}
