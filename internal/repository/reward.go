package repository

import (
	"context"
	"time"

	"github.com/nitin1chandani/stocky/internal/models"
)

type RewardRepository struct {
	db DBTX
}

func NewRewardRepository(db DBTX) *RewardRepository {
	return &RewardRepository{db: db}
}

func (r *RewardRepository) Create(ctx context.Context, reward *models.Reward) error {
	query := `
		INSERT INTO rewards (
			user_id,
			stock_id,
			quantity,
			idempotency_key,
			rewarded_at
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	return r.db.QueryRow(
		ctx,
		query,
		reward.UserID,
		reward.StockID,
		reward.Quantity,
		reward.IdempotencyKey,
		reward.RewardedAt,
	).Scan(
		&reward.ID,
		&reward.CreatedAt,
	)
}

func (r *RewardRepository) GetByIdempotencyKey(ctx context.Context, key string) (*models.Reward, error) {
	query := `
		SELECT id, user_id, stock_id, quantity,
		       idempotency_key, rewarded_at, created_at
		FROM rewards
		WHERE idempotency_key = $1
	`

	var reward models.Reward

	err := r.db.QueryRow(ctx, query, key).Scan(
		&reward.ID,
		&reward.UserID,
		&reward.StockID,
		&reward.Quantity,
		&reward.IdempotencyKey,
		&reward.RewardedAt,
		&reward.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &reward, nil
}

func (r *RewardRepository) GetTodayRewards(
	ctx context.Context,
	userID int64,
	start, end time.Time,
) ([]models.Reward, error) {
	query := `
		SELECT id, user_id, stock_id, quantity,
		       idempotency_key, rewarded_at, created_at
		FROM rewards
		WHERE user_id = $1
		  AND rewarded_at >= $2
		  AND rewarded_at < $3
		ORDER BY rewarded_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rewards := make([]models.Reward, 0)

	for rows.Next() {
		var reward models.Reward

		err := rows.Scan(
			&reward.ID,
			&reward.UserID,
			&reward.StockID,
			&reward.Quantity,
			&reward.IdempotencyKey,
			&reward.RewardedAt,
			&reward.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		rewards = append(rewards, reward)
	}

	return rewards, rows.Err()
}

func (r *RewardRepository) GetHoldings(
	ctx context.Context,
	userID int64,
) ([]models.Holding, error) {
	query := `
		SELECT s.id, s.symbol, SUM(r.quantity)
		FROM rewards r
		JOIN stocks s ON s.id = r.stock_id
		WHERE r.user_id = $1
		GROUP BY s.id, s.symbol
		ORDER BY s.symbol
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	holdings := make([]models.Holding, 0)

	for rows.Next() {
		var holding models.Holding

		err := rows.Scan(
			&holding.StockID,
			&holding.Symbol,
			&holding.Quantity,
		)
		if err != nil {
			return nil, err
		}

		holdings = append(holdings, holding)
	}

	return holdings, rows.Err()
}
