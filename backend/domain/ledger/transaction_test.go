package ledger_test

import (
	"testing"

	"github.com/kakebarai/wallet-backend/domain/common"
	"github.com/kakebarai/wallet-backend/domain/ledger"
	"github.com/stretchr/testify/assert"
)

func TestNewTransaction(t *testing.T) {
	amount := common.NewMoney(10000, common.CurrencyJPY)
	tx := ledger.NewTransaction(
		ledger.TransactionTypeCharge,
		"ref-123",
		"idempotency-123",
		amount,
		"Test charge",
	)

	assert.NotEmpty(t, tx.ID)
	assert.Equal(t, ledger.TransactionTypeCharge, tx.Type)
	assert.Equal(t, ledger.TransactionStatusPending, tx.Status)
	assert.Equal(t, "ref-123", tx.ReferenceID)
	assert.Equal(t, "idempotency-123", tx.IdempotencyKey)
	assert.Equal(t, int64(10000), tx.Amount.Int64())
	assert.Equal(t, "Test charge", tx.Description)
	assert.Empty(t, tx.Entries)
}

func TestTransaction_AddEntry(t *testing.T) {
	amount := common.NewMoney(10000, common.CurrencyJPY)
	tx := ledger.NewTransaction(
		ledger.TransactionTypePayment,
		"ref-123",
		"idempotency-123",
		amount,
		"Test payment",
	)

	entry1 := ledger.NewLedgerEntry(tx.ID, "account-1", ledger.EntryTypeDebit, amount)
	entry2 := ledger.NewLedgerEntry(tx.ID, "account-2", ledger.EntryTypeCredit, amount)

	tx.AddEntry(entry1)
	tx.AddEntry(entry2)

	assert.Len(t, tx.Entries, 2)
	assert.Equal(t, entry1.ID, tx.Entries[0].ID)
	assert.Equal(t, entry2.ID, tx.Entries[1].ID)
}

func TestTransaction_IsBalanced(t *testing.T) {
	tests := []struct {
		name     string
		entries  []struct {
			entryType ledger.EntryType
			amount    int64
		}
		expected bool
	}{
		{
			name: "balanced transaction",
			entries: []struct {
				entryType ledger.EntryType
				amount    int64
			}{
				{ledger.EntryTypeDebit, 10000},
				{ledger.EntryTypeCredit, 10000},
			},
			expected: true,
		},
		{
			name: "unbalanced transaction - debit exceeds credit",
			entries: []struct {
				entryType ledger.EntryType
				amount    int64
			}{
				{ledger.EntryTypeDebit, 10000},
				{ledger.EntryTypeCredit, 8000},
			},
			expected: false,
		},
		{
			name: "unbalanced transaction - credit exceeds debit",
			entries: []struct {
				entryType ledger.EntryType
				amount    int64
			}{
				{ledger.EntryTypeDebit, 8000},
				{ledger.EntryTypeCredit, 10000},
			},
			expected: false,
		},
		{
			name: "balanced with multiple entries",
			entries: []struct {
				entryType ledger.EntryType
				amount    int64
			}{
				{ledger.EntryTypeDebit, 10000},
				{ledger.EntryTypeCredit, 7000},
				{ledger.EntryTypeCredit, 3000},
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			amount := common.NewMoney(10000, common.CurrencyJPY)
			tx := ledger.NewTransaction(
				ledger.TransactionTypePayment,
				"ref-123",
				"idempotency-123",
				amount,
				"Test transaction",
			)

			for i, entry := range tt.entries {
				entryAmount := common.NewMoney(entry.amount, common.CurrencyJPY)
				tx.AddEntry(ledger.NewLedgerEntry(
					tx.ID,
					string(rune('a'+i)),
					entry.entryType,
					entryAmount,
				))
			}

			result := tx.IsBalanced()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTransaction_Post(t *testing.T) {
	amount := common.NewMoney(10000, common.CurrencyJPY)
	tx := ledger.NewTransaction(
		ledger.TransactionTypeCharge,
		"ref-123",
		"idempotency-123",
		amount,
		"Test charge",
	)

	tx.AddEntry(ledger.NewLedgerEntry(tx.ID, "account-1", ledger.EntryTypeDebit, amount))
	tx.AddEntry(ledger.NewLedgerEntry(tx.ID, "account-2", ledger.EntryTypeCredit, amount))

	err := tx.Post()

	assert.NoError(t, err)
	assert.Equal(t, ledger.TransactionStatusPosted, tx.Status)
	assert.NotNil(t, tx.PostedAt)
	for _, entry := range tx.Entries {
		assert.NotNil(t, entry.PostedAt)
	}
}

func TestTransaction_Post_UnbalancedTransaction(t *testing.T) {
	amount1 := common.NewMoney(10000, common.CurrencyJPY)
	amount2 := common.NewMoney(8000, common.CurrencyJPY)
	tx := ledger.NewTransaction(
		ledger.TransactionTypePayment,
		"ref-123",
		"idempotency-123",
		amount1,
		"Test payment",
	)

	tx.AddEntry(ledger.NewLedgerEntry(tx.ID, "account-1", ledger.EntryTypeDebit, amount1))
	tx.AddEntry(ledger.NewLedgerEntry(tx.ID, "account-2", ledger.EntryTypeCredit, amount2))

	err := tx.Post()

	assert.ErrorIs(t, err, ledger.ErrUnbalancedTransaction)
	assert.Equal(t, ledger.TransactionStatusPending, tx.Status)
}

func TestTransaction_Post_InvalidStatus(t *testing.T) {
	amount := common.NewMoney(10000, common.CurrencyJPY)
	tx := ledger.NewTransaction(
		ledger.TransactionTypeCharge,
		"ref-123",
		"idempotency-123",
		amount,
		"Test charge",
	)

	tx.AddEntry(ledger.NewLedgerEntry(tx.ID, "account-1", ledger.EntryTypeDebit, amount))
	tx.AddEntry(ledger.NewLedgerEntry(tx.ID, "account-2", ledger.EntryTypeCredit, amount))

	tx.Status = ledger.TransactionStatusPosted

	err := tx.Post()

	assert.ErrorIs(t, err, ledger.ErrInvalidTransactionStatus)
}