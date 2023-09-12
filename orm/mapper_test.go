package orm_test

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"testing"

	helperModel "git.innovasive.co.th/backend/models"
	"git.innovasive.co.th/backend/psql"
	"git.innovasive.co.th/backend/psql/orm"
	"github.com/BlackMocca/sqlx"
	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/assert"
	"gopkg.in/DATA-DOG/go-sqlmock.v2"
)

type Order struct {
	TableName struct{}               `json:"-" db:"orders" pk:"ID"`
	ID        *uuid.UUID             `json:"id" db:"id" type:"uuid"`
	Type      string                 `json:"type" db:"type" type:"string"`
	Name      string                 `json:"name" db:"name" type:"string"`
	Ppu       float64                `json:"ppu" db:"ppu" type:"float64"`
	Status    int                    `json:"status" db:"status" type:"int32"`
	Enable    bool                   `json:"enable" db:"enable" type:"bool"`
	OrderDate *helperModel.Date      `json:"order_date" db:"order_date" type:"date"`
	CreatedAt *helperModel.Timestamp `json:"created_at" db:"created_at" type:"timestamp"`

	Toppings []*Topping `json:"toppings" db:"-" fk:"fk_field1:ID,fk_field2:OrderId"`
	Batters  []*Batter  `json:"batters" db:"-" fk:"fk_field1:ID,fk_field2:OrderId"`
}

type Batter struct {
	TableName struct{}   `json:"-" db:"batters" pk:"ID"`
	ID        string     `json:"id" db:"id" type:"string"`
	Type      string     `json:"type" db:"type" type:"string"`
	OrderId   *uuid.UUID `json:"-" db:"order_id" type:"uuid"`
}

type Topping struct {
	TableName struct{}   `json:"-" db:"toppings" pk:"ID"`
	ID        int        `json:"id" db:"id" type:"int32"`
	Type      string     `json:"type" db:"type" type:"string"`
	OrderId   *uuid.UUID `json:"order_id" db:"order_id" type:"uuid"`
}

func (t Topping) String() string {
	bu, _ := json.Marshal(t)
	return string(bu)
}

