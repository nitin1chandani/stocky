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

// Create creates the record in rewards table.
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

// GetByIdempotencyKey gets the reward info by idempotency key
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

// GetTodayRewards returns todays Reward by user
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

// GetHoldings returns the holdings of a user per share with quantity - lifetime.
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

func (r *RewardRepository) GetHoldingsWithPrices(
	ctx context.Context,
	userID int64,
) ([]models.HoldingWithPrice, error) {

	query := `
        WITH holdings AS (
            SELECT stock_id, SUM(quantity) AS quantity
            FROM rewards
            WHERE user_id = $1
            GROUP BY stock_id
        )
        SELECT
            h.stock_id,
            s.symbol,
            h.quantity,
            p.price
        FROM holdings h
        JOIN stocks s ON s.id = h.stock_id
        LEFT JOIN LATERAL (
            SELECT price
            FROM stock_prices
            WHERE stock_id = h.stock_id
            ORDER BY priced_at DESC
            LIMIT 1
        ) p ON TRUE
        ORDER BY s.symbol
    `

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	holdings := make([]models.HoldingWithPrice, 0)

	for rows.Next() {
		var holding models.HoldingWithPrice

		if err := rows.Scan(
			&holding.StockID,
			&holding.Symbol,
			&holding.Quantity,
			&holding.Price,
		); err != nil {
			return nil, err
		}

		holdings = append(holdings, holding)
	}

	return holdings, rows.Err()
}

// GetTodayHoldings this returns today's holdings - per stock and quantity with respect to it.
func (r *RewardRepository) GetTodayHoldings(
	ctx context.Context,
	userID int64,
	start, end time.Time,
) ([]models.Holding, error) {

	query := `
		SELECT s.id, s.symbol, SUM(r.quantity)
		FROM rewards r
		JOIN stocks s ON s.id = r.stock_id
		WHERE r.user_id = $1
		  AND r.rewarded_at >= $2
		  AND r.rewarded_at < $3
		GROUP BY s.id, s.symbol
		ORDER BY s.symbol
	`

	rows, err := r.db.Query(ctx, query, userID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	holdings := make([]models.Holding, 0)

	for rows.Next() {
		var holding models.Holding

		if err := rows.Scan(
			&holding.StockID,
			&holding.Symbol,
			&holding.Quantity,
		); err != nil {
			return nil, err
		}

		holdings = append(holdings, holding)
	}

	return holdings, rows.Err()
}

// GetHistoricalINR returns date wise amount earned by user.
func (r *RewardRepository) GetHistoricalINR(
	ctx context.Context,
	userID int64,
) ([]models.HistoricalValue, error) {

	query := `
		WITH dates AS (
			SELECT generate_series(
				MIN((rewarded_at AT TIME ZONE 'Asia/Kolkata')::date)::timestamp,
				((NOW() AT TIME ZONE 'Asia/Kolkata')::date - 1)::timestamp,
				INTERVAL '1 day'
			)::date AS day
			FROM rewards
			WHERE user_id = $1
		),
		daily_holdings AS (
			SELECT
				d.day,
				r.stock_id,
				SUM(r.quantity) AS quantity
			FROM dates d
			JOIN rewards r
				ON r.user_id = $1
				AND r.rewarded_at <
					((d.day + 1)::timestamp AT TIME ZONE 'Asia/Kolkata')
			GROUP BY d.day, r.stock_id
		)
		SELECT
			h.day,
			CASE
				WHEN COUNT(p.price) = COUNT(*)
				THEN ROUND(SUM(h.quantity * p.price), 4)
				ELSE NULL
			END AS value_inr
		FROM daily_holdings h
		LEFT JOIN LATERAL (
			SELECT price
			FROM stock_prices
			WHERE stock_id = h.stock_id
			  AND priced_at <
				  ((h.day + 1)::timestamp AT TIME ZONE 'Asia/Kolkata')
			ORDER BY priced_at DESC
			LIMIT 1
		) p ON TRUE
		GROUP BY h.day
		ORDER BY h.day
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	history := make([]models.HistoricalValue, 0)

	for rows.Next() {
		var value models.HistoricalValue

		if err := rows.Scan(
			&value.Date,
			&value.ValueINR,
		); err != nil {
			return nil, err
		}

		history = append(history, value)
	}

	return history, rows.Err()
}
