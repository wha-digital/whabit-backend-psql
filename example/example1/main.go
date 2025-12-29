package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"

	"github.com/BlackMocca/sqlx"
	"github.com/emirpasic/gods/maps/hashmap"
	"github.com/gofrs/uuid/v5"
	"github.com/spf13/cast"
	helperModel "github.com/wha-digital/whabit-backend-models"
	"github.com/wha-digital/whabit-backend-psql"
	"github.com/wha-digital/whabit-backend-psql/orm"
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
	ChefID    helperModel.ZeroUUID   `json:"-" db:"chef_id" type:"zerouuid"`

	Chef     *Chef      `json:"chef" db:"-" fk:"fk_field1:ChefID,fk_field2:ID"`
	Toppings []*Topping `json:"toppings" db:"-" fk:"fk_field1:ID,fk_field2:OrderId"`
	Batters  []*Batter  `json:"batters" db:"-" fk:"fk_field1:ID,fk_field2:OrderId"`
	Total    int        `json:"total" db:"-"`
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

type Chef struct {
	TableName struct{}   `json:"-" db:"chefs" pk:"ID"`
	ID        *uuid.UUID `json:"id" db:"id" type:"uuid"`
	Name      string     `json:"name" db:"name" type:"string"`
}

func (t Order) String() string {
	bu, _ := json.Marshal(t)
	return string(bu)
}
func (t Batter) String() string {
	bu, _ := json.Marshal(t)
	return string(bu)
}
func (t Topping) String() string {
	bu, _ := json.Marshal(t)
	return string(bu)
}
func (t Chef) String() string {
	bu, _ := json.Marshal(t)
	return string(bu)
}

var getData = func(path string) []*Order {
	bu, err := ioutil.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var orders = []*Order{}
	if err := json.Unmarshal(bu, &orders); err != nil {
		panic(err)
	}
	return orders
}

func getPsqlClient() (*psql.Client, sqlmock.Sqlmock) {
	db, dbmock, err := sqlmock.New()
	if err != nil {
		panic("an error was not expected when opening a stub database connection")
	}

	sqlxDB := sqlx.NewDb(db, "sqlmock")

	client := new(psql.Client)
	client.SetDB(sqlxDB)
	return client, dbmock
}

func setMockingRows(orders []*Order, dbmock sqlmock.Sqlmock) {
	rows := sqlmock.NewRows([]string{
		"orders.id", "orders.type", "orders.name", "orders.ppu", "orders.status", "orders.enable", "orders.order_date", "orders.created_at", "orders.chef_id",
		"toppings.id", "toppings.type", "toppings.order_id",
		"batters.id", "batters.type", "batters.order_id",
		"chefs.id", "chefs.name", "chefs.order_id",
		"total",
	})

	for _, order := range orders {
		var chefId *uuid.UUID
		var chefName *string
		if order.Chef != nil {
			chefId = order.Chef.ID
			chefName = &order.Chef.Name
		}
		rows.AddRow(
			order.ID, order.Type, order.Name, order.Ppu, order.Status, order.Enable, order.OrderDate.String(), order.CreatedAt.String(), chefId,
			nil, nil, nil,
			nil, nil, nil,
			chefId, chefName, order.ID,
			order.Total,
		)
		if len(order.Toppings) > 0 {
			for _, topping := range order.Toppings {
				rows.AddRow(
					order.ID, order.Type, order.Name, order.Ppu, order.Status, order.Enable, order.OrderDate.String(), order.CreatedAt.String(), chefId,
					topping.ID, topping.Type, order.ID,
					nil, nil, nil,
					chefId, chefName, order.ID,
					order.Total,
				)
			}
		}
		if len(order.Batters) > 0 {
			for _, item := range order.Batters {
				rows.AddRow(
					order.ID, order.Type, order.Name, order.Ppu, order.Status, order.Enable, order.OrderDate.String(), order.CreatedAt.String(), chefId,
					nil, nil, nil,
					item.ID, item.Type, order.ID,
					chefId, chefName, order.ID,
					order.Total,
				)
			}
		}
	}
	sql := `SELECT (.+) orders`
	dbmock.ExpectQuery(sql).WillReturnRows(rows)
}

func getMockData() []*Order {
	return getData("../../testdata/orders.json")
}

func main() {
	mockOrders := getMockData()
	/* เป็นการจำลอง สถานการณืว่าเชื่อมต่อ database แล้วเท่านั้น */
	client, dbmock := getPsqlClient()
	defer client.GetClient().Close()
	setMockingRows(mockOrders, dbmock)

	/* query ตาม ปกติ */
	/*
		SELECT
			"orders.id", "orders.type", "orders.name", "orders.ppu", "orders.status", "orders.enable", "orders.order_date", "orders.created_at", "orders.chef_id",
			"toppings.id", "toppings.type", "toppings.order_id",
			"batters.id", "batters.type", "batters.order_id",
			"chefs.id", "chefs.name", "chefs.order_id",
	*/
	sql := fmt.Sprintf(
		`
			SELECT
				%s,
				%s,
				%s,
				%s
			FROM
				orders
			LEFT JOIN
				chefs
			ON
				orders.chef_id = chefs.id
			LEFT JOIN
				batters
			ON
				orders.id = batters.order_id
			LEFT JOIN
				toppings
			ON
				orders.id = toppings.order_id
		`,
		orm.GetSelector(Order{}),
		orm.GetSelector(Topping{}),
		orm.GetSelector(Batter{}),
		orm.GetSelector(Chef{}),
	)
	rows, err := client.GetClient().Queryx(sql)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	/* เรียก ฟังก์ชันเดียว ข้างใน left join ให้แล้ว */
	mapper, err := orm.Orm(new(Order), rows, orm.NewMapperOption().SetIterationHashMapWithColumns([]string{"orders.id"}, []string{"total"}))
	// mapper, err := orm.Orm(new(Order), rows, orm.NewMapperOption().SetIterationHashMapWithModel(new(Order), []string{"total"}))
	if err != nil {
		panic(err)
	}
	m := mapper.GetIterationHashMap()
	orders := mapper.GetData().([]*Order)
	for index, _ := range orders {
		rawData, _ := m.Get(orders[index].ID.String())
		data := rawData.(*hashmap.Map)
		total, _ := data.Get("total")
		orders[index].Total = cast.ToInt(total)
		fmt.Println(orders[index].Total)
	}
	fmt.Println(orders)

}
