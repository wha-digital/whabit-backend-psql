package psql

import (
	"github.com/jmoiron/sqlx"
	pg "github.com/lib/pq"
)

type Client struct {
	db            *sqlx.DB
	connectionURI string
}

func NewPsqlConnection(connectionStr string) (*Client, error) {
	addr, err := pg.ParseURL(connectionStr)
	if err != nil {
		return nil, err
	}

	db, err := sqlx.Connect("postgres", addr)
	if err != nil {
		return nil, err
	}

	return &Client{
		db:            db,
		connectionURI: connectionStr,
	}, nil
}

func (c *Client) GetClient() *sqlx.DB {
	return c.db
}

func (c *Client) GetConnectionURI() string {
	return c.connectionURI
}

func (c *Client) SetDB(db *sqlx.DB) {
	c.db = db
}
