package worker

import (
	"context"
	"errors"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/nitin1chandani/stocky/internal/service"
)

type PricingWorker struct {
	pricingService *service.PricingService
	log            *logrus.Logger
}

func NewPricingWorker(
	pricingService *service.PricingService,
	log *logrus.Logger,
) *PricingWorker {
	return &PricingWorker{
		pricingService: pricingService,
		log:            log,
	}
}

func (w *PricingWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	// Refresh immediately on startup.
	w.refresh(ctx)

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			w.refresh(ctx)
		}
	}
}

func (w *PricingWorker) refresh(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := w.pricingService.RefreshPrices(ctx); err != nil {
		if errors.Is(err, context.Canceled) {
			return // shutting down, not a failure
		}
		w.log.WithError(err).Error("failed to refresh stock prices")
		return
	}

	w.log.Info("stock prices refreshed successfully")
}
