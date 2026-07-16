package repository

import (
	"database/sql"
	"errors"
	"time"
)

type SQLiteRepository struct {
	Conn *sql.DB
}

func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{
		Conn: db,
	}
}

func (repository *SQLiteRepository) Migrate() error {
	myQuery := `
	CREATE TABLE if not exists records(
	id integer primary key AUTOINCREMENT,
	record_date integer not null,
	precipitation integer not null,
	max_temperature integer not null,
	min_temperature integer not null,
	humidity integer not null)`

	_, err := repository.Conn.Exec(myQuery)
	return err
}

func (repository *SQLiteRepository) insertRecord(record Record) (*Record, error) {
	myQuery := "INSERT INTO records (record_date, precipitation, max_temperature, min_temperature, humidity) values (?,?,?,?,?)"

	response, err := repository.Conn.Exec(myQuery, record.Date.Unix(), record.Precipitation, record.MaxTemp, record.MinTemp, record.Humidity)
	if err != nil {
		return nil, err
	}

	id, err := response.LastInsertId()
	if err != nil {
		return nil, err
	}

	record.ID = id
	return &record, nil
}

func (repository *SQLiteRepository) ViewAllRecords() ([]Record, error) {
	myQuery := "SELECT id, record_date, precipitation, max_temperature, min_temperature, humidity FROM records ORDER BY record_date"

	rows, err := repository.Conn.Query(myQuery)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var allRecords []Record

	for rows.Next() {
		var column Record
		var unixTime int64
		err := rows.Scan(
			&column.ID,
			&unixTime,
			&column.Precipitation,
			&column.MaxTemp,
			&column.MinTemp,
			&column.Humidity,
		)
		if err != nil {
			return nil, err
		}
		column.Date = time.Unix(unixTime, 0)
		allRecords = append(allRecords, column)
	}
	return allRecords, nil
}

func (repository *SQLiteRepository) ViewOneRecord(id int64) (*Record, error) {

	/*err := errors.New("id does not exist")
	if id == 0 {
		return nil, err
	}*/

	row := repository.Conn.QueryRow("SELECT id, record_date, precipitation, max_temperature, min_temperature, humidity FROM records WHERE id = ?", id)

	var column Record
	var unixTime int64

	err := row.Scan(
		&column.ID,
		&unixTime,
		&column.Precipitation,
		&column.MaxTemp,
		&column.MinTemp,
		&column.Humidity,
	)

	if err != nil {
		return nil, err
	}

	column.Date = time.Unix(unixTime, 0)
	return &column, nil

}

func (repository *SQLiteRepository) UpdateRecord(id int64, newRecord Record) error {

	err := errors.New("id does not exist")
	if id == 0 {
		return err
	}

	myQuery := "UPDATE records SET record_date = ?, precipitation = ?, max_temperature =? , min_temperature = ?, humidity = ? WHERE id = ?"

	response, err := repository.Conn.Exec(myQuery, newRecord.Date.Unix(), newRecord.Precipitation, newRecord.MaxTemp, newRecord.MinTemp, newRecord.Humidity, id)

	if err != nil {
		return err
	}

	rowNumber, err := response.RowsAffected()
	if err != nil {
		return err
	}

	if rowNumber == 0 {
		return errUpdateFailed
	}
	return nil
}

func (repository *SQLiteRepository) DeleteRecord(id int64) error {
	err := errors.New("id does not exist")
	if id == 0 {
		return err
	}

	response, err := repository.Conn.Exec("DELETE FROM records WHERE id =?", id)
	if err != nil {
		return err
	}

	rowNumber, err := response.RowsAffected()
	if err != nil {
		return err
	}
	if rowNumber == 0 {
		return errDeleteFailed
	}
	return nil

}
