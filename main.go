package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	sqlbuilder "github.com/huandu/go-sqlbuilder"
	_ "github.com/microsoft/go-mssqldb"
)

type QueryResult[T any] struct {
	Names []string
	Rows  []T
}

type Client struct {
	Id       int    `name:"clients.client_id" table:"clients" alias:"Код" type:"int"`
	FullName string `name:"clients.full_name_client" alias:"Полное имя"`
	Phone    string `name:"clients.phone" alias:"Номер телефона"`
	Email    string `name:"clients.email" alias:"Электронная почта"`
}

var all_client_query = GetAllQuery[Client]()

type Car struct {
	Id           int    `name:"cLients_cars.client_car_id" table:"cLients_cars" alias:"Код" type:"int"`
	CarTypeId    int    `name:"cLients_cars.car_id" ignore:"true" alias:"Код машины" type:"int"`
	Brand        string `name:"cars.car_brand" join:"cars ON cars.cars_id = cLients_cars.car_id" alias:"Марка"`
	Name         string `name:"cars.car_name" join:"cars ON cars.cars_id = cLients_cars.car_id" alias:"Модель"`
	OwnerId      int    `name:"cLients_cars.client_id" alias:"Код клиента" ignore:"true"`
	OwnerName    string `name:"clients.full_name_client" join:"clients ON clients.client_id = cLients_cars.client_id" alias:"Имя клиента" type:"int"`
	Vin          string `name:"cLients_cars.vin" alias:"VIN"`
	License      string `name:"cLients_cars.license_plate" alias:"Гос. номер"`
	Year         int    `name:"cLients_cars.car_year" alias:"Год выпуска" type:"int"`
	Mileage      int    `name:"cLients_cars.mileage" alias:"Пробег" type:"int"`
	Transmission string `name:"cars.transmission" join:"cars ON cars.cars_id = cLients_cars.car_id" alias:"Трансмиссия"`
	Privod       string `name:"cars.privod" join:"cars ON cars.cars_id = cLients_cars.car_id" alias:"Привод"`
	Generation   string `name:"cars.generation" join:"cars ON cars.cars_id = cLients_cars.car_id" alias:"Поколение"`
}

var all_car_query = GetAllQuery[Car]()

type Order struct {
	Id           int    `name:"clients_orders.order_id" alias:"Код" type:"int"`
	ClientId     int    `name:"clients_orders.client_id" alias:"Код клиента" ignore:"true" type:"int"`
	ClientName   string `name:"clients.full_name_client" join:"clients ON clients.client_id = clients_orders.client_id" alias:"Имя клиента"`
	CarId        int    `name:"clients_orders.client_car_id" alias:"Код машины" ignore:"true" type:"int"`
	CarName      string `name:"cars.car_name" special:"CONCAT(cars.car_brand, ' ', cars.car_name)" join:"cLients_cars ON cLients_cars.client_car_id = clients_orders.client_car_id, cars ON cars.cars_id = cLients_cars.car_id" alias:"Автомобиль" `
	CarBrand     string `name:"cars.car_brand" ignote:"true" join:"cLients_cars ON cLients_cars.client_car_id = clients_orders.client_car_id, cars ON cars.cars_id = cLients_cars.car_id" alias:"Автомобиль" `
	EmployeeId   int    `name:"clients_orders.employee_id" alias:"Код сотрудника" ignore:"true" type:"int"`
	EmployeeName string `name:"employees.full_name_employee" join:"employees ON employees.employee_id = clients_orders.employee_id" alias:"Имя сотрудника"`
	OrderDate    string `name:"clients_orders.order_date" alias:"Дата" type:"date"`
	StatusId     int    `name:"clients_orders.status_id" alias:"Код статуса" ignore:"true"`
	Status       string `name:"service_statuses.status_name" alias:"Статус" join:"service_statuses ON service_statuses.status_id = clients_orders.status_id"`
}

var all_order_query = GetAllQuery[Order]()

type Employee struct {
	Id         int    `name:"employees.employee_id" alias:"Код"`
	FullName   string `name:"employees.full_name_employee" alias:"ФИО"`
	PositionId int    `name:"employees.position_id" alias:"Код Должности"`
	Position   string `ignore:"true" name:"positions.position_name" alias:"Должность" join:"positions ON positions.position_id = employees.position_id"`
	Salary     string `name:"positions.salary" alias:"Зарплата" join:"positions ON positions.position_id = employees.position_id"`
	Phone      string `name:"employees.phone" alias:"Номер телефона"`
	Email      string `name:"employees.email" alias:"Электронная почта"`
	HireDate   string `name:"CONVERT(VARCHAR(30), employees.hire_date, 104)" alias:"Дата приема"`
}

