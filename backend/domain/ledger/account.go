package ledger

type AccountType string

const (
	AccountTypeCustomerAvailable AccountType = "CUSTOMER_AVAILABLE"
	AccountTypeCustomerHeld      AccountType = "CUSTOMER_HELD"
	AccountTypeMerchantPayable   AccountType = "MERCHANT_PAYABLE"
	AccountTypePlatformRevenue   AccountType = "PLATFORM_FEE_REVENUE"
	AccountTypePSPClearing       AccountType = "PSP_CLEARING"
	AccountTypeCashBank          AccountType = "CASH_BANK"
)

type Account struct {
	ID          string
	Type        AccountType
	WalletID    *string
	MerchantID  *string
	Description string
}