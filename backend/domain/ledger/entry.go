package ledger

import (
	"time"

	"github.com/google/uuid"
	"github.com/kakebarai/wallet-backend/domain/common"
)

type EntryType string

const (
	EntryTypeDebit  EntryType = "DEBIT"
	EntryTypeCredit EntryType = "CREDIT"
)

type LedgerEntry struct {
	ID            string
	TransactionID string
	AccountID     string
	Type          EntryType
	Amount        common.Money
	PostedAt      *time.Time
	CreatedAt     time.Time
}

func NewLedgerEntry(transactionID string, accountID string, entryType EntryType, amount common.Money) LedgerEntry {
	return LedgerEntry{
		ID:            uuid.New().String(),
		TransactionID: transactionID,
		AccountID:     accountID,
		Type:          entryType,
		Amount:        amount,
		CreatedAt:     time.Now(),
	}
}