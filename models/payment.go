
package models

type Payment struct {
    ID          int    `json:"id"`
    StudentID   int    `json:"student_id"`
    Amount      int    `json:"amount"`
    PaymentDate string `json:"payment_date"`
    Month       int    `json:"month"`
    Year        int    `json:"year"`
    Note        string `json:"note"`
}
