package handler

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	m "imed/pkg/models"
)

// mockPayment faqat PAYMENT_MOCK=true bo'lganda (dev) ishlaydi. "payment" header'i
// Click callback'larini taqlid qiladi:
//   - success: prepare + complete, buyurtma PAID, obuna/kurs ochiladi
//   - pending: faqat prepare, buyurtma RESERVED holatida qoladi
//   - failed:  prepare + xatoli complete, buyurtma CANCELLED
//
// Header bo'sh yoki boshqa qiymat bo'lsa hech narsa qilinmaydi.
func (h *Handler) mockPayment(c *gin.Context, orderId string) {
	if h.Cfg == nil || !h.Cfg.PAYMENT_MOCK || orderId == "" {
		return
	}
	mode := strings.ToLower(strings.TrimSpace(c.GetHeader("payment")))
	if mode != "success" && mode != "pending" && mode != "failed" {
		return
	}

	ctx := context.Background()
	order, err := h.Clients.Order.GetById(ctx, &m.ById{Id: orderId})
	if err != nil || order == nil {
		slog.Error("payment mock: order not found", "order_id", orderId, "err", err)
		return
	}

	transId := time.Now().UnixNano()
	prepareId := time.Now().Unix()
	meta := []byte(`{"payment_mock":"` + mode + `"}`)

	prep, err := h.Clients.Order.ApplyPrepare(ctx, &m.ApplyPrepareParams{
		OrderId:           orderId,
		ClickTransId:      transId,
		ClickPaydocId:     transId,
		MerchantPrepareId: prepareId,
		Amount:            order.Amount,
		MetaPatchJSON:     meta,
	})
	if err != nil || prep == nil || prep.Error != 0 {
		slog.Error("payment mock: prepare failed", "order_id", orderId, "res", prep, "err", err)
		return
	}
	if mode == "pending" {
		return
	}

	errorCode := 0
	if mode == "failed" {
		errorCode = -9
	}
	if _, err := h.Clients.Order.ApplyComplete(ctx, &m.ApplyCompleteParams{
		OrderId:           orderId,
		ClickTransId:      transId,
		MerchantPrepareId: prep.MerchantPrepareId,
		ErrorCode:         errorCode,
		MetaPatchJSON:     meta,
	}); err != nil {
		slog.Error("payment mock: complete failed", "order_id", orderId, "err", err)
	}
}
