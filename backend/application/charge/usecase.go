package charge

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/kakebarai/wallet-backend/domain/charge"
	"github.com/kakebarai/wallet-backend/domain/common"
	"github.com/kakebarai/wallet-backend/domain/ledger"
	"github.com/kakebarai/wallet-backend/domain/wallet"
)

type UseCase struct {
	db                *sqlx.DB
	walletRepo        wallet.Repository
	chargeRepo        charge.Repository
	ledgerTxRepo      ledger.TransactionRepository
	ledgerAccountRepo ledger.AccountRepository
}

func NewUseCase(
	db *sqlx.DB,
	walletRepo wallet.Repository,
	chargeRepo charge.Repository,
	ledgerTxRepo ledger.TransactionRepository,
	ledgerAccountRepo ledger.AccountRepository,
) *UseCase {
	return &UseCase{
		db:                db,
		walletRepo:        walletRepo,
		chargeRepo:        chargeRepo,
		ledgerTxRepo:      ledgerTxRepo,
		ledgerAccountRepo: ledgerAccountRepo,
	}
}

type InitiateChargeInput struct {
	WalletID       string
	Amount         int64
	Method         charge.ChargeMethod
	IdempotencyKey string
	ExternalID     string
	PSPName        string
}

func (uc *UseCase) InitiateCharge(ctx context.Context, input InitiateChargeInput) (*charge.Charge, error) {
	existingCharge, err := uc.chargeRepo.GetByIdempotencyKey(ctx, input.IdempotencyKey)
	if err == nil {
		return existingCharge, nil
	}

	existingCharge, err = uc.chargeRepo.GetByExternalID(ctx, input.ExternalID, input.PSPName)
	if err == nil {
		return existingCharge, nil
	}

	w, err := uc.walletRepo.GetByID(ctx, input.WalletID)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	if w.Status != wallet.WalletStatusActive {
		return nil, wallet.ErrWalletNotActive
	}

	amount := common.NewMoney(input.Amount, common.CurrencyJPY)
	newCharge := charge.NewCharge(
		input.WalletID,
		amount,
		input.Method,
		input.IdempotencyKey,
		input.ExternalID,
		input.PSPName,
	)

	err = uc.chargeRepo.Create(ctx, newCharge)
	if err != nil {
		return nil, fmt.Errorf("failed to create charge: %w", err)
	}

	return newCharge, nil
}

type ProcessWebhookInput struct {
	ExternalID     string
	PSPName        string
	EventType      string
	PSPReferenceID string
	Status         string
	FailureReason  string
}

func (uc *UseCase) ProcessWebhook(ctx context.Context, input ProcessWebhookInput) error {
	tx, err := uc.db.BeginTxx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	existingCharge, err := uc.chargeRepo.GetByExternalID(ctx, input.ExternalID, input.PSPName)
	if err != nil {
		return fmt.Errorf("charge not found: %w", err)
	}

	if existingCharge.IsFinalized() {
		return nil
	}

	switch input.EventType {
	case "AUTHORIZED":
		if existingCharge.Status == charge.ChargeStatusInitiated {
			err = existingCharge.Authorize(input.PSPReferenceID)
			if err != nil {
				return err
			}
		}

	case "CAPTURED":
		if existingCharge.Status == charge.ChargeStatusAuthorized {
			err = existingCharge.Capture()
			if err != nil {
				return err
			}
		}

		if existingCharge.CanBePosted() {
			err = uc.postChargeToLedger(ctx, existingCharge)
			if err != nil {
				return fmt.Errorf("failed to post charge to ledger: %w", err)
			}
			err = existingCharge.Post()
			if err != nil {
				return err
			}

			w, err := uc.walletRepo.GetForUpdate(ctx, existingCharge.WalletID)
			if err != nil {
				return fmt.Errorf("failed to get wallet for update: %w", err)
			}

			err = w.Deposit(existingCharge.Amount)
			if err != nil {
				return fmt.Errorf("failed to deposit to wallet: %w", err)
			}

			err = uc.walletRepo.Update(ctx, w)
			if err != nil {
				return fmt.Errorf("failed to update wallet: %w", err)
			}
		}

	case "FAILED":
		err = existingCharge.Fail(input.FailureReason)
		if err != nil {
			return err
		}
	}

	err = uc.chargeRepo.Update(ctx, existingCharge)
	if err != nil {
		return fmt.Errorf("failed to update charge: %w", err)
	}

	return tx.Commit()
}

func (uc *UseCase) postChargeToLedger(ctx context.Context, ch *charge.Charge) error {
	pspClearingAccount, err := uc.getOrCreateAccount(ctx, ledger.AccountTypePSPClearing, "", "")
	if err != nil {
		return err
	}

	walletAccount, err := uc.getOrCreateAccount(ctx, ledger.AccountTypeCustomerAvailable, ch.WalletID, "")
	if err != nil {
		return err
	}

	tx := ledger.NewTransaction(
		ledger.TransactionTypeCharge,
		ch.ID,
		ch.IdempotencyKey,
		ch.Amount,
		fmt.Sprintf("Charge %s via %s", ch.ID, ch.Method),
	)

	tx.AddEntry(ledger.NewLedgerEntry(tx.ID, pspClearingAccount.ID, ledger.EntryTypeDebit, ch.Amount))
	tx.AddEntry(ledger.NewLedgerEntry(tx.ID, walletAccount.ID, ledger.EntryTypeCredit, ch.Amount))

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