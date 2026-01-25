package ledger

import (
	"time"

	"github.com/google/uuid"
	"github.com/kakebarai/wallet-backend/domain/common"
)

type TransactionType string

const (
	TransactionTypeCharge   TransactionType = "CHARGE"
	TransactionTypePayment  TransactionType = "PAYMENT"
	TransactionTypeRefund   TransactionType = "REFUND"
	TransactionTypePayout   TransactionType = "PAYOUT"
	TransactionTypeTransfer TransactionType = "TRANSFER"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "PENDING"
	TransactionStatusPosted    TransactionStatus = "POSTED"
	TransactionStatusFailed    TransactionStatus = "FAILED"
	TransactionStatusReversed  TransactionStatus = "REVERSED"
)

type Transaction struct {
	ID               string
	Type             TransactionType
	Status           TransactionStatus
	ReferenceID      string
	IdempotencyKey   string
	Amount           common.Money
	Description      string
	Entries          []LedgerEntry
	CreatedAt        time.Time
	PostedAt         *time.Time
	ReversedAt       *time.Time
	ExternalID       *string
	PSPName          *string
}

func NewTransaction(txType TransactionType, refID string, idempotencyKey string, amount common.Money, description string) *Transaction {
	return &Transaction{
		ID:             uuid.New().String(),
		Type:           txType,
		Status:         TransactionStatusPending,
		ReferenceID:    refID,
		IdempotencyKey: idempotencyKey,
		Amount:         amount,
		Description:    description,
		Entries:        []LedgerEntry{},
		CreatedAt:      time.Now(),
	}
}

func (t *Transaction) AddEntry(entry LedgerEntry) {
	t.Entries = append(t.Entries, entry)
}

func (t *Transaction) Post() error {
	if t.Status != TransactionStatusPending {
		return ErrInvalidTransactionStatus
	}

	if !t.IsBalanced() {
		return ErrUnbalancedTransaction
	}

	now := time.Now()
	t.Status = TransactionStatusPosted
	t.PostedAt = &now

	for i := range t.Entries {
		t.Entries[i].PostedAt = &now
	}

	return nil
}

func (t *Transaction) IsBalanced() bool {
	if len(t.Entries) == 0 {
		return true
	}

	// Initialize with the currency from the first entry
	totalDebit := common.NewMoney(0, t.Entries[0].Amount.Currency)
	totalCredit := common.NewMoney(0, t.Entries[0].Amount.Currency)

	for _, entry := range t.Entries {
		if entry.Type == EntryTypeDebit {
			sum, _ := totalDebit.Add(entry.Amount)
			totalDebit = sum
		} else {
			sum, _ := totalCredit.Add(entry.Amount)
			totalCredit = sum
		}
	}

	diff, _ := totalDebit.Subtract(totalCredit)
	return diff.IsZero()
}