var all_employees_query = GetAllQuery[Employee]()

type ServiceStatus struct {
	Id   int    `name:"service_statuses.status_id" alias:"Код"`
	Name string `name:"service_statuses.status_name" alias:"Статус"`
}

var all_s_statuses_query = GetAllQuery[ServiceStatus]()

type ServiceOrder struct {
	Id            int    `name:"services_in_orders.service_in_order_id" alias:"Код" type:"int"`
	OrderId       int    `name:"services_in_orders.order_id" alias:"Код заказа"`
	ServiceTypeId int    `name:"services_in_orders.service_id" alias:"Код услуги" ignore:"true" type:"int"`
	ServiceName   string `name:"services_types.service_type_name" join:"services_types ON services_types.service_id = services_in_orders.service_id" alias:"Услуга"`
	ApxTime       int    `name:"services_types.aproximate_time_minutes" join:"services_types ON services_types.service_id = services_in_orders.service_id" alias:"Среднее время выполнения" type:"int"`
	Quantity      int    `name:"services_in_orders.quantity" alias:"Количество" type:"int"`
	StatusId      int    `name:"services_in_orders.status_id" alias:"Код статуса" ignore:"true"`
	Status        string `name:"service_statuses.status_name" alias:"Статус" join:"service_statuses ON service_statuses.status_id = services_in_orders.status_id"`
	DateStart     string `name:"services_in_orders.date_start" alias:"Дата начала выполнения" type:"date"`
	DateEnd       string `name:"services_in_orders.date_end" alias:"Дата конца выполнения" type:"date"`
	PriceId       int    `name:"service_prices.service_price_id" alias:"Код цены" ignore:"true" join:"service_prices ON service_prices.service_id = services_in_orders.service_id" type:"int"`
	Price         int    `name:"service_prices.price" alias:"Цена" join:"service_prices ON service_prices.service_id = services_in_orders.service_id" type:"int"`
}

type ServiceTypes struct {
	Id          int    `name:"services_types.service_id" alias:"Код услуги" type:"int"`
	ServiceName string `name:"services_types.service_type_name" alias:"Услуга"`
}
var all_service_types_query = GetAllQuery[ServiceTypes]()

func GetTable[T any]() string {
	var t T
	tag := strings.Split(reflect.TypeOf(t).Field(0).Tag.Get("name"), ".")[0]
	return tag
}

func GetAllQuery[T any]() string {
	query, _ := NewQueryBuilder[T](db, GetTable[T]()).FindAll().Build()
	return query
}

func ScanRow[T any](rows *sql.Rows, cols []string) (T, error) {
	var output T
	v := reflect.ValueOf(&output).Elem()
	t := v.Type()

	fieldMap := make(map[string]reflect.Value)
	for i := range v.NumField() {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		var field_name string

		field_name = field.Tag.Get("alias")
		if field_name == "" {
			field_name = field.Tag.Get("name")
			if field_name == "" {
				field_name = field.Name
			}
		}
		if field.Tag.Get("ignore") == "true" {
			field_name += " ignore"
		}

		fieldMap[strings.ToLower(field_name)] = v.Field(i)
	}

	dest := make([]any, len(cols))
	for i, colName := range cols {
		if fieldVal, ok := fieldMap[strings.ToLower(colName)]; ok {
			dest[i] = fieldVal.Addr().Interface()
		} else {
			var ignore any
			dest[i] = &ignore
		}
	}

	if err := rows.Scan(dest...); err != nil {
		return output, err
	}

	return output, nil
}

type QueryBuilder[T any] struct {
	DB        *sql.DB
	TableName string
}

func NewQueryBuilder[T any](db *sql.DB, tableName string) *QueryBuilder[T] {
	return &QueryBuilder[T]{DB: db, TableName: tableName}
}

