package internal

type CustomerAttributes struct {
	FirstName string
	LastName  string
	Condition int
}

type Customer struct {
	Id int
	CustomerAttributes
}

type TotalByConditionResponse struct {
	Condition    int     `json:"condition"`
	TotalRounded float64 `json:"total_rounded"`
}

type CustomerTopSpentResponse struct {
	Id         int     `json:"id"`
	FirstName  string  `json:"first_name"`
	LastName   string  `json:"last_name"`
	TotalSpent float64 `json:"total_spent"`
}
