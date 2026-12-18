package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"

	"github.com/nitin1chandani/stocky/internal/database"
	"github.com/nitin1chandani/stocky/internal/logger"
	"github.com/nitin1chandani/stocky/internal/models"
	"github.com/nitin1chandani/stocky/internal/repository"
)

type RewardService struct {
	pool       *pgxpool.Pool
	rewardRepo *repository.RewardRepository
	stockRepo  *repository.StockRepository
	log        *logrus.Logger
}

func NewRewardService(
	pool *pgxpool.Pool,
	rewardRepo *repository.RewardRepository,
	stockRepo *repository.StockRepository,
	log *logrus.Logger,
) *RewardService {
	return &RewardService{
		pool:       pool,
		rewardRepo: rewardRepo,
		stockRepo:  stockRepo,
		log:        log,
	}
}

type CreateRewardInput struct {
	UserID         int64
	Symbol         string
	Quantity       decimal.Decimal
	IdempotencyKey string
	RewardedAt     time.Time
}

var (
	maxQuantity     = decimal.New(1, 12)
	maxLedgerAmount = decimal.New(1, 14)
)

func (s *RewardService) CreateReward(ctx context.Context, input CreateRewardInput) (*models.Reward, error) {

	input.Symbol = strings.ToUpper(strings.TrimSpace(input.Symbol))
	input.IdempotencyKey = strings.TrimSpace(input.IdempotencyKey)

	if input.UserID <= 0 ||
		input.Symbol == "" ||
		!input.Quantity.IsPositive() ||
		input.IdempotencyKey == "" ||
		input.RewardedAt.IsZero() ||
		input.RewardedAt.After(time.Now()) {
		return nil, ErrInvalidInput
	}

	if input.Quantity.GreaterThanOrEqual(maxQuantity) {
		return nil, fmt.Errorf(
			"%w: quantity must be less than %s",
			ErrInvalidInput, maxQuantity,
		)
	}

	if len(input.IdempotencyKey) > 255 {
		return nil, fmt.Errorf(
			"%w: idempotency key exceeds 255 characters",
			ErrInvalidInput,
		)
	}

	if !input.Quantity.Equal(input.Quantity.Round(6)) {
		return nil, fmt.Errorf(
			"%w: quantity exceeds 6 decimal places",
			ErrInvalidInput,
		)
	}

	// reduce the nano sec precision to micro sec
	input.RewardedAt = input.RewardedAt.Truncate(time.Microsecond)

	log := logger.FromGoContext(ctx, s.log).WithFields(logrus.Fields{
		"user_id":         input.UserID,
		"symbol":          input.Symbol,
		"idempotency_key": input.IdempotencyKey,
	})

	var (
		reward  *models.Reward
		cost    PurchaseCost
		created bool
	)

	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {

		userRepo := repository.NewUserRepository(tx)
		stockRepo := repository.NewStockRepository(tx)
		priceRepo := repository.NewStockPriceRepository(tx)
		rewardRepo := repository.NewRewardRepository(tx)
		ledgerRepo := repository.NewLedgerRepository(tx)

		// 1. Validate user
		if _, err := userRepo.GetByID(ctx, input.UserID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrUserNotFound
			}
			return err
		}

		// 2. Resolve stock
		stock, err := stockRepo.GetBySymbol(ctx, input.Symbol)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrStockNotFound
			}
			return err
		}

		// 3. Check idempotency
		existing, err := rewardRepo.GetByIdempotencyKey(
			ctx, input.IdempotencyKey,
		)

		if err == nil {
			// check if reward exist but details are not matching
			if !matchesReward(existing, input, stock.ID) {
				log.Warn("idempotency key reused with a different payload")
				return ErrIdempotencyConflict
			}

			log.WithField("reward_id", existing.ID).
				Info("reward already exists for this idempotency key, returning it")

			reward = existing
			return nil
		}

		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		// 4. Fetch stock price
		price, err := priceRepo.GetLatestPrice(ctx, stock.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				log.Warn("no price found for stock, cannot reward")
				return ErrPriceUnavailable
			}
			return err
		}

		// 5. Calculate purchase cost
		cost = CalculatePurchaseCost(input.Quantity, price.Price)

		if cost.Total.GreaterThanOrEqual(maxLedgerAmount) {
			return fmt.Errorf(
				"%w: reward value exceeds ledger limit",
				ErrInvalidInput,
			)
		}

		// 6. Create reward
		reward = &models.Reward{
			UserID:         input.UserID,
			StockID:        stock.ID,
			Quantity:       input.Quantity,
			IdempotencyKey: input.IdempotencyKey,
			RewardedAt:     input.RewardedAt,
		}

		if err := rewardRepo.Create(ctx, reward); err != nil {
			return err
		}

		// 7. Record financial transaction
		ledgerService := NewLedgerService(ledgerRepo)

		if err := ledgerService.RecordRewardExpenses(ctx, reward.ID, cost); err != nil {
			return err
		}

		created = true
		return nil
	})

	if err != nil {
		// Handle concurrent duplicate requests after rollback.
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "rewards_idempotency_key_key" {

			log.Info("concurrent request with same idempotency key, resolving duplicate")
			return s.resolveDuplicate(ctx, input)
		}

		return nil, err
	}

	if created {
		log.WithFields(logrus.Fields{
			"reward_id":  reward.ID,
			"quantity":   reward.Quantity.String(),
			"stock_cost": cost.StockCost.String(),
			"fees":       cost.Total.Sub(cost.StockCost).String(),
			"total_cost": cost.Total.String(),
		}).Info("reward created")
	}

	return reward, nil
}

// matchesReward validates reward details - this is used when reward already exist with same key
// so we need to validate if details are matching or not.
func matchesReward(
	reward *models.Reward,
	input CreateRewardInput,
	stockID int64,
) bool {
	return reward.UserID == input.UserID &&
		reward.StockID == stockID &&
		reward.Quantity.Equal(input.Quantity) &&
		reward.RewardedAt.Equal(input.RewardedAt)
}

// resolveDuplicate handles concurrent duplicate requests, which our initial idempotancy check alone cannot prevent.
func (s *RewardService) resolveDuplicate(ctx context.Context, input CreateRewardInput) (*models.Reward, error) {

	existing, err := s.rewardRepo.GetByIdempotencyKey(
		ctx, input.IdempotencyKey,
	)
	if err != nil {
		return nil, err
	}

	stock, err := s.stockRepo.GetBySymbol(ctx, input.Symbol)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStockNotFound
		}
		return nil, err
	}

	if !matchesReward(existing, input, stock.ID) {
		return nil, ErrIdempotencyConflict
	}

	return existing, nil
}

func (s *PortfolioService) GetHistoricalINR(
	ctx context.Context,
	userID int64,
) ([]models.HistoricalValue, error) {

	if userID <= 0 {
		return nil, ErrInvalidInput
	}

	return s.rewardRepo.GetHistoricalINR(ctx, userID)
}
