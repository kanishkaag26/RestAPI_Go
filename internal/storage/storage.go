package storage

import "github.com/kanishkaag26/students-api/internal/types"

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64) (types.Student, error)
	GetStudents() ([]types.Student, error)
	DeleteById(id int64) error
	UpdateById(id int64, name string, email string) (types.Student, error)
}
