package storage
import "github.com/vikassingh8/Go/internal/type"

type Storage interface {
	CreateStudent(name string, age int) (int, error)
	GetByID(id int) (types.Student, error)
}
