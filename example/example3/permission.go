package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"time"

	"github.com/gofrs/uuid/v5"
	"github.com/guregu/null/v6/zero"
	helperModel "github.com/wha-digital/whabit-backend-models"
	"github.com/wha-digital/whabit-backend-psql"
	"github.com/wha-digital/whabit-backend-psql/orm"
)

type Component struct {
	TableName struct{}   `json:"-" db:"permission_component" pk:"Component"`
	Id        *uuid.UUID `json:"id" db:"id" type:"uuid"`
	Name      string     `json:"name" db:"name" type:"string"`
	ApplyOn   string     `json:"apply_on" db:"apply_on" type:"string"`
}

type PermissionComponent struct {
	TableName struct{}   `json:"-" db:"permission_component" pk:"Id"`
	Id        *uuid.UUID `json:"id" db:"id" type:"uuid"`
	Component string     `json:"component" db:"component" type:"string"`
	Name      string     `json:"name" db:"name" type:"string"`
	ApplyOn   string     `json:"apply_on" db:"apply_on" type:"string"`
	Enable    bool       `json:"enable" db:"enable" type:"bool"`
	Roles     []*Role    `json:"roles" db:"-" fk:"relation:many,fk_field1:Id,fk_field2:ComponentId"`

	CreatedAt *helperModel.Timestamp `json:"created_at" db:"created_at" type:"timestamp"`
	UpdatedAt *helperModel.Timestamp `json:"updated_at" db:"updated_at" type:"timestamp"`
}

type PermissionItem struct {
	TableName       struct{}               `json:"-" db:"permission_item" pk:"Id"`
	Id              *uuid.UUID             `json:"id" db:"id" type:"uuid"`
	ComponentId     *uuid.UUID             `json:"component_id" db:"component_id" type:"uuid"`
	ActionCode      string                 `json:"action_code" db:"action_code" type:"string"`
	SecretLevelCode zero.String            `json:"secret_level_code" db:"secret_level_code" type:"zerostring"`
	Name            string                 `json:"name" db:"name" type:"string"`
	Description     zero.String            `json:"description" db:"description" type:"zerostring"`
	SubComponent    string                 `json:"subcomponent" db:"subcomponent" type:"string"`
	CreatedAt       *helperModel.Timestamp `json:"created_at" db:"created_at" type:"timestamp"`
	UpdatedAt       *helperModel.Timestamp `json:"updated_at" db:"updated_at" type:"timestamp"`

	PermissionComponent *PermissionComponent `json:"permission_component" db:"-" fk:"relation:one,fk_field1:ComponentId,fk_field2:Id"`

	RoleId *uuid.UUID `json:"-" db:"role_id" type:"uuid"`
}

type Role struct {
	TableName   struct{}    `json:"-" db:"role" pk:"Id"`
	Id          *uuid.UUID  `json:"id" db:"id" type:"uuid"`
	Name        string      `json:"name" db:"name" type:"string"`
	ComponentId *uuid.UUID  `json:"-" db:"component_id" type:"uuid"`
	Description zero.String `json:"description" db:"description" type:"zerostring"`

	PermissionItems []*PermissionItem `json:"permission_items" db:"-" fk:"relation:many,fk_field1:Id,fk_field2:RoleId"`

	CreatedAt *helperModel.Timestamp `json:"created_at" db:"created_at" type:"timestamp"`
	UpdatedAt *helperModel.Timestamp `json:"updated_at" db:"updated_at" type:"timestamp"`
}

func main() {
	/* เป็นการจำลอง สถานการณืว่าเชื่อมต่อ database แล้วเท่านั้น */
	conn := "postgres://postgres:postgres@127.0.0.1:5432/authorization?sslmode=disable"
	client, err := psql.NewPsqlConnection(conn)
	if err != nil {
		panic(err)
	}
	sql := fmt.Sprintf(
		`
SELECT
        role.id "role.id",role.name "role.name",role.component_id "role.component_id",role.description "role.description",role.created_at "role.created_at",role.updated_at "role.updated_at",
        permission_item.id "permission_item.id",permission_item.component_id "permission_item.component_id",permission_item.action_code "permission_item.action_code",permission_item.secret_level_code "permission_item.secret_level_code",permission_item.name "permission_item.name",permission_item.description "permission_item.description",permission_item.subcomponent "permission_item.subcomponent",permission_item.created_at "permission_item.created_at",permission_item.updated_at "permission_item.updated_at",permission_item.role_id "permission_item.role_id",
        permission_item.permission_component_id "permission_component.id",
        permission_item.component_name "permission_component.component",
        permission_item.component_display_name "permission_component.name",
        permission_item.component_enable "permission_component.enable",
        permission_item.component_apply_on "permission_component.apply_on"
FROM
        user_role
JOIN
        role
ON
        role.id = user_role.role_id
JOIN
        (
                SELECT
                        permission_item.*,
                        role_apply_permission.role_id "role_id",
                        permission_component.id "permission_component_id",
                        permission_component.component "component_name",
                        permission_component.name "component_display_name",
                        permission_component.enable "component_enable",
                        permission_component.apply_on "component_apply_on"
                FROM
                        permission_item
                JOIN
                        role_apply_permission
                ON
                        permission_item.id = role_apply_permission.permission_item_id
                JOIN
                        permission_component
                ON
                        permission_item.component_id = permission_component.id
        ) as permission_item
ON
        user_role.role_id = permission_item.role_id
WHERE
        user_role.user_id::text = '62f63e0f-2009-4921-ad77-2bc8d3086c23'
        AND
        user_role.organize_id::text = 'ca33df3b-46d0-45ad-a34c-11ac9757a2f5'
ORDER BY
        role.order_no ASC,
        permission_item.order_no ASC
		`,
	)
	rows, err := client.GetClient().Queryx(sql)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	/* เรียก ฟังก์ชันเดียว ข้างใน left join ให้แล้ว */
	var start = time.Now()
	mapper, err := orm.Orm(new(Role), rows, orm.NewMapperOption())
	if err != nil {
		panic(err)
	}

	roles := mapper.GetData().([]*Role)
	var end = time.Now()
	fmt.Println("total times", end.Sub(start))

	bu, _ := json.Marshal(roles)
	ioutil.WriteFile("test.json", bu, 0777)
	fmt.Println(roles[0].PermissionItems[0])
}
