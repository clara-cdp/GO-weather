package repository

import (
	"errors"
	"time"
)

var (
	errUpdateFailed = errors.New("update error")
	errDeleteFailed = errors.New("Deleting error")
)

type Repository interface {
	Migrate() error
	insertRecord(record Record) (*Record, error)
	ViewAllRecords() ([]Record, error)
	ViewOneRecord(id int64) (*Record, error)
	UpdateRecord(id int64, newRecord Record) error
	DeleteRecord(id int64) error
}

type Record struct {
	ID            int64     `json:"id"`
	Date          time.Time `json:"record_date"`
	Precipitation int       `json:"precipitation"`
	MaxTemp       int       `json:"max_temperature"`
	MinTemp       int       `json:"min_temperature"`
	Humidity      int       `json:"humidity"`
}
