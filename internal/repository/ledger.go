package repository

import (
	"context"
	"fmt"
	"strings"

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
	if len(entries) == 0 {
		return nil
	}

	values := make([]string, 0, len(entries))
	args := make([]any, 0, len(entries)*4)

	for i, entry := range entries {
		offset := i * 4

		values = append(values, fmt.Sprintf(
			"($%d, $%d, $%d, $%d)",
			offset+1, offset+2, offset+3, offset+4,
		))

		args = append(args,
			entry.TransactionID,
			entry.AccountID,
			entry.Direction,
			entry.Amount,
		)
	}

	query := `
		INSERT INTO ledger_entries (
			transaction_id,
			account_id,
			direction,
			amount
		)
		VALUES ` + strings.Join(values, ", ")

	_, err := r.db.Exec(ctx, query, args...)
	return err

}
