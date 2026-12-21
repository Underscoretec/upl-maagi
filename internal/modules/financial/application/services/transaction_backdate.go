package services

import "time"

// backdateTransaction dates a ledger transaction on its business date (an
// expense's incurred or paid date, an opening balance's as-of date, the date
// renter credit was applied) instead of now. The projector dates every leg from
// the transaction, so without it imports stamp history with the import day.
// A zero date leaves the transaction on now, as live flows expect.
func backdateTransaction(txReq *CreateTransactionRequest, at time.Time) {
	if at.IsZero() {
		return
	}
	date := at
	txReq.TransactionDate = &date
	txReq.EffectiveDate = &date
}
