// Package risk holds the credit rules that never depend on a language model.
package risk

// MaxIncomeMultiple is the largest credit, in monthly incomes, that can be considered.
const MaxIncomeMultiple = 10

// ExceedsLimit reports whether a request must be rejected without asking the AI:
// there is no income to pay with, or the amount is above MaxIncomeMultiple incomes.
func ExceedsLimit(monthlyIncome, requestedAmount float64) bool {
	return monthlyIncome <= 0 || requestedAmount > monthlyIncome*MaxIncomeMultiple
}
