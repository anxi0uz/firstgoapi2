package storage

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
)

func Newconnect(connstring string) (*pgx.Conn, error) {
	conn, err := pgx.Connect(context.Background(), connstring)
	if err != nil {
		log.Fatal(err.Error())
		return nil, errors.New("Error connecting to db")
	}
	return conn, err
}
