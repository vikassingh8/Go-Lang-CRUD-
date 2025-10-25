package sqlite

import (
	"database/sql"
	"fmt"

	"github.com/vikassingh8/Go/internal/config"
	types "github.com/vikassingh8/Go/internal/type"
	_ "modernc.org/sqlite" // pure-Go driver
)

type SQLiteStorage struct {
	DB *sql.DB
}

func New(conf *config.Config) (*SQLiteStorage, error) {
	db, err := sql.Open("sqlite", conf.StoragePath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		age INTEGER NOT NULL
	);`)
	if err != nil {
		return nil, err
	}

	return &SQLiteStorage{DB: db}, nil
}

func (s *SQLiteStorage) CreateStudent(name string, age int) (int, error) {
	stm, err := s.DB.Prepare("INSERT INTO students (name, age) VALUES (?, ?)")
	if err != nil {
		return 0, err
	}
	defer stm.Close()

	result, err := stm.Exec(name, age)
	if err != nil {
		return 0, err
	}
	id64, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id64), nil


}

func (s *SQLiteStorage) GetByID(id int) (types.Student, error) {
	var student types.Student
	stm, err := s.DB.Prepare("SELECT id, name, age FROM students WHERE id = ?")
	if err != nil {
		return student, err
	}
	defer stm.Close()

	err = stm.QueryRow(id).Scan(&student.ID, &student.Name, &student.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return student, fmt.Errorf("no student found with id %d", id)
		}
		return student, fmt.Errorf("error querying student by id: %w", err)
	}
	return student, nil
	}