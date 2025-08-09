package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	parc, err := s.db.Exec("INSERT INTO parcel (client, status, address, created_at) VALUES (:client, :status, :address, :createdat)",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("createdat", p.CreatedAt))
	if err != nil {
		return 0, fmt.Errorf("error adding data: %w", err)
	}
	lastID, err := parc.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("id receipt error: %w", err)
	}
	// верните идентификатор последней добавленной записи
	return int(lastID), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	p := Parcel{}
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	row := s.db.QueryRow("SELECT number, client, status, address, created_at FROM parcel WHERE number = :number",
		sql.Named("number", number))
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return Parcel{}, fmt.Errorf("error adding data: %w", err)
	}
	// заполните объект Parcel данными из таблицы
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк

	// заполните срез Parcel данными из таблицы
	var res []Parcel

	rows, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = :client",
		sql.Named("client", client))
	if err != nil {
		return nil, fmt.Errorf("error adding data: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		p := Parcel{}
		err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("data recording error: %w", err)
		}
		res = append(res, p)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("line reading error: %w", err)
	}
	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("UPDATE parcel SET status = :status WHERE number = :number",
		sql.Named("status", status),
		sql.Named("number", number))
	if err != nil {
		return fmt.Errorf("couldn't update status: %w", err)
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	p, err := s.db.Exec("UPDATE parcel SET address = :address WHERE number = :number AND status = :status",
		sql.Named("address", address),
		sql.Named("number", number),
		sql.Named("status", ParcelStatusRegistered))
	if err != nil {
		return fmt.Errorf("couldn't change address: %w", err)
	}
	check, err := p.RowsAffected()
	if err != nil {
		return fmt.Errorf("couldn't get the data: %w", err)
	}
	if check == 0 {
		return fmt.Errorf("can't change address: parcel not found or status is not %s", ParcelStatusRegistered)
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	p, err := s.db.Exec("DELETE FROM parcel WHERE number = :number AND status = :status",
		sql.Named("number", number),
		sql.Named("status", ParcelStatusRegistered))
	if err != nil {
		return fmt.Errorf("couldn't delete data %w", err)
	}
	check, err := p.RowsAffected()
	if err != nil {
		return fmt.Errorf("couldn't get the data: %w", err)
	}
	if check == 0 {
		return fmt.Errorf("can't delete data: not found or status is not %s", ParcelStatusRegistered)
	}
	return nil
}
