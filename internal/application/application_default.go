package application

import (
	"app/internal/handler"
	"app/internal/repository"
	"app/internal/service"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-sql-driver/mysql"
)

type ConfigApplicationDefault struct {
	Db   *mysql.Config
	Addr string
}

func NewApplicationDefault(config *ConfigApplicationDefault) *ApplicationDefault {
	defaultCfg := &ConfigApplicationDefault{
		Db:   nil,
		Addr: ":8080",
	}
	if config != nil {
		if config.Db != nil {
			defaultCfg.Db = config.Db
		}
		if config.Addr != "" {
			defaultCfg.Addr = config.Addr
		}
	}

	return &ApplicationDefault{
		cfgDb:   defaultCfg.Db,
		cfgAddr: defaultCfg.Addr,
	}
}

type ApplicationDefault struct {
	cfgDb   *mysql.Config
	cfgAddr string
	db      *sql.DB
	router  *chi.Mux
}

func (a *ApplicationDefault) SetUp() (err error) {
	a.db, err = sql.Open("mysql", a.cfgDb.FormatDSN())
	if err != nil {
		return
	}
	err = a.db.Ping()
	if err != nil {
		return
	}
	rpCustomer := repository.NewCustomersMySQL(a.db)
	rpProduct := repository.NewProductsMySQL(a.db)
	rpInvoice := repository.NewInvoicesMySQL(a.db)
	rpSale := repository.NewSalesMySQL(a.db)

	svCustomer := service.NewCustomersDefault(rpCustomer)
	svProduct := service.NewProductsDefault(rpProduct)
	svInvoice := service.NewInvoicesDefault(rpInvoice)
	svSale := service.NewSalesDefault(rpSale)

	hdCustomer := handler.NewCustomersDefault(svCustomer)
	hdProduct := handler.NewProductsDefault(svProduct)
	hdInvoice := handler.NewInvoicesDefault(svInvoice)
	hdSale := handler.NewSalesDefault(svSale)

	a.router = chi.NewRouter()
	a.router.Use(middleware.Logger)
	a.router.Use(middleware.Recoverer)

	a.router.Route("/customers", func(r chi.Router) {
		r.Get("/", hdCustomer.GetAll())
		r.Post("/", hdCustomer.Create())
		r.Get("/getTotalsByCondition", hdCustomer.GetTotalsByCondition())
		r.Get("/getTopActiveCustomers", hdCustomer.GetTopActiveCustomers())
	})
	a.router.Route("/products", func(r chi.Router) {

		r.Get("/", hdProduct.GetAll())
		r.Post("/", hdProduct.Create())
		r.Get("/getTopProductsSold", hdProduct.GetTopProducts())
	})
	a.router.Route("/invoices", func(r chi.Router) {

		r.Patch("/{id}", hdInvoice.Update())
		r.Get("/", hdInvoice.GetAll())
		r.Post("/", hdInvoice.Create())
	})
	a.router.Route("/sales", func(r chi.Router) {
		r.Get("/", hdSale.GetAll())
		r.Post("/", hdSale.Create())
	})

	return
}

func (a *ApplicationDefault) Run() (err error) {
	defer a.db.Close()

	err = http.ListenAndServe(a.cfgAddr, a.router)
	return
}

func (a *ApplicationDefault) InsertCustomersJSON() error {
	data, err := os.ReadFile("docs/db/json/customers.json")
	if err != nil {
		return fmt.Errorf("error reading JSON file: %w", err)
	}

	var customers []handler.CustomerJSON
	if err := json.Unmarshal(data, &customers); err != nil {
		return fmt.Errorf("error parsing JSON: %w", err)
	}

	stmt, err := a.db.Prepare("INSERT INTO customers (id, first_name, last_name, `condition`) VALUES (?, ?, ?, ?)")
	if err != nil {
		return fmt.Errorf("error preparing statement: %w", err)
	}
	defer stmt.Close()

	for _, c := range customers {
		_, err = stmt.Exec(c.Id, c.FirstName, c.LastName, c.Condition)
		if err != nil {
			log.Printf("Error inserting customer ID %d: %v", c.Id, err)
			return err
		} else {
			fmt.Printf("Inserted customer: %v\n", c)
		}
	}

	return nil
}

func (a *ApplicationDefault) InsertInvoicesJSON() error {
	data, err := os.ReadFile("docs/db/json/invoices.json")
	if err != nil {
		return fmt.Errorf("error reading JSON file: %w", err)
	}

	var invoices []handler.InvoiceJSON
	if err := json.Unmarshal(data, &invoices); err != nil {
		return fmt.Errorf("error parsing JSON: %w", err)
	}

	stmt, err := a.db.Prepare("INSERT INTO invoices (id, datetime, customer_id, total) VALUES (?, ?, ?, ?)")
	if err != nil {
		return fmt.Errorf("error preparing statement: %w", err)
	}
	defer stmt.Close()

	for _, c := range invoices {
		_, err = stmt.Exec(c.Id, c.Datetime, c.CustomerId, c.Total)
		if err != nil {
			log.Printf("Error inserting invoice ID %d: %v", c.Id, err)
			return err
		} else {
			fmt.Printf("Inserted invoice: %v\n", c)
		}
	}

	return nil
}

func (a *ApplicationDefault) InsertProductsJSON() error {
	data, err := os.ReadFile("docs/db/json/products.json")
	if err != nil {
		return fmt.Errorf("error reading JSON file: %w", err)
	}

	var products []handler.ProductJSON
	if err := json.Unmarshal(data, &products); err != nil {
		return fmt.Errorf("error parsing JSON: %w", err)
	}

	stmt, err := a.db.Prepare("INSERT INTO products (id, description, price) VALUES (?, ?, ?)")
	if err != nil {
		return fmt.Errorf("error preparing statement: %w", err)
	}
	defer stmt.Close()

	for _, p := range products {
		_, err = stmt.Exec(p.Id, p.Description, p.Price)
		if err != nil {
			log.Printf("Error inserting product ID %d: %v", p.Id, err)
			return err
		} else {
			fmt.Printf("Inserted product: %v\n", p)
		}
	}

	return nil
}

func (a *ApplicationDefault) InsertSalesJSON() error {
	data, err := os.ReadFile("docs/db/json/sales.json")
	if err != nil {
		return fmt.Errorf("error reading JSON file: %w", err)
	}

	var sales []handler.SaleJSON
	if err := json.Unmarshal(data, &sales); err != nil {
		return fmt.Errorf("error parsing JSON: %w", err)
	}

	stmt, err := a.db.Prepare("INSERT INTO sales (id, quantity, invoice_id, product_id) VALUES (?, ?, ?, ?)")
	if err != nil {
		return fmt.Errorf("error preparing statement: %w", err)
	}
	defer stmt.Close()

	for _, s := range sales {
		_, err = stmt.Exec(s.Id, s.Quantity, s.InvoiceId, s.ProductId)
		if err != nil {
			log.Printf("Error inserting sale ID %d: %v", s.Id, err)
			return err
		} else {
			fmt.Printf("Inserted sale: %v\n", s)
		}
	}

	return nil
}
