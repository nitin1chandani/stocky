package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/nitin1chandani/stocky/internal/models"
	"github.com/nitin1chandani/stocky/internal/repository"
	"github.com/shopspring/decimal"
)

type LedgerService struct {
	repo *repository.LedgerRepository
}

func NewLedgerService(repo *repository.LedgerRepository) *LedgerService {
	return &LedgerService{repo: repo}
}

// RecordRewardExpenses creates a ledger transaction and records
// balanced debit and credit entries for an existing reward.
func (s *LedgerService) RecordRewardExpenses(ctx context.Context, rewardID int64, cost PurchaseCost) error {

	transaction := &models.LedgerTransaction{
		RewardID:    rewardID,
		Description: "Stock reward purchase",
	}

	if err := s.repo.CreateTransaction(ctx, transaction); err != nil {
		return err
	}

	expenses := []struct {
		Code   string
		Amount decimal.Decimal
	}{
		{"STOCK_REWARD_EXPENSE", cost.StockCost},
		{"BROKERAGE_EXPENSE", cost.Brokerage},
		{"STT_EXPENSE", cost.STT},
		{"GST_EXPENSE", cost.GST},
		{"EXCHANGE_FEE_EXPENSE", cost.ExchangeFee},
		{"SEBI_FEE_EXPENSE", cost.SEBIFee},
		{"STAMP_DUTY_EXPENSE", cost.StampDuty},
	}

	entries := make([]models.LedgerEntry, 0, 8)
	totalDebit := decimal.Zero

	for _, expense := range expenses {
		if expense.Amount.IsNegative() {
			return fmt.Errorf(
				"%w: negative expense %s",
				ErrInvalidLedgerEntry, expense.Code,
			)
		}

		if expense.Amount.IsZero() {
			continue
		}

		account, err := s.repo.GetAccountByCode(ctx, expense.Code)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("%w: %s", ErrLedgerAccountNotFound, expense.Code)
			}
			return err
		}

		entries = append(entries, models.LedgerEntry{
			TransactionID: transaction.ID,
			AccountID:     account.ID,
			Direction:     models.DirectionDebit,
			Amount:        expense.Amount,
		})

		totalDebit = totalDebit.Add(expense.Amount)
	}

	if !cost.Total.IsPositive() || !totalDebit.Equal(cost.Total) {
		return ErrUnbalancedLedger
	}

	cashAccount, err := s.repo.GetAccountByCode(ctx, "COMPANY_CASH")
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: COMPANY_CASH", ErrLedgerAccountNotFound)
		}
		return err
	}

	entries = append(entries, models.LedgerEntry{
		TransactionID: transaction.ID,
		AccountID:     cashAccount.ID,
		Direction:     models.DirectionCredit,
		Amount:        cost.Total,
	})

	return s.repo.CreateEntries(ctx, entries)
}
