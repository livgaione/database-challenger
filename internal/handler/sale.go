package handler

import (
	"net/http"

	"app/internal"

	"github.com/bootcamp-go/web/request"
	"github.com/bootcamp-go/web/response"
)

func NewSalesDefault(sv internal.ServiceSale) *SalesDefault {
	return &SalesDefault{sv: sv}
}

type SalesDefault struct {
	sv internal.ServiceSale
}

type SaleJSON struct {
	Id        int `json:"id"`
	Quantity  int `json:"quantity"`
	ProductId int `json:"product_id"`
	InvoiceId int `json:"invoice_id"`
}

func (h *SalesDefault) GetAll() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, err := h.sv.FindAll()
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "error getting sales")
			return
		}

		sJSON := make([]SaleJSON, len(s))
		for ix, v := range s {
			sJSON[ix] = SaleJSON{
				Id:        v.Id,
				Quantity:  v.Quantity,
				ProductId: v.ProductId,
				InvoiceId: v.InvoiceId,
			}
		}
		response.JSON(w, http.StatusOK, map[string]any{
			"message": "sales found",
			"data":    sJSON,
		})
	}
}

type RequestBodySale struct {
	Quantity  int `json:"quantity"`
	ProductId int `json:"product_id"`
	InvoiceId int `json:"invoice_id"`
}

func (h *SalesDefault) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var reqBody RequestBodySale
		err := request.JSON(r, &reqBody)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "error parsing request body")
			return
		}

		s := internal.Sale{
			SaleAttributes: internal.SaleAttributes{
				Quantity:  reqBody.Quantity,
				ProductId: reqBody.ProductId,
				InvoiceId: reqBody.InvoiceId,
			},
		}

		err = h.sv.Save(&s)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "error saving sale")
			return
		}

		sa := SaleJSON{
			Id:        s.Id,
			Quantity:  s.Quantity,
			ProductId: s.ProductId,
			InvoiceId: s.InvoiceId,
		}
		response.JSON(w, http.StatusOK, map[string]any{
			"message": "sale created",
			"data":    sa,
		})
	}
}
