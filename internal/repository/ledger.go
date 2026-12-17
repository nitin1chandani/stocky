package repository

import (
	"context"

	"github.com/nitin1chandani/stocky/internal/models"
)

type LedgerRepository struct {
	db DBTX
}

func NewLedgerRepository(db DBTX) *LedgerRepository {
	return &LedgerRepository{db: db}
}

func (r *LedgerRepository) GetAccountByCode(
	ctx context.Context,
	code string,
) (*models.LedgerAccount, error) {
	query := `
		SELECT id, code, name, account_type, created_at
		FROM ledger_accounts
		WHERE code = $1
	`

	var account models.LedgerAccount

	err := r.db.QueryRow(ctx, query, code).Scan(
		&account.ID,
		&account.Code,
		&account.Name,
		&account.AccountType,
		&account.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &account, nil
}

func (r *LedgerRepository) CreateTransaction(
	ctx context.Context,
	tx *models.LedgerTransaction,
) error {
	query := `
		INSERT INTO ledger_transactions (
			reward_id, description
		)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	return r.db.QueryRow(
		ctx,
		query,
		tx.RewardID,
		tx.Description,
	).Scan(
		&tx.ID,
		&tx.CreatedAt,
	)
}

func (r *LedgerRepository) CreateEntries(
	ctx context.Context,
	entries []models.LedgerEntry,
) error {
	query := `
		INSERT INTO ledger_entries (
			transaction_id,
			account_id,
			direction,
			amount
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`

	for i := range entries {
		entry := &entries[i]

		err := r.db.QueryRow(
			ctx,
			query,
			entry.TransactionID,
			entry.AccountID,
			entry.Direction,
			entry.Amount,
		).Scan(
			&entry.ID,
			&entry.CreatedAt,
		)
		if err != nil {
			return err
		}
	}

	return nil
}
