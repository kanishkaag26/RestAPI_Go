package sqlite

import (
	"database/sql"
	"fmt"

	"github.com/kanishkaag26/students-api/internal/config"
	"github.com/kanishkaag26/students-api/internal/types"
	_ "github.com/mattn/go-sqlite3"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Sqlite, error) {
	db, err := sql.Open("sqlite3", cfg.Storage_path)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT,
	email TEXT,
    age INTEGER
)`)

	if err != nil {
		return nil, err
	}

	return &Sqlite{
		Db: db,
	}, nil
}

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {
	stmt, err := s.Db.Prepare("INSERT INTO students (name, email, age) VALUES (?, ?, ?)")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(name, email, age)
	if err != nil {
		return 0, err
	}

	lastId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return lastId, nil
}

func (s *Sqlite) GetStudentById(id int64) (types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT * FROM students WHERE id=? LIMIT 1")
	if err != nil {
		return types.Student{}, err
	}

	defer stmt.Close()

	var student types.Student

	err = stmt.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no student found with id %d", id)
		}

		return types.Student{}, fmt.Errorf("query error %w", err)
	}

	return student, nil
}

func (s *Sqlite) GetStudents() ([]types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT id, name, email,age FROM students")
	if err != nil {
		return nil, err
	}

	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var students []types.Student

	for rows.Next() {
		var student types.Student

		err := rows.Scan(&student.Id, &student.Name, &student.Email, &student.Age)
		if err != nil {
			return nil, err
		}

		students = append(students, student)
	}

	return students, nil
}

func (s *Sqlite) DeleteById(id int64) error {
	stmt, err := s.Db.Prepare("DELETE FROM students WHERE id = ?")
	if err != nil {
		return err
	}

	defer stmt.Close()

	res, err := stmt.Exec(id)
	if err != nil {
		return err
	}

	rowsaffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error in getting rows affected %w", err)
	}
	if rowsaffected == 0 {
		return fmt.Errorf("no user found with id %d", id)
	}

	return nil
}

func (s *Sqlite) UpdateById(id int64, name string, email string) (types.Student, error) {
	stmt, err := s.Db.Prepare("UPDATE students SET name=?, email=? WHERE id=?")
	if err != nil {
		return types.Student{}, err
	}

	defer stmt.Close()

	res, err := stmt.Exec(name, email, id)
	if err != nil {
		return types.Student{}, err
	}

	rowsaffected, err := res.RowsAffected()
	if err != nil {
		return types.Student{}, fmt.Errorf("error in getting rowsaffected %w", err)
	}

	if rowsaffected == 0 {
		return types.Student{}, fmt.Errorf("no student found with id %d", id)
	}

	var student types.Student

	stmt2, err := s.Db.Prepare("SELECT id, name, email, age FROM students WHERE id=?")
	if err != nil {
		return types.Student{}, err
	}

	defer stmt2.Close()

	err = stmt2.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)
	if err != nil {
		return types.Student{}, err
	}

	return student, nil
}