func (qb *QueryBuilder[T]) FindAll() *sqlbuilder.SelectBuilder {
	var schema T
	t := reflect.TypeOf(schema)

	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	var columns []string
	joins := make(map[string]bool)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		if !field.IsExported() {
			continue
		}

		nameTag := field.Tag.Get("name")
		if nameTag == "" {
			nameTag = field.Name
		}
		if field.Tag.Get("type") == "date" {
			nameTag = fmt.Sprintf("CONVERT(VARCHAR(30), %s, 104)", nameTag)
		}
		special := field.Tag.Get("special")
		if special != "" {
			nameTag = special
		}

		var alias string

		alias = field.Tag.Get("alias")
		if alias == "" {
			alias = field.Name
		}
		//log.Println(alias)
		if field.Tag.Get("ignore") == "true" {
			alias += " ignore"
		}
		//log.Println(alias)
		colSelect := fmt.Sprintf(`%s AS "%s"`, nameTag, alias)

		columns = append(columns, colSelect)

		if joinTag := strings.Split(field.Tag.Get("join"), ", "); joinTag[0] != "" {
			for _, tag := range joinTag {
				joins[tag] = true
			}
		}
	}

	query := sqlbuilder.Select(strings.Join(columns, ", ")).From(qb.TableName)

	for joinClause := range joins {
		query.Join(joinClause)
	}

	//fmt.Printf("Generated SQL: %s\n", query) 	query.SetFlavor(sqlbuilder.SQLServer)
	return query

}

var db *sql.DB
var templates = template.Must(template.New("").Funcs(funcs).ParseGlob("templates/*.html"))
var funcs = map[string]any{
	"is_ignore": func(field_name string) bool {
		return strings.HasSuffix(field_name, "ignore")
	},
}

func connectDatabase() {
	options := "server=localhost;database=AutoRepairShopDB;trusted_connection=yes;encrypt=disable"

	var err error
	db, err = sql.Open("sqlserver", options)
	if err != nil {
		log.Fatalf("ошибка при открытии соединения: %v", err)
	}

	if err = db.Ping(); err != nil {
		db.Close()
		log.Fatalf("не удалось подключиться к БД: %v", err)
	}

	fmt.Println("Подключение к SQL Server установлено")
}

func closeDatabase() {
	if err := db.Close(); err != nil {
		log.Println("ошибка при закрытии БД:", err)
	}
}

func getRows[T any](query string, args ...any) (*QueryResult[T], error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := &QueryResult[T]{}
	result.Names = cols
	for rows.Next() {
		record, err := ScanRow[T](rows, cols)
		if err != nil {
			return nil, err
		}
		result.Rows = append(result.Rows, record)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	} else {
		return result, nil
	}

}

