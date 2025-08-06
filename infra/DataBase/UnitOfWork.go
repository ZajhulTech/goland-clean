package uow

import (
	interfaces "clients-api/interfaces/DataBase"
	"errors"
	"sync"

	"gorm.io/gorm"
)

type UnitOfWork struct {
	db        *gorm.DB
	tx        *gorm.DB
	repoCache sync.Map // Cache de repositorios por tipo
}

var _ interfaces.IUnitOfWork = (*UnitOfWork)(nil)

// NewUnitOfWork crea una nueva instancia con la DB inyectada
func NewUnitOfWork(db *gorm.DB) *UnitOfWork {
	return &UnitOfWork{db: db}
}

// Begin inicia una transacción
func (u *UnitOfWork) Begin() error {
	if u.db == nil {
		return errors.New("DB is nil")
	}
	if u.tx != nil {
		return errors.New("transaction already started")
	}
	tx := u.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	u.tx = tx
	u.repoCache = sync.Map{}
	return nil
}

// Commit finaliza la transacción
func (u *UnitOfWork) Commit() error {
	if u.tx == nil {
		return errors.New("no transaction in progress")
	}
	err := u.tx.Commit().Error
	u.tx = nil
	u.repoCache = sync.Map{}
	return err
}

// Rollback revierte la transacción
func (u *UnitOfWork) Rollback() error {
	if u.tx == nil {
		return errors.New("no transaction in progress")
	}
	err := u.tx.Rollback().Error
	u.tx = nil
	u.repoCache = sync.Map{}
	return err
}

// DB obtiene el contexto de conexión actual (con o sin transacción)
func (u *UnitOfWork) DB() *gorm.DB {
	if u.tx != nil {
		return u.tx
	}
	return u.db
}

// WithTransaction ejecuta una función dentro de una transacción
func (u *UnitOfWork) WithTransaction(fn func(tx interfaces.IUnitOfWork) error) error {
	if err := u.Begin(); err != nil {
		return err
	}

	defer func() {
		if r := recover(); r != nil {
			_ = u.Rollback()
			panic(r)
		}
	}()

	if err := fn(u); err != nil {
		_ = u.Rollback()
		return err
	}

	return u.Commit()
}

func (u *UnitOfWork) RepoCache() *sync.Map {
	return &u.repoCache
}
