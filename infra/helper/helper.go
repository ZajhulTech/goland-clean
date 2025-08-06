package helper

import (
	repository "clients-api/infra/Repository"
	interfaces "clients-api/interfaces/DataBase"
	"context"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/mux"
)

var (
	formatTimeStamp string = "2006-01-02 15:04:05"
	formatDate      string = "2006-01-02"
	repoCache       sync.Map
)

func StringOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func String1ToPtr(value *string) *string {
	if value == nil || *value == "" {
		return nil
	}
	return value
}

// Convierte un string a *string (maneja "" como nil)
func StringToPtr(value *string) *string {
	if *value == "" {
		return nil // Retorna nil si el string está vacío
	}
	return value
}

// Convierte un *time.Time a string (maneja nil como "")
func TimeToString(t *time.Time) *string {
	if t == nil {
		return nil
	}
	str := t.Format(time.RFC3339)
	return &str
}

func TimeToString1(t *time.Time) string {
	if t == nil {
		return ""
	}
	str := t.Format(time.RFC3339)
	return str
}

// Convierte un string a *time.Time (maneja "" como nil)
func StringToTimePointer(value *string) *time.Time {
	if value == nil || *value == "" {
		return nil
	}

	parsedTime, err := time.Parse(formatTimeStamp, *value)
	if err != nil {
		return nil
	}

	return &parsedTime
}

func StringToDatePointer(value *string) *time.Time {
	if value == nil || *value == "" {
		return nil
	}

	parsedTime, err := time.Parse(formatDate, *value)
	if err != nil {
		return nil
	}

	return &parsedTime
}

// Convierte un string a time.Time (valor por defecto si hay error)
func StringToTime(value string) time.Time {
	parsedTime, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Now() // Retorna la fecha actual si falla
	}
	return parsedTime
}

func StringOrNil(s *string) string {
	if s == nil {
		return "nil"
	}
	return *s
}

func TimeToFromatString(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.Format(formatTimeStamp)
}

func GetIDFromRequest(r *http.Request) (int, error) {
	vars := mux.Vars(r)
	idStr, exists := vars["id"]
	if !exists || idStr == "" {
		return 0, fmt.Errorf("ID no proporcionado o vacío")
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, fmt.Errorf("ID inválido: %s", err.Error())
	}

	return id, nil
}

func GetValueTagFromRequest(tag string, r *http.Request) (int, error) {
	vars := mux.Vars(r)
	value, exists := vars[tag]

	// log.Println("%v : %v", tag, value)
	if !exists || value == "" {
		return 0, fmt.Errorf("ID no proporcionado o vacío")
	}

	id, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("ID inválido: %s", err.Error())
	}

	return id, nil
}

func GetParameterFromRequest(tag string, r *http.Request) (string, error) {
	vars := mux.Vars(r)
	value, exists := vars[tag]

	if !exists || value == "" {
		return "", fmt.Errorf("%v no proporcionado o vacío", tag)
	}

	return value, nil
}

func ValidatePkgformat(pkg string) bool {

	validAppPkg := regexp.MustCompile(`^[a-zA-Z0-9.]+$`)

	return validAppPkg.MatchString(pkg)
}

func FormatTimeString(input string) string {
	if input == "" {
		return ""
	}

	// Intenta parsear en formatos comunes (agrega más si necesitas)
	formats := []string{
		time.RFC3339,               // "2025-06-14T00:00:00Z"
		formatTimeStamp,            // "2025-02-07 18:52:00"
		"2006-01-02",               // solo fecha
		formatTimeStamp + ".00000", // con fracción de segundo
	}

	var t time.Time
	var err error
	for _, f := range formats {
		t, err = time.Parse(f, input)
		if err == nil {
			return t.Format(formatTimeStamp)
		}
	}

	// Si no se pudo parsear, regresa cadena vacía o el original (elige)
	return ""
}

// RepositoryFor genera o reutiliza un repositorio base genérico para el tipo T
func RepositoryFor[T any](u interfaces.IUnitOfWork) *repository.BaseRepository[T] {
	typeName := fmt.Sprintf("%T", *new(T))

	cache := u.RepoCache()
	if repo, ok := cache.Load(typeName); ok {
		return repo.(*repository.BaseRepository[T])
	}

	newRepo := repository.NewBaseRepository[T](u.DB())
	cache.Store(typeName, newRepo)
	return newRepo
}

func TryGetDatabyRepo[T any](
	ctx context.Context,
	repo *repository.BaseRepository[T],
	errorMsg string,
	httpError *int,
) ([]T, error, *int) {

	list, err := repo.FindAll(ctx, nil)
	if err != nil {
		log.Printf("❌ %s: %v", errorMsg, err)
		*httpError = http.StatusBadGateway
		return nil, fmt.Errorf("❌ %s", errorMsg), httpError
	}
	return list, nil, nil
}

/*

func TryFindOneByQuery[T any](
	ctx context.Context,
	repo *repository.BaseRepository[T],
	query string,
	args []interface{},
	errorMsg string,
	httpError *int,
) (*T, error, *int) {
	entity, err := repo.FindOneByQuery(ctx, query, args...)
	if err != nil {
		log.Printf("❌ %s: %v", errorMsg, err)
		*httpError = http.StatusBadGateway
		return nil, fmt.Errorf("❌ %s", errorMsg), httpError
	}
	return entity, nil, nil
}

*/

/*

func ExistsInList[T any](list []T, predicate func(T) bool) bool {
	return linq.From(list).AnyWith(func(i interface{}) bool {
		return predicate(i.(T))
	})
}

*/
