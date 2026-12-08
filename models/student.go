
package models

type Student struct {
	ID          int    `json:"id"`
	UserID      int64  `json:"-"`
	Name        string `json:"name"`
	Phone       string `json:"phone"`
	Class       string `json:"class"`
	School      string `json:"school"`
	Subject     string `json:"subject"`
	MonthlyFee  int    `json:"monthly_fee"`
	JoiningDate string `json:"joining_date"`
	Status      string `json:"status"`
}
