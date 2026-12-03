package model

// Login record types (LoginRecord.TYPE_*).
const (
	LoginTypeSuccess = 0
	LoginTypeFailure = 1
	LoginTypeLogout  = 2
	LoginTypeRefresh = 3
)

// Order status values used by the Java implementation.
const (
	OrderStatusUnpaid       = 0
	OrderStatusPaid         = 1
	OrderStatusManual       = 2
	OrderStatusDelivered    = 3
	OrderStatusRefunded     = 1000
	OrderStatusPartlyRefund = 1001
)

// Menu types.
const (
	MenuTypeMenu   = 0
	MenuTypeButton = 1
)