func execQueryForEdit[T any](template string, query string, w http.ResponseWriter, args ...any) {
	data := make(map[string]any)

	res_query, err := getRows[T](query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data["main"] = res_query
	client_query, err := getRows[Client](all_client_query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data["clients"] = client_query
	car_query, err := getRows[Car](all_car_query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data["cars"] = car_query
	employee_query, err := getRows[Employee](all_employees_query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data["employees"] = employee_query
	status_query, err := getRows[ServiceStatus](all_s_statuses_query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data["statuses"] = status_query
	service_query, err := getRows[ServiceTypes](all_service_types_query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data["service"] = service_query

	if err := templates.ExecuteTemplate(w, template, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println(err)

	}
}
func execQuery[T any](template string, query string, w http.ResponseWriter, args ...any) {

	data, err := getRows[T](query, args...)
	if err != nil {
		
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := templates.ExecuteTemplate(w, template, data); err != nil {
		fmt.Println("zzz")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println(err)
	}
}
func list_router[T any](w http.ResponseWriter, r *http.Request) {
	var t T
	query := NewQueryBuilder[T](db, GetTable[T]()).FindAll()
	sql, _ := query.Build()
	execQuery[T](reflect.TypeOf(t).Name()+"_list", sql, w)
}

func card_router[T any](tempalteName string, whereField string, additionalSql ...string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		query := NewQueryBuilder[T](db, GetTable[T]()).FindAll()
		var t T
		var name string
		if whereField != "" {
			name = whereField
		} else {
			name = reflect.TypeOf(t).Field(0).Tag.Get("name")
		}
		var template string
		if tempalteName == "" {
			template = reflect.TypeOf(t).Name()
		} else {
			template = tempalteName
		}
		fmt.Println(template)
		query.Where(query.Equal(name, id))
		if additionalSql != nil {
			query.SQL(strings.Join(additionalSql, " "))
		}
		query.SetFlavor(sqlbuilder.SQLServer)
		sql, args := query.Build()
		fmt.Println(sql, args)
		fmt.Println()
		//fmt.Println(reflect.TypeOf(t).Name())

		execQuery[T](template, sql, w, args...)
	}
}

func card_router_edit[T any](tempalteName string, whereField string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		query := NewQueryBuilder[T](db, GetTable[T]()).FindAll()
		var t T
		var name string
		if whereField != "" {
			name = whereField
		} else {
			name = reflect.TypeOf(t).Field(0).Tag.Get("name")
		}
		var template string
		if tempalteName == "" {
			template = reflect.TypeOf(t).Name()
		} else {
			template = tempalteName
		}
		
		query.Where(query.Equal(name, id))
		query.SetFlavor(sqlbuilder.SQLServer)
		sql, args := query.Build()
		//fmt.Println(sql)
		//fmt.Println(reflect.TypeOf(t).Name())

		execQueryForEdit[T](template, sql, w, args...)
	}
}

func post_update_handler[T any]() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			fmt.Println(r.Method)
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}

		id := r.PathValue("id")

		var zero T
		t := reflect.TypeOf(zero)
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}

		ub := sqlbuilder.NewUpdateBuilder()
		ub.Update(GetTable[T]())

		for i := 0; i < t.NumField(); i++ {

			f := t.Field(i)
			if !f.IsExported() || f.Tag.Get("join") != "" {
				continue
			}

			col := f.Tag.Get("name")
			if col == "" {
				col = f.Name
			}

			formName := f.Tag.Get("alias")
			if formName == "" {
				formName = f.Name
			}
			fmt.Println(formName)
			raw := r.FormValue(formName)
			if raw == "" {
				continue
			}

			fmt.Println("raw: ", raw)
			var val any
			value_type := f.Tag.Get("Type")
			if value_type == "" {
				value_type = "string"
			}
			switch value_type {
			case "int":
				n, err := strconv.Atoi(raw)
				if err != nil {
					http.Error(w, "bad int value for "+formName, http.StatusBadRequest)
					return
				}

				val = n
			case "date":
				val = sqlbuilder.Build("CONVERT(Date, $?)", raw)
			case "string":
				val = raw
			default:
				val = raw
			}
			ub.SetMore(ub.Assign(col, val))
		}

		firstField := t.Field(0)
		idCol := firstField.Tag.Get("name")
		if idCol == "" {
			idCol = firstField.Name
		}
		ub.Where(ub.Equal(idCol, id))

		ub.SetFlavor(sqlbuilder.SQLServer)
		sqlStr, args := ub.Build()
		fmt.Println(sqlStr, args)
		if _, err := db.Exec(sqlStr, args...); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		redirectTo := strings.TrimSuffix(r.URL.Path, "/edit") + "/"
		fmt.Println(redirectTo)
		http.Redirect(w, r, redirectTo, http.StatusSeeOther)
	}
}
func post_delete_handler[T any]() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			fmt.Println(r.Method)
			return
		}
		var zero T
		t := reflect.TypeOf(zero)
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		id := r.PathValue("id")

		ub := sqlbuilder.NewDeleteBuilder()
		ub.DeleteFrom(GetTable[T]())
		firstField := t.Field(0)
		idCol := firstField.Tag.Get("name")
		if idCol == "" {
			idCol = firstField.Name
		}
		ub.Where(ub.Equal(idCol, id))
		ub.SetFlavor(sqlbuilder.SQLServer)
		sqlStr, args := ub.Build()
		// fmt.Println(sqlStr, args)
		if _, err := db.Exec(sqlStr, args...); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		redirectTo := strings.TrimSuffix(r.URL.Path, ("/delete"))
		if i := strings.LastIndex(redirectTo, "/"); i != -1 {
			redirectTo = redirectTo[:i] + "/"
		}

		http.Redirect(w, r, redirectTo, http.StatusSeeOther)
	}
}

