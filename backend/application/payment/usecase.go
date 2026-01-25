package payment

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/kakebarai/wallet-backend/domain/common"
	"github.com/kakebarai/wallet-backend/domain/ledger"
	"github.com/kakebarai/wallet-backend/domain/payment"
	"github.com/kakebarai/wallet-backend/domain/wallet"
)

type UseCase struct {
	db                *sqlx.DB
	walletRepo        wallet.Repository
	paymentRepo       payment.Repository
	ledgerTxRepo      ledger.TransactionRepository
	ledgerAccountRepo ledger.AccountRepository
}

func NewUseCase(
	db *sqlx.DB,
	walletRepo wallet.Repository,
	paymentRepo payment.Repository,
	ledgerTxRepo ledger.TransactionRepository,
	ledgerAccountRepo ledger.AccountRepository,
) *UseCase {
	return &UseCase{
		db:                db,
		walletRepo:        walletRepo,
		paymentRepo:       paymentRepo,
		ledgerTxRepo:      ledgerTxRepo,
		ledgerAccountRepo: ledgerAccountRepo,
	}
}

type CreatePaymentInput struct {
	WalletID       string
	MerchantID     string
	Amount         int64
	MerchantFeeRate float64
	PlatformFeeRate float64
	IdempotencyKey string
	ReferenceID    string
	Description    string
}

func (uc *UseCase) CreatePayment(ctx context.Context, input CreatePaymentInput) (*payment.Payment, error) {
	existingPayment, err := uc.paymentRepo.GetByIdempotencyKey(ctx, input.IdempotencyKey)
	if err == nil {
		return existingPayment, nil
	}

	tx, err := uc.db.BeginTxx(ctx, &sql.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	w, err := uc.walletRepo.GetForUpdate(ctx, input.WalletID)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	amount := common.NewMoney(input.Amount, common.CurrencyJPY)
	merchantFee := common.NewMoney(int64(float64(input.Amount)*input.MerchantFeeRate), common.CurrencyJPY)
	platformFee := common.NewMoney(int64(float64(input.Amount)*input.PlatformFeeRate), common.CurrencyJPY)

	if !w.CanWithdraw(amount) {
		return nil, wallet.ErrInsufficientBalance
	}

	p := payment.NewPayment(
		input.WalletID,
		input.MerchantID,
		amount,
		merchantFee,
		platformFee,
		input.IdempotencyKey,
		input.ReferenceID,
		input.Description,
	)

	err = w.Withdraw(amount)
	if err != nil {
		return nil, fmt.Errorf("failed to withdraw from wallet: %w", err)
	}

	err = uc.walletRepo.Update(ctx, w)
	if err != nil {
		return nil, fmt.Errorf("failed to update wallet: %w", err)
	}

	err = uc.postPaymentToLedger(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("failed to post payment to ledger: %w", err)
	}

	err = p.Complete()
	if err != nil {
		return nil, fmt.Errorf("failed to complete payment: %w", err)
	}

	err = uc.paymentRepo.Create(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	return p, tx.Commit()
}

func (uc *UseCase) postPaymentToLedger(ctx context.Context, p *payment.Payment) error {
	walletAccount, err := uc.getOrCreateAccount(ctx, ledger.AccountTypeCustomerAvailable, p.WalletID, "")
	if err != nil {
		return err
	}

	merchantAccount, err := uc.getOrCreateAccount(ctx, ledger.AccountTypeMerchantPayable, "", p.MerchantID)
	if err != nil {
		return err
	}

	platformAccount, err := uc.getOrCreateAccount(ctx, ledger.AccountTypePlatformRevenue, "", "")
	if err != nil {
		return err
	}

	tx := ledger.NewTransaction(
		ledger.TransactionTypePayment,
		p.ID,
		p.IdempotencyKey,
		p.Amount,
		fmt.Sprintf("Payment %s to merchant %s", p.ID, p.MerchantID),
	)

	tx.AddEntry(ledger.NewLedgerEntry(tx.ID, walletAccount.ID, ledger.EntryTypeDebit, p.Amount))
	tx.AddEntry(ledger.NewLedgerEntry(tx.ID, merchantAccount.ID, ledger.EntryTypeCredit, p.NetAmount))

	if p.PlatformFee.IsPositive() {
		tx.AddEntry(ledger.NewLedgerEntry(tx.ID, platformAccount.ID, ledger.EntryTypeCredit, p.PlatformFee))
	}

	err = tx.Post()
	if err != nil {
		return err
	}

	return uc.ledgerTxRepo.Create(ctx, tx)
}

func (uc *UseCase) getOrCreateAccount(ctx context.Context, accountType ledger.AccountType, walletID, merchantID string) (*ledger.Account, error) {
	var accounts []*ledger.Account
	var err error

	if walletID != "" {
		accounts, err = uc.ledgerAccountRepo.GetByWalletID(ctx, walletID)
	} else if merchantID != "" {
		accounts, err = uc.ledgerAccountRepo.GetByMerchantID(ctx, merchantID)
	}

	if err == nil {
		for _, acc := range accounts {
			if acc.Type == accountType {
				return acc, nil
			}
		}
	}

	account := &ledger.Account{
		ID:          generateID(),
		Type:        accountType,
		Description: string(accountType),
	}

	if walletID != "" {
		account.WalletID = &walletID
	}
	if merchantID != "" {
		account.MerchantID = &merchantID
	}

	err = uc.ledgerAccountRepo.Create(ctx, account)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func generateID() string {
	return "generated-id"
}