func TestMapper(t *testing.T) {
	var getData = func(t *testing.T, path string) []*Order {
		bu, err := ioutil.ReadFile(path)
		if err != nil {
			t.Error(err)
		}
		var orders = []*Order{}
		if err := json.Unmarshal(bu, &orders); err != nil {
			t.Error(err)
		}
		return orders
	}

	var runQuery = func(t *testing.T, client *psql.Client, sql string) []*Order {
		rows, err := client.GetClient().Queryx(sql)
		if err != nil {
			t.Error(err)
		}
		defer rows.Close()
		mapper, err := orm.Orm(new(Order), rows)
		if err != nil {
			t.Error(err)
		}
		return mapper.GetData().([]*Order)
	}

	// t.Run("success_with_order_struct_only", func(t *testing.T) {
	// 	orders := getData(t, "../testdata/orders.json")
	// 	db, dbmock, err := sqlmock.New()
	// 	if err != nil {
	// 		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	// 	}

	// 	sqlxDB := sqlx.NewDb(db, "sqlmock")
	// 	defer db.Close()

	// 	client := new(psql.Client)
	// 	client.SetDB(sqlxDB)

	// 	rows := sqlmock.NewRows([]string{
	// 		"orders.id", "orders.type", "orders.name", "orders.ppu", "orders.status", "orders.enable", "orders.order_date", "orders.created_at",
	// 	})

	// 	for _, order := range orders {
	// 		rows.AddRow(
	// 			order.ID, order.Type, order.Name, order.Ppu, order.Status, order.Enable, order.OrderDate.String(), order.CreatedAt.String(),
	// 		)
	// 	}

	// 	sql := `SELECT (.+) orders`
	// 	dbmock.ExpectQuery(sql).WillReturnRows(rows)

	// 	epOrders := runQuery(t, client, sql)
	// 	assert.Equal(t, len(epOrders), len(orders))

	// 	for index := range epOrders {
	// 		assert.Equal(t, epOrders[index].ID, orders[index].ID)
	// 		assert.Equal(t, epOrders[index].Name, orders[index].Name)
	// 		assert.Equal(t, epOrders[index].Ppu, orders[index].Ppu)
	// 		assert.Equal(t, epOrders[index].Status, orders[index].Status)
	// 		assert.Equal(t, epOrders[index].Type, orders[index].Type)
	// 		assert.Equal(t, epOrders[index].Enable, orders[index].Enable)
	// 		assert.Equal(t, epOrders[index].CreatedAt.String(), orders[index].CreatedAt.String())
	// 		assert.Equal(t, epOrders[index].OrderDate.String(), orders[index].OrderDate.String())

	// 		assert.NotNil(t, epOrders[index].ID)
	// 		assert.NotZero(t, epOrders[index].Name)
	// 		assert.NotZero(t, epOrders[index].Ppu)
	// 		assert.NotZero(t, epOrders[index].Status)
	// 		assert.NotZero(t, epOrders[index].Type)
	// 		assert.NotZero(t, epOrders[index].Enable)
	// 		assert.NotNil(t, epOrders[index].CreatedAt.String())
	// 		assert.NotNil(t, epOrders[index].OrderDate.String())
	// 	}
	// })

	t.Run("success_with_order_left_join_topping", func(t *testing.T) {
		orders := getData(t, "../testdata/orders.json")
		db, dbmock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
		}

		sqlxDB := sqlx.NewDb(db, "sqlmock")
		defer db.Close()

		client := new(psql.Client)
		client.SetDB(sqlxDB)

		rows := sqlmock.NewRows([]string{
			"orders.id", "orders.type", "orders.name", "orders.ppu", "orders.status", "orders.enable", "orders.order_date", "orders.created_at",
			"toppings.id", "toppings.type", "toppings.order_id",
		})

		for _, order := range orders {
			rows.AddRow(
				order.ID, order.Type, order.Name, order.Ppu, order.Status, order.Enable, order.OrderDate.String(), order.CreatedAt.String(),
				nil, nil, nil,
			)
			if len(order.Toppings) > 0 {
				for _, topping := range order.Toppings {
					rows.AddRow(
						order.ID, order.Type, order.Name, order.Ppu, order.Status, order.Enable, order.OrderDate.String(), order.CreatedAt.String(),
						topping.ID, topping.Type, order.ID,
					)
				}
			}
		}

		sql := `SELECT (.+) orders`
		dbmock.ExpectQuery(sql).WillReturnRows(rows)

		epOrders := runQuery(t, client, sql)
		assert.Equal(t, len(epOrders), len(orders))

		for index := range epOrders {
			fmt.Println(epOrders[index].ID)
			assert.Equal(t, epOrders[index].ID.String(), orders[index].ID.String())
			assert.Equal(t, epOrders[index].Name, orders[index].Name)
			assert.Equal(t, epOrders[index].Ppu, orders[index].Ppu)
			assert.Equal(t, epOrders[index].Status, orders[index].Status)
			assert.Equal(t, epOrders[index].Type, orders[index].Type)
			assert.Equal(t, epOrders[index].Enable, orders[index].Enable)
			assert.Equal(t, epOrders[index].CreatedAt.String(), orders[index].CreatedAt.String())
			assert.Equal(t, epOrders[index].OrderDate.String(), orders[index].OrderDate.String())

			assert.NotNil(t, epOrders[index].ID)
			assert.NotZero(t, epOrders[index].Name)
			assert.NotZero(t, epOrders[index].Ppu)
			assert.NotZero(t, epOrders[index].Status)
			assert.NotZero(t, epOrders[index].Type)
			assert.NotZero(t, epOrders[index].Enable)
			assert.NotNil(t, epOrders[index].CreatedAt.String())
			assert.NotNil(t, epOrders[index].OrderDate.String())
			switch index {
			case 2:
				assert.Len(t, epOrders[index].Toppings, 0)
			default:
				fmt.Println(epOrders[index].Toppings)
				fmt.Println(orders[index].Toppings)
				assert.Greater(t, len(epOrders[index].Toppings), 0)
				assert.Equal(t, len(epOrders[index].Toppings), len(orders[index].Toppings))
				for toppingIndex := range orders[index].Toppings {
					assert.Equal(t, orders[index].Toppings[toppingIndex].ID, epOrders[index].Toppings[toppingIndex].ID)
					assert.Equal(t, orders[index].Toppings[toppingIndex].Type, epOrders[index].Toppings[toppingIndex].Type)
				}
			}
		}
	})

}