func post_new_handler[T any]() func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			fmt.Println(r.Method)
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}

		var zero T
		t := reflect.TypeOf(zero)
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}

		ub := sqlbuilder.NewInsertBuilder()
		ub.InsertInto(GetTable[T]())

		var values []any

		for i := 0; i < t.NumField(); i++ {

			f := t.Field(i)
			if !f.IsExported() || f.Tag.Get("join") != "" {
				continue
			}

			formName := f.Tag.Get("alias")
			if formName == "" {
				formName = f.Name
			}

			raw := r.FormValue(formName)
			if raw == "" {
				continue
			}

			var val any
			value_type := f.Tag.Get("Type")
			if value_type == "" {
				value_type = "string"
			}
			switch value_type {
			case "int":
				n, err := strconv.Atoi(raw)
				if err != nil {
					http.Error(w, "bad int value for "+formName, http.StatusBadRequest)
					return
				}

				val = n
			case "date":
				val = sqlbuilder.Build("CONVERT(Date, $?)", raw)
			case "string":
				val = raw
			default:
				val = raw
			}

			values = append(values, val)

		}

		ub.Values(values...)

		ub.SetFlavor(sqlbuilder.SQLServer)
		sqlStr, args := ub.Build()
		// fmt.Println(sqlStr, args)
		if _, err := db.Exec(sqlStr, args...); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		redirectTo, res := strings.CutPrefix(r.URL.Path, "/new")
		if !res{
			redirectTo, _ = strings.CutSuffix(r.URL.Path, "/new")
		}
		redirectTo += "/"
		fmt.Println(redirectTo)
		http.Redirect(w, r, redirectTo, http.StatusSeeOther)
	}
}

func main() {
	servicePriceQuery := "AND service_prices.price_change_date = (SELECT MAX(price_change_date) FROM service_prices WHERE service_id = services_types.service_id)"

	connectDatabase()
	defer closeDatabase()
	http.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	//http.HandleFunc("GET /dashboard", clients_list_router)
	//http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {http.Redirect(w, r, "/dashboard", http.StatusSeeOther)})
	http.HandleFunc("GET /clients/", list_router[Client])
	http.HandleFunc("GET /clients/{id}/", card_router[Client]("", ""))
	http.HandleFunc("GET /clients/{id}/edit", card_router_edit[Client]("Client_edit", ""))
	http.HandleFunc("POST /clients/{id}/edit", post_update_handler[Client]())
	http.HandleFunc("POST /client/{id}/delete", post_delete_handler[Client]())
	http.HandleFunc("GET /new/clients", card_router_edit[Client]("Client_new", ""))
	http.HandleFunc("POST /new/clients", post_new_handler[Client]())

	http.HandleFunc("GET /cars/", list_router[Car])
	http.HandleFunc("GET /cars/{id}/", card_router[Car]("", ""))
	http.HandleFunc("GET /cars/{id}/edit", card_router_edit[Car]("Car_edit", ""))
	http.HandleFunc("POST /cars/{id}/edit", post_update_handler[Car]())
	http.HandleFunc("POST /cars/{id}/delete", post_delete_handler[Car]())
	http.HandleFunc("GET /new/cars", card_router_edit[Car]("Car_new", ""))
	http.HandleFunc("POST /new/cars", post_new_handler[Car]())

	http.HandleFunc("GET /client_cars/{id}/", card_router[Car]("Car_list", "cLients_cars.client_id"))

	http.HandleFunc("GET /orders/", list_router[Order])
	http.HandleFunc("GET /orders/{id}/", card_router[Order]("Order", ""))
	http.HandleFunc("GET /orders/{id}/edit/", card_router_edit[Order]("Order_edit", ""))
	http.HandleFunc("POST /orders/{id}/edit", post_update_handler[Order]())
	http.HandleFunc("POST /orders/{id}/delete", post_delete_handler[Order]())
	http.HandleFunc("GET /new/orders", card_router_edit[Order]("Order_new", ""))
	http.HandleFunc("POST /new/orders", post_new_handler[Order]())

	http.HandleFunc("GET /client_orders/{id}/", card_router[Order]("Order_list", "clients_orders.client_id"))
	http.HandleFunc("GET /car_orders/{id}/", card_router[Order]("Order_list", "clients_orders.car_id"))

	http.HandleFunc("GET /orders/{id}/service/", card_router[ServiceOrder]("Service_list", "services_in_orders.order_id", servicePriceQuery))
	//http.HandleFunc("GET /new/services", func(w http.ResponseWriter, r *http.Request) {http.Redirect(w, r, "/dashboard", http.StatusSeeOther)})

	http.HandleFunc("GET /orders/{id}/service/new", card_router_edit[Order]("Service_add", ""))
	http.HandleFunc("POST /orders/{id}/service/new", post_new_handler[ServiceOrder]())

	err := http.ListenAndServe(":8090", nil)
	log.Fatalln(err)

}
