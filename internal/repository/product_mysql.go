package repository

import (
	"database/sql"

	"app/internal"
)

func NewProductsMySQL(db *sql.DB) *ProductsMySQL {
	return &ProductsMySQL{db}
}

type ProductsMySQL struct {
	db *sql.DB
}

func (r *ProductsMySQL) FindAll() (p []internal.Product, err error) {
	rows, err := r.db.Query("SELECT `id`, `description`, `price` FROM products")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var pr internal.Product
		err := rows.Scan(&pr.Id, &pr.Description, &pr.Price)
		if err != nil {
			return nil, err
		}
		p = append(p, pr)
	}
	err = rows.Err()
	if err != nil {
		return
	}

	return
}

func (r *ProductsMySQL) Save(p *internal.Product) (err error) {
	res, err := r.db.Exec(
		"INSERT INTO products (`description`, `price`) VALUES (?, ?)",
		(*p).Description, (*p).Price,
	)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}

	(*p).Id = int(id)

	return
}

func (r *ProductsMySQL) GetTopProducts() ([]internal.ProductTopSoldResponse, error) {
	rows, err := r.db.Query(`
SELECT 
    p.id,
    p.description,
    SUM(s.quantity) AS total_quantity_sold
FROM 
    products p
JOIN 
    sales s ON p.id = s.product_id
GROUP BY 
    p.id, p.description
ORDER BY 
    total_quantity_sold DESC
LIMIT 5;
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []internal.ProductTopSoldResponse
	for rows.Next() {
		var r internal.ProductTopSoldResponse
		if err := rows.Scan(&r.Id, &r.Description, &r.TotalQuantitySold); err != nil {
			return nil, err
		}
		results = append(results, r)
	}

	return results, nil
